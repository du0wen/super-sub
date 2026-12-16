package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/jsruntime"
	"super-sub/internal/model"
	"super-sub/internal/parser"
	"super-sub/internal/pipeline"
	"super-sub/internal/pipeline/filter"
	"super-sub/internal/pipeline/operator"
	"super-sub/internal/producer"
	"super-sub/internal/profile"
	"super-sub/internal/ruleset"
	"super-sub/internal/store"
)

// PreviewResult contains the before/after counts and processed proxies for a subscription preview.
type PreviewResult struct {
	RawCount       int                    `json:"raw_count"`
	ProcessedCount int                    `json:"processed_count"`
	SubInfo        model.SubscriptionInfo `json:"sub_info"`
	Proxies        []model.Proxy          `json:"proxies"`
}

// StatefulService handles persisted subscriptions, collections, operators, profiles, and share tokens.
type StatefulService struct {
	store         store.Store
	fetcher       *fetcher.Client
	producers     *producer.Registry
	profileEngine *profile.Engine
	jsSandbox     *jsruntime.Sandbox
	profileCfg    config.ProfileConfig
}

// NewStatefulService constructs a StatefulService.
func NewStatefulService(
	st store.Store,
	f *fetcher.Client,
	reg *producer.Registry,
	profEngine *profile.Engine,
	js *jsruntime.Sandbox,
	profCfg config.ProfileConfig,
) *StatefulService {
	return &StatefulService{
		store:         st,
		fetcher:       f,
		producers:     reg,
		profileEngine: profEngine,
		jsSandbox:     js,
		profileCfg:    profCfg,
	}
}

func newID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func newToken() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

// --- Subscriptions ---

func (s *StatefulService) ListSubscriptions(ctx context.Context) ([]store.Subscription, error) {
	return s.store.ListSubscriptions(ctx)
}

func (s *StatefulService) GetSubscription(ctx context.Context, id string) (store.Subscription, error) {
	return s.store.GetSubscription(ctx, id)
}

func (s *StatefulService) CreateSubscription(ctx context.Context, sub store.Subscription) (store.Subscription, error) {
	if strings.TrimSpace(sub.Name) == "" {
		return store.Subscription{}, fmt.Errorf("subscription name is required")
	}
	if sub.SourceType == "" {
		if sub.URL != "" {
			sub.SourceType = "remote"
		} else {
			sub.SourceType = "local"
		}
	}
	if sub.ID == "" {
		sub.ID = newID()
	}
	return s.store.CreateSubscription(ctx, sub)
}

func (s *StatefulService) UpdateSubscription(ctx context.Context, sub store.Subscription) (store.Subscription, error) {
	if sub.ID == "" {
		return store.Subscription{}, fmt.Errorf("subscription id is required")
	}
	return s.store.UpdateSubscription(ctx, sub)
}

func (s *StatefulService) DeleteSubscription(ctx context.Context, id string) error {
	return s.store.DeleteSubscription(ctx, id)
}

// --- Collections ---

func (s *StatefulService) ListCollections(ctx context.Context) ([]store.Collection, error) {
	return s.store.ListCollections(ctx)
}

func (s *StatefulService) GetCollection(ctx context.Context, id string) (store.Collection, error) {
	return s.store.GetCollection(ctx, id)
}

func (s *StatefulService) CreateCollection(ctx context.Context, col store.Collection) (store.Collection, error) {
	if strings.TrimSpace(col.Name) == "" {
		return store.Collection{}, fmt.Errorf("collection name is required")
	}
	if col.ID == "" {
		col.ID = newID()
	}
	return s.store.CreateCollection(ctx, col)
}

func (s *StatefulService) UpdateCollection(ctx context.Context, col store.Collection) (store.Collection, error) {
	if col.ID == "" {
		return store.Collection{}, fmt.Errorf("collection id is required")
	}
	return s.store.UpdateCollection(ctx, col)
}

func (s *StatefulService) DeleteCollection(ctx context.Context, id string) error {
	return s.store.DeleteCollection(ctx, id)
}

// --- Operators ---

