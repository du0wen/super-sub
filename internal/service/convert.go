package service

import (
	"context"
	"fmt"
	"strings"

	"golang.org/x/sync/errgroup"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/jsruntime"
	"super-sub/internal/model"
	"super-sub/internal/parser"
	"super-sub/internal/parser/uri"
	"super-sub/internal/pipeline"
	"super-sub/internal/producer"
	"super-sub/internal/profile"
	"super-sub/internal/ruleset"
)

// ConvertRequest describes a stateless or stateful subscription conversion request.
type ConvertRequest struct {
	Sources           []string
	Target            string
	UserAgent         string
	FetchUA           string
	ConfigURL         string
	ExpandRules       bool
	PipelineOpts      pipeline.ConvertOptions
	ListOnly          bool
	FilterUnsupported bool
	NoCache           bool
	Filename          string
}

// ConvertResponse contains the rendered configuration and aggregated metadata.
type ConvertResponse struct {
	Body        []byte
	ContentType string
	SubInfo     model.SubscriptionInfo
	Filename    string
	ProxyCount  int
	Target      string
}

// ConvertService orchestrates fetching, parsing, pipeline processing, profile resolution, and producing.
type ConvertService struct {
	fetcher          *fetcher.Client
	producers        *producer.Registry
	profileEngine    *profile.Engine
	templateRenderer profile.TemplateRenderer
	jsSandbox        *jsruntime.Sandbox
	profileCfg       config.ProfileConfig
}

// NewConvertService constructs a ConvertService.
func NewConvertService(
	f *fetcher.Client,
	reg *producer.Registry,
	profEngine *profile.Engine,
	tplRenderer profile.TemplateRenderer,
	js *jsruntime.Sandbox,
	profCfg config.ProfileConfig,
) *ConvertService {
	return &ConvertService{
		fetcher:          f,
		producers:        reg,
		profileEngine:    profEngine,
		templateRenderer: tplRenderer,
		jsSandbox:        js,
		profileCfg:       profCfg,
	}
}