func (s *StatefulService) ListOperators(ctx context.Context) ([]store.SavedOperator, error) {
	return s.store.ListOperators(ctx)
}

func (s *StatefulService) GetOperator(ctx context.Context, id string) (store.SavedOperator, error) {
	return s.store.GetOperator(ctx, id)
}

func (s *StatefulService) CreateOperator(ctx context.Context, op store.SavedOperator) (store.SavedOperator, error) {
	if strings.TrimSpace(op.Name) == "" {
		return store.SavedOperator{}, fmt.Errorf("operator name is required")
	}
	if op.ID == "" {
		op.ID = newID()
	}
	return s.store.CreateOperator(ctx, op)
}

func (s *StatefulService) UpdateOperator(ctx context.Context, op store.SavedOperator) (store.SavedOperator, error) {
	if op.ID == "" {
		return store.SavedOperator{}, fmt.Errorf("operator id is required")
	}
	return s.store.UpdateOperator(ctx, op)
}

func (s *StatefulService) DeleteOperator(ctx context.Context, id string) error {
	return s.store.DeleteOperator(ctx, id)
}

// --- Rulesets ---

type RulesetPreviewResult struct {
	Count int          `json:"count"`
	Rules []model.Rule `json:"rules"`
}

func (s *StatefulService) ListRulesets(ctx context.Context) ([]store.SavedRuleset, error) {
	return s.store.ListRulesets(ctx)
}

func (s *StatefulService) GetRuleset(ctx context.Context, id string) (store.SavedRuleset, error) {
	return s.store.GetRuleset(ctx, id)
}

func (s *StatefulService) CreateRuleset(ctx context.Context, rs store.SavedRuleset) (store.SavedRuleset, error) {
	if strings.TrimSpace(rs.Name) == "" {
		return store.SavedRuleset{}, fmt.Errorf("ruleset name is required")
	}
	if rs.SourceType == "" {
		rs.SourceType = "custom"
	}
	if rs.SourceType == "remote" && strings.TrimSpace(rs.URL) == "" {
		return store.SavedRuleset{}, fmt.Errorf("url is required for remote ruleset")
	}
	if rs.SourceType == "custom" && strings.TrimSpace(rs.Content) == "" {
		return store.SavedRuleset{}, fmt.Errorf("content is required for custom ruleset")
	}
	if rs.ID == "" {
		rs.ID = newID()
	}
	return s.store.CreateRuleset(ctx, rs)
}

func (s *StatefulService) UpdateRuleset(ctx context.Context, rs store.SavedRuleset) (store.SavedRuleset, error) {
	if rs.ID == "" {
		return store.SavedRuleset{}, fmt.Errorf("ruleset id is required")
	}
	if strings.TrimSpace(rs.Name) == "" {
		return store.SavedRuleset{}, fmt.Errorf("ruleset name is required")
	}
	return s.store.UpdateRuleset(ctx, rs)
}

func (s *StatefulService) DeleteRuleset(ctx context.Context, id string) error {
	return s.store.DeleteRuleset(ctx, id)
}

func (s *StatefulService) PreviewRuleset(ctx context.Context, id string) (RulesetPreviewResult, error) {
	rs, err := s.store.GetRuleset(ctx, id)
	if err != nil {
		return RulesetPreviewResult{}, err
	}
	var base []model.Rule
	if rs.SourceType == "remote" {
		res, err := s.fetcher.Fetch(ctx, rs.URL, fetcher.FetchOptions{})
		if err != nil {
			return RulesetPreviewResult{}, fmt.Errorf("fetch ruleset %q: %w", rs.URL, err)
		}
		base, err = ruleset.Parse(res.Body, rs.Format, "", false)
		if err != nil {
			return RulesetPreviewResult{}, fmt.Errorf("parse ruleset %q: %w", rs.URL, err)
		}
	} else {
		fmtName := rs.Format
		if fmtName == "" {
			fmtName = "list"
		}
		base, err = ruleset.Parse([]byte(rs.Content), fmtName, "", false)
		if err != nil {
			return RulesetPreviewResult{}, fmt.Errorf("parse custom ruleset: %w", err)
		}
	}
	if len(rs.ExtraRules) > 0 {
		extra, err := ruleset.Parse([]byte(strings.Join(rs.ExtraRules, "\n")), "list", "", false)
		if err != nil {
			return RulesetPreviewResult{}, fmt.Errorf("parse extra rules: %w", err)
		}
		base = append(extra, base...)
	}
	return RulesetPreviewResult{Count: len(base), Rules: base}, nil
}

func (s *StatefulService) lookupSavedRuleset(ctx context.Context, id string) (profile.SavedRulesetData, error) {
	rs, err := s.store.GetRuleset(ctx, id)
	if err != nil {
		return profile.SavedRulesetData{}, err
	}
	return profile.SavedRulesetData{
		SourceType: rs.SourceType,
		URL:        rs.URL,
		Format:     rs.Format,
		Content:    rs.Content,
		ExtraRules: rs.ExtraRules,
	}, nil
}

// --- Profiles ---

func (s *StatefulService) ListProfiles(ctx context.Context) ([]store.SavedProfile, error) {
	return s.store.ListProfiles(ctx)
}

func (s *StatefulService) GetProfile(ctx context.Context, id string) (store.SavedProfile, error) {
	return s.store.GetProfile(ctx, id)
}

func (s *StatefulService) CreateProfile(ctx context.Context, prof store.SavedProfile) (store.SavedProfile, error) {
	if strings.TrimSpace(prof.Name) == "" {
		prof.Name = prof.Profile.Name
	}
	if strings.TrimSpace(prof.Name) == "" {
		return store.SavedProfile{}, fmt.Errorf("profile name is required")
	}
	if prof.Profile.Name == "" {
		prof.Profile.Name = prof.Name
	}
	if prof.ID == "" {
		prof.ID = newID()
	}
	return s.store.CreateProfile(ctx, prof)
}

func (s *StatefulService) UpdateProfile(ctx context.Context, prof store.SavedProfile) (store.SavedProfile, error) {
	if prof.ID == "" {
		return store.SavedProfile{}, fmt.Errorf("profile id is required")
	}
	return s.store.UpdateProfile(ctx, prof)
}

func (s *StatefulService) DeleteProfile(ctx context.Context, id string) error {
	return s.store.DeleteProfile(ctx, id)
}

// ImportProfile compiles a third-party profile (Clash/Mihomo YAML, Sing-box JSON, Surge .conf, ACL4SSR .ini, or native YAML/JSON) and persists it.
func (s *StatefulService) ImportProfile(ctx context.Context, name, rawContent, sourceURL, format string) (store.SavedProfile, error) {
	var content []byte
	if strings.TrimSpace(sourceURL) != "" {
		res, err := s.fetcher.Fetch(ctx, sourceURL, fetcher.FetchOptions{})
		if err != nil {
			return store.SavedProfile{}, fmt.Errorf("fetch profile %q: %w", sourceURL, err)
		}
		content = res.Body
	} else {
		content = []byte(rawContent)
	}
	if len(content) == 0 {
		return store.SavedProfile{}, fmt.Errorf("either content or url is required")
	}

	prof, err := profile.LoadWithFormat(content, name, format)
	if err != nil {
		return store.SavedProfile{}, err
	}
	if name == "" {
		name = prof.Name
	}
	return s.CreateProfile(ctx, store.SavedProfile{
		Name:    name,
		Profile: prof,
	})
}

// ImportACL4SSRProfile compiles an ACL4SSR .ini (from raw text or remote URL) into a native Profile and persists it.
func (s *StatefulService) ImportACL4SSRProfile(ctx context.Context, name, rawINI, iniURL string) (store.SavedProfile, error) {
	return s.ImportProfile(ctx, name, rawINI, iniURL, "acl4ssr")
}

// --- Share Tokens ---

func (s *StatefulService) ListShareTokens(ctx context.Context) ([]store.ShareToken, error) {
	return s.store.ListShareTokens(ctx)
}