// Convert executes the end-to-end subscription conversion pipeline.
func (s *ConvertService) Convert(ctx context.Context, req ConvertRequest) (ConvertResponse, error) {
	if len(req.Sources) == 0 {
		return ConvertResponse{}, fmt.Errorf("no subscription sources provided")
	}

	target := strings.TrimSpace(req.Target)
	if target == "" || strings.EqualFold(target, "auto") {
		target = producer.DetectTargetFromUA(req.UserAgent)
	}

	prod, err := s.producers.Get(target)
	if err != nil {
		return ConvertResponse{}, err
	}

	type sourceResult struct {
		proxies []model.Proxy
		subInfo model.SubscriptionInfo
	}

	results := make([]sourceResult, len(req.Sources))
	g, gctx := errgroup.WithContext(ctx)

	for i, src := range req.Sources {
		i, src := i, strings.TrimSpace(src)
		if src == "" {
			continue
		}
		g.Go(func() error {
			if uri.IsProxyURI(src) {
				p, err := parser.Parse([]byte(src), "inline")
				if err != nil {
					return err
				}
				results[i] = sourceResult{proxies: p}
				return nil
			}
			if !strings.HasPrefix(strings.ToLower(src), "http://") && !strings.HasPrefix(strings.ToLower(src), "https://") {
				return fmt.Errorf("unsupported source %q", src)
			}

			res, err := s.fetcher.Fetch(gctx, src, fetcher.FetchOptions{
				UserAgent: resolveUpstreamUA(req.FetchUA, req.UserAgent),
				NoCache:   req.NoCache,
			})
			if err != nil {
				return err
			}
			proxies, err := parser.Parse(res.Body, src)
			if err != nil {
				return fmt.Errorf("parse %q: %w", src, err)
			}
			results[i] = sourceResult{
				proxies: proxies,
				subInfo: res.SubInfo,
			}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return ConvertResponse{}, err
	}

	var allProxies []model.Proxy
	var totalSubInfo model.SubscriptionInfo
	for _, r := range results {
		allProxies = append(allProxies, r.proxies...)
		totalSubInfo.Merge(r.subInfo)
	}

	chain, err := pipeline.BuildFromOptions(req.PipelineOpts)
	if err != nil {
		return ConvertResponse{}, fmt.Errorf("build pipeline: %w", err)
	}
	processed, err := chain.Run(ctx, allProxies)
	if err != nil {
		return ConvertResponse{}, err
	}

	if req.FilterUnsupported {
		filtered := make([]model.Proxy, 0, len(processed))
		for _, p := range processed {
			if prod.Supports(p.Type) {
				filtered = append(filtered, p)
			}
		}
		processed = filtered
	}

	var resolvedProfile *profile.ResolvedProfile
	if strings.TrimSpace(req.ConfigURL) != "" && s.profileEngine != nil {
		res, err := s.fetcher.Fetch(ctx, req.ConfigURL, fetcher.FetchOptions{
			NoCache: req.NoCache,
		})
		if err != nil {
			return ConvertResponse{}, fmt.Errorf("fetch config %q: %w", req.ConfigURL, err)
		}
		prof, err := profile.Load(res.Body, req.ConfigURL)
		if err != nil {
			return ConvertResponse{}, fmt.Errorf("load config %q: %w", req.ConfigURL, err)
		}
		resolvedProfile, err = s.profileEngine.Resolve(ctx, prof, processed, profile.ResolveOptions{
			ExpandRules: req.ExpandRules,
			NoCache:     req.NoCache,
			MaxRulesets: s.profileCfg.MaxRulesets,
			MaxRules:    s.profileCfg.MaxRules,
		})
		if err != nil {
			return ConvertResponse{}, fmt.Errorf("resolve profile: %w", err)
		}
	}

	body, err := prod.Produce(processed, producer.ProduceOptions{
		ListOnly: req.ListOnly,
		Profile:  resolvedProfile,
	})
	if err != nil {
		return ConvertResponse{}, fmt.Errorf("produce %s: %w", target, err)
	}

	return ConvertResponse{
		Body:        body,
		ContentType: prod.ContentType(),
		SubInfo:     totalSubInfo,
		Filename:    req.Filename,
		ProxyCount:  len(processed),
		Target:      prod.Name(),
	}, nil
}

// ConvertRuleset fetches a remote ruleset and converts it into the target format.
func (s *ConvertService) ConvertRuleset(ctx context.Context, srcURL, format, target, group string, noResolve, noCache bool) ([]byte, string, error) {
	res, err := s.fetcher.Fetch(ctx, srcURL, fetcher.FetchOptions{NoCache: noCache})
	if err != nil {
		return nil, "", fmt.Errorf("fetch ruleset: %w", err)
	}
	rules, err := ruleset.Parse(res.Body, format, group, noResolve)
	if err != nil {
		return nil, "", fmt.Errorf("parse ruleset: %w", err)
	}
	out, err := ruleset.Format(rules, target)
	if err != nil {
		return nil, "", err
	}
	ct := "text/plain; charset=utf-8"
	if strings.EqualFold(target, "singbox") || strings.EqualFold(target, "sing-box") {
		ct = "application/json; charset=utf-8"
	}
	return out, ct, nil
}

// RenderTemplate renders a Jinja2/pongo2 template string with variables.
func (s *ConvertService) RenderTemplate(_ context.Context, tpl string, vars map[string]any) (string, error) {
	if s.templateRenderer == nil {
		return "", fmt.Errorf("template renderer is not configured")
	}
	return s.templateRenderer.Render(tpl, vars)
}

// FlushCache clears the underlying fetcher cache.
func (s *ConvertService) FlushCache() {
	s.fetcher.FlushCache()
}

func resolveUpstreamUA(explicitUA, clientUA string) string {
	if strings.TrimSpace(explicitUA) != "" {
		return strings.TrimSpace(explicitUA)
	}
	l := strings.ToLower(clientUA)
	for _, kw := range []string{
		"clash", "mihomo", "sing-box", "sfa", "sfi", "sfm", "sft",
		"surge", "loon", "quantumult", "shadowrocket", "stash", "surfboard", "v2ray",
	} {
		if strings.Contains(l, kw) {
			return clientUA
		}
	}
	// Return empty so fetcher.Client uses its proxy-friendly defaultUA (e.g. clash.meta/1.18.0)
	// instead of forwarding curl/browser UAs that upstream panels often block with 403.
	return ""
}