func (s *StatefulService) CreateShareToken(ctx context.Context, st store.ShareToken) (store.ShareToken, error) {
	if st.ResourceType != "subscription" && st.ResourceType != "collection" {
		return store.ShareToken{}, fmt.Errorf("resource_type must be 'subscription' or 'collection'")
	}
	if strings.TrimSpace(st.ResourceID) == "" {
		return store.ShareToken{}, fmt.Errorf("resource_id is required")
	}
	if st.ID == "" {
		st.ID = newID()
	}
	if st.Token == "" {
		st.Token = newToken()
	}
	if st.Name == "" {
		st.Name = st.ResourceType + "-" + st.ResourceID
	}
	return s.store.CreateShareToken(ctx, st)
}

func (s *StatefulService) DeleteShareToken(ctx context.Context, id string) error {
	return s.store.DeleteShareToken(ctx, id)
}

// --- Preview & Share Resolution ---

// PreviewSubscription fetches/parses a subscription and runs its operator pipeline.
func (s *StatefulService) PreviewSubscription(ctx context.Context, id string) (PreviewResult, error) {
	sub, err := s.store.GetSubscription(ctx, id)
	if err != nil {
		return PreviewResult{}, err
	}
	rawProxies, subInfo, err := s.fetchAndParseSub(ctx, sub, false)
	if err != nil {
		return PreviewResult{}, err
	}
	chain, err := s.buildOperatorChain(sub.Operators)
	if err != nil {
		return PreviewResult{}, err
	}
	processed, err := chain.Run(ctx, rawProxies)
	if err != nil {
		return PreviewResult{}, err
	}
	return PreviewResult{
		RawCount:       len(rawProxies),
		ProcessedCount: len(processed),
		SubInfo:        subInfo,
		Proxies:        processed,
	}, nil
}

// ResolveShare resolves a share token into a rendered client configuration.
func (s *StatefulService) ResolveShare(ctx context.Context, tokenStr, targetOverride string, listOnly, expandRules, noCache bool, userAgent string) (ConvertResponse, error) {
	st, err := s.store.GetShareTokenByToken(ctx, tokenStr)
	if err != nil {
		return ConvertResponse{}, err
	}
	if st.ExpiresAt != nil && time.Now().UTC().After(*st.ExpiresAt) {
		return ConvertResponse{}, store.ErrNotFound
	}

	target := strings.TrimSpace(targetOverride)
	if target == "" {
		target = st.DefaultTarget
	}
	if target == "" || strings.EqualFold(target, "auto") {
		target = producer.DetectTargetFromUA(userAgent)
	}

	prod, err := s.producers.Get(target)
	if err != nil {
		return ConvertResponse{}, err
	}

	var (
		proxies   []model.Proxy
		subInfo   model.SubscriptionInfo
		profileID = st.ProfileID
	)

	switch st.ResourceType {
	case "subscription":
		sub, err := s.store.GetSubscription(ctx, st.ResourceID)
		if err != nil {
			return ConvertResponse{}, err
		}
		if profileID == "" {
			profileID = sub.ProfileID
		}
		raw, si, err := s.fetchAndParseSub(ctx, sub, noCache)
		if err != nil {
			return ConvertResponse{}, err
		}
		chain, err := s.buildOperatorChain(sub.Operators)
		if err != nil {
			return ConvertResponse{}, err
		}
		proxies, err = chain.Run(ctx, raw)
		if err != nil {
			return ConvertResponse{}, err
		}
		subInfo = si

	case "collection":
		col, err := s.store.GetCollection(ctx, st.ResourceID)
		if err != nil {
			return ConvertResponse{}, err
		}
		if profileID == "" {
			profileID = col.ProfileID
		}
		subResults := make([][]model.Proxy, len(col.SubscriptionIDs))
		subInfos := make([]model.SubscriptionInfo, len(col.SubscriptionIDs))

		g, gctx := errgroup.WithContext(ctx)
		for i, subID := range col.SubscriptionIDs {
			i, subID := i, subID
			g.Go(func() error {
				sub, err := s.store.GetSubscription(gctx, subID)
				if err != nil {
					return err
				}
				raw, si, err := s.fetchAndParseSub(gctx, sub, noCache)
				if err != nil {
					return err
				}
				chain, err := s.buildOperatorChain(sub.Operators)
				if err != nil {
					return err
				}
				proc, err := chain.Run(gctx, raw)
				if err != nil {
					return err
				}
				subResults[i] = proc
				subInfos[i] = si
				return nil
			})
		}
		if err := g.Wait(); err != nil {
			return ConvertResponse{}, err
		}
		for i := range col.SubscriptionIDs {
			proxies = append(proxies, subResults[i]...)
			subInfo.Merge(subInfos[i])
		}
		colChain, err := s.buildOperatorChain(col.Operators)
		if err != nil {
			return ConvertResponse{}, err
		}
		proxies, err = colChain.Run(ctx, proxies)
		if err != nil {
			return ConvertResponse{}, err
		}
	default:
		return ConvertResponse{}, fmt.Errorf("unsupported resource type %q", st.ResourceType)
	}

	var resolvedProfile *profile.ResolvedProfile
	if profileID != "" && s.profileEngine != nil {
		savedProf, err := s.store.GetProfile(ctx, profileID)
		if err != nil {
			return ConvertResponse{}, err
		}
		resolvedProfile, err = s.profileEngine.Resolve(ctx, savedProf.Profile, proxies, profile.ResolveOptions{
			ExpandRules:   expandRules,
			NoCache:       noCache,
			MaxRulesets:   s.profileCfg.MaxRulesets,
			MaxRules:      s.profileCfg.MaxRules,
			RulesetLookup: s.lookupSavedRuleset,
		})
		if err != nil {
			return ConvertResponse{}, err
		}
	}

	body, err := prod.Produce(proxies, producer.ProduceOptions{
		ListOnly: listOnly,
		Profile:  resolvedProfile,
	})
	if err != nil {
		return ConvertResponse{}, err
	}

	return ConvertResponse{
		Body:        body,
		ContentType: prod.ContentType(),
		SubInfo:     subInfo,
		ProxyCount:  len(proxies),
		Target:      prod.Name(),
	}, nil
}

// ResolveShareRules resolves only the routing rules for a share token's bound profile.
func (s *StatefulService) ResolveShareRules(ctx context.Context, tokenStr, targetOverride string, noCache bool, userAgent string) ([]byte, string, error) {
	st, err := s.store.GetShareTokenByToken(ctx, tokenStr)
	if err != nil {
		return nil, "", err
	}
	if st.ExpiresAt != nil && time.Now().UTC().After(*st.ExpiresAt) {
		return nil, "", store.ErrNotFound
	}

	profileID := st.ProfileID
	if profileID == "" {
		switch st.ResourceType {
		case "subscription":
			sub, err := s.store.GetSubscription(ctx, st.ResourceID)
			if err != nil {
				return nil, "", err
			}
			profileID = sub.ProfileID
		case "collection":
			col, err := s.store.GetCollection(ctx, st.ResourceID)
			if err != nil {
				return nil, "", err
			}
			profileID = col.ProfileID
		}
	}
	if profileID == "" {
		return nil, "", fmt.Errorf("no profile bound to share token %q", tokenStr)
	}
	if s.profileEngine == nil {
		return nil, "", fmt.Errorf("profile engine is not configured")
	}

	savedProf, err := s.store.GetProfile(ctx, profileID)
	if err != nil {
		return nil, "", err
	}
	resolved, err := s.profileEngine.Resolve(ctx, savedProf.Profile, nil, profile.ResolveOptions{
		ExpandRules:   true,
		NoCache:       noCache,
		MaxRulesets:   s.profileCfg.MaxRulesets,
		MaxRules:      s.profileCfg.MaxRules,
		RulesetLookup: s.lookupSavedRuleset,
	})
	if err != nil {
		return nil, "", err
	}

	target := strings.TrimSpace(targetOverride)
	if target == "" {
		target = st.DefaultTarget
	}
	if target == "" || strings.EqualFold(target, "auto") {
		target = producer.DetectTargetFromUA(userAgent)
	}
	switch strings.ToLower(target) {
	case "mihomo", "clashmeta", "clash.meta", "meta", "stash":
		target = "clash"
	}

	out, err := ruleset.Format(resolved.Rules, target)
	if err != nil {
		return nil, "", err
	}
	ct := "text/plain; charset=utf-8"
	if strings.EqualFold(target, "singbox") || strings.EqualFold(target, "sing-box") {
		ct = "application/json; charset=utf-8"
	}
	return out, ct, nil
}

func (s *StatefulService) fetchAndParseSub(ctx context.Context, sub store.Subscription, noCache bool) ([]model.Proxy, model.SubscriptionInfo, error) {
	if sub.SourceType == "local" || (sub.URL == "" && sub.Content != "") {
		proxies, err := parser.Parse([]byte(sub.Content), sub.Name)
		return proxies, model.SubscriptionInfo{}, err
	}
	res, err := s.fetcher.Fetch(ctx, sub.URL, fetcher.FetchOptions{
		UserAgent: sub.UserAgent,
		NoCache:   noCache,
	})
	if err != nil {
		return nil, model.SubscriptionInfo{}, err
	}
	proxies, err := parser.Parse(res.Body, sub.Name)
	return proxies, res.SubInfo, err
}

func (s *StatefulService) buildOperatorChain(specs []store.OperatorSpec) (*pipeline.Chain, error) {
	var procs []pipeline.Processor
	for _, spec := range specs {
		if !spec.Enabled {
			continue
		}
		switch spec.Type {
		case "useless":
			procs = append(procs, filter.UselessFilter{})
		case "regex_include":
			patterns := getStringSlice(spec.Config, "patterns")
			f, err := filter.NewRegexFilter(patterns, true)
			if err != nil {
				return nil, err
			}
			procs = append(procs, f)
		case "regex_exclude":
			patterns := getStringSlice(spec.Config, "patterns")
			f, err := filter.NewRegexFilter(patterns, false)
			if err != nil {
				return nil, err
			}
			procs = append(procs, f)
		case "rename":
			rules := getStringSlice(spec.Config, "rules")
			op, err := operator.ParseSubconverterRename(rules)
			if err != nil {
				return nil, err
			}
			procs = append(procs, op)
		case "emoji":
			add := true
			if v, ok := spec.Config["add"].(bool); ok {
				add = v
			}
			procs = append(procs, operator.FlagEmojiOperator{Add: add, Remove: !add})
		case "append_type":
			procs = append(procs, operator.AppendTypeOperator{})
		case "dedup":
			procs = append(procs, operator.DeduplicateOperator{Mode: operator.DedupRename})
		case "sort":
			order := operator.SortAsc
			if v, ok := spec.Config["order"].(string); ok && v == "desc" {
				order = operator.SortDesc
			}
			procs = append(procs, operator.SortOperator{Order: order})
		case "quick_setting":
			procs = append(procs, operator.QuickSettingOperator{
				UDP:            getConfigTriBool(spec.Config, "udp"),
				TFO:            getConfigTriBool(spec.Config, "tfo"),
				SkipCertVerify: getConfigTriBool(spec.Config, "scv", "skip_cert_verify"),
			})
		case "js_operator", "js_filter", "custom":
			if s.jsSandbox != nil && spec.Script != "" {
				procs = append(procs, &jsruntime.ScriptOperator{
					Sandbox: s.jsSandbox,
					Script:  spec.Script,
					Args:    spec.Config,
				})
			}
		}
	}
	return &pipeline.Chain{Processors: procs}, nil
}

func getStringSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok || raw == nil {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	case string:
		if v != "" {
			return []string{v}
		}
	}
	return nil
}

func getConfigTriBool(m map[string]any, keys ...string) model.TriBool {
	if m == nil {
		return model.TriUnset
	}
	for _, k := range keys {
		raw, ok := m[k]
		if !ok || raw == nil {
			continue
		}
		switch v := raw.(type) {
		case bool:
			return model.FromBool(v)
		case string:
			switch strings.ToLower(strings.TrimSpace(v)) {
			case "true", "1":
				return model.TriTrue
			case "false", "0":
				return model.TriFalse
			}
		}
	}
	return model.TriUnset
}
