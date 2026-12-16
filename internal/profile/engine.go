package profile

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"

	"super-sub/internal/fetcher"
	"super-sub/internal/model"
	"super-sub/internal/ruleset"
)

// ResolvedGroup is a proxy group whose node list has been populated against proxies.
type ResolvedGroup struct {
	Name      string
	Type      string
	Proxies   []string
	URL       string
	Interval  int
	Tolerance int
}

// ResolvedProfile is the fully resolved routing profile ready for target producers.
type ResolvedProfile struct {
	Name          string
	Groups        []ResolvedGroup
	Rules         []model.Rule
	RuleProviders map[string]model.RulesetRef
	BaseTemplates map[string]string
}

// SavedRulesetData represents a persisted ruleset loaded by RulesetLookup.
type SavedRulesetData struct {
	SourceType string
	URL        string
	Format     string
	Content    string
	ExtraRules []string
}

// ResolveOptions controls how a Profile is resolved.
type ResolveOptions struct {
	ExpandRules   bool
	NoCache       bool
	MaxRulesets   int
	MaxRules      int
	RulesetLookup func(ctx context.Context, id string) (SavedRulesetData, error)
}

// Engine resolves Profile IRs against concrete proxies and remote rulesets.
type Engine struct {
	fetcher    *fetcher.Client
	rulesetTTL time.Duration
}

// NewEngine creates a profile resolution Engine.
func NewEngine(f *fetcher.Client, rulesetTTL time.Duration) *Engine {
	if rulesetTTL <= 0 {
		rulesetTTL = 6 * time.Hour
	}
	return &Engine{
		fetcher:    f,
		rulesetTTL: rulesetTTL,
	}
}

// Resolve evaluates proxy group filters and fetches/parses rulesets concurrently.
func (e *Engine) Resolve(ctx context.Context, prof model.Profile, proxies []model.Proxy, opts ResolveOptions) (*ResolvedProfile, error) {
	resolved := &ResolvedProfile{
		Name:          prof.Name,
		Groups:        make([]ResolvedGroup, 0, len(prof.Groups)),
		RuleProviders: make(map[string]model.RulesetRef),
		BaseTemplates: prof.BaseTemplates,
	}

	for _, g := range prof.Groups {
		rg, err := resolveGroup(g, proxies)
		if err != nil {
			return nil, fmt.Errorf("resolve group %q: %w", g.Name, err)
		}
		resolved.Groups = append(resolved.Groups, rg)
	}

	totalRulesets := 0
	for _, ref := range prof.Rulesets {
		if ids := ref.AllRulesetIDs(); len(ids) > 1 {
			totalRulesets += len(ids)
		} else {
			totalRulesets++
		}
	}
	if opts.MaxRulesets > 0 && totalRulesets > opts.MaxRulesets {
		return nil, fmt.Errorf("ruleset count %d exceeds max_rulesets (%d)", totalRulesets, opts.MaxRulesets)
	}

	type providerEntry struct {
		name string
		ref  model.RulesetRef
	}
	type rsResult struct {
		rules     []model.Rule
		providers []providerEntry
	}
	rsResults := make([]rsResult, len(prof.Rulesets))

	g, gctx := errgroup.WithContext(ctx)
	for i, ref := range prof.Rulesets {
		i, ref := i, ref
		g.Go(func() error {
			if ids := ref.AllRulesetIDs(); len(ids) > 0 {
				if opts.RulesetLookup == nil {
					return fmt.Errorf("ruleset_id %q referenced but no lookup is configured", ids[0])
				}
				combinedRules, err := parseExtraRules(ref.ExtraRules, ref.Group, ref.NoResolve)
				if err != nil {
					return fmt.Errorf("parse extra_rules for %q: %w", ref.Group, err)
				}
				var providers []providerEntry

				for idx, rsID := range ids {
					saved, err := opts.RulesetLookup(gctx, rsID)
					if err != nil {
						return fmt.Errorf("lookup ruleset %q: %w", rsID, err)
					}
					savedExtra, err := parseExtraRules(saved.ExtraRules, ref.Group, ref.NoResolve)
					if err != nil {
						return fmt.Errorf("parse extra_rules for %q: %w", rsID, err)
					}
					combinedRules = mergeAndDedupRules(combinedRules, savedExtra)

					if saved.SourceType == "custom" {
						fmtName := saved.Format
						if fmtName == "" {
							fmtName = "list"
						}
						rules, err := ruleset.Parse([]byte(saved.Content), fmtName, ref.Group, ref.NoResolve)
						if err != nil {
							return fmt.Errorf("parse custom ruleset %q: %w", rsID, err)
						}
						combinedRules = mergeAndDedupRules(combinedRules, rules)
						continue
					}

					// Remote saved ruleset
					remoteRef := ref
					remoteRef.RulesetID = ""
					remoteRef.RulesetIDs = nil
					remoteRef.Source = saved.URL
					if remoteRef.Format == "" {
						remoteRef.Format = saved.Format
					}
					expand := opts.ExpandRules || strings.EqualFold(remoteRef.Mode, "inline")
					if !expand {
						provName := fmt.Sprintf("ruleset_%d", i+1)
						if len(ids) > 1 {
							provName = fmt.Sprintf("ruleset_%d_%d", i+1, idx+1)
						}
						providers = append(providers, providerEntry{name: provName, ref: remoteRef})
						combinedRules = append(combinedRules, model.Rule{
							Type:      "RULE-SET",
							Value:     provName,
							Policy:    remoteRef.Group,
							NoResolve: remoteRef.NoResolve,
						})
						continue
					}
					res, err := e.fetcher.Fetch(gctx, remoteRef.Source, fetcher.FetchOptions{
						NoCache: opts.NoCache,
						TTL:     e.rulesetTTL,
					})
					if err != nil {
						return fmt.Errorf("fetch ruleset %q: %w", remoteRef.Source, err)
					}
					rules, err := ruleset.Parse(res.Body, remoteRef.Format, remoteRef.Group, remoteRef.NoResolve)
					if err != nil {
						return fmt.Errorf("parse ruleset %q: %w", remoteRef.Source, err)
					}
					combinedRules = mergeAndDedupRules(combinedRules, rules)
				}

				rsResults[i] = rsResult{
					rules:     combinedRules,
					providers: providers,
				}
				return nil
			}

			extraRules, err := parseExtraRules(ref.ExtraRules, ref.Group, ref.NoResolve)
			if err != nil {
				return fmt.Errorf("parse extra_rules for %q: %w", ref.Source, err)
			}

			if ref.Format == "inline" || strings.HasPrefix(strings.TrimSpace(ref.Source), "[]") {
				rules, err := ruleset.Parse([]byte(ref.Source), "inline", ref.Group, ref.NoResolve)
				if err != nil {
					return err
				}
				rsResults[i] = rsResult{rules: mergeAndDedupRules(extraRules, rules)}
				return nil
			}

			isRemote := strings.HasPrefix(strings.ToLower(ref.Source), "http://") ||
				strings.HasPrefix(strings.ToLower(ref.Source), "https://")
			if !isRemote {
				if len(extraRules) > 0 {
					rsResults[i] = rsResult{rules: extraRules}
				}
				return nil
			}

			expand := opts.ExpandRules || strings.EqualFold(ref.Mode, "inline")
			if !expand {
				provName := fmt.Sprintf("ruleset_%d", i+1)
				rsRules := append(extraRules, model.Rule{
					Type:      "RULE-SET",
					Value:     provName,
					Policy:    ref.Group,
					NoResolve: ref.NoResolve,
				})
				rsResults[i] = rsResult{
					providers: []providerEntry{{name: provName, ref: ref}},
					rules:     rsRules,
				}
				return nil
			}

			res, err := e.fetcher.Fetch(gctx, ref.Source, fetcher.FetchOptions{
				NoCache: opts.NoCache,
				TTL:     e.rulesetTTL,
			})
			if err != nil {
				return fmt.Errorf("fetch ruleset %q: %w", ref.Source, err)
			}
			rules, err := ruleset.Parse(res.Body, ref.Format, ref.Group, ref.NoResolve)
			if err != nil {
				return fmt.Errorf("parse ruleset %q: %w", ref.Source, err)
			}
			rsResults[i] = rsResult{rules: mergeAndDedupRules(extraRules, rules)}
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	for _, r := range rsResults {
		for _, p := range r.providers {
			resolved.RuleProviders[p.name] = p.ref
		}
		resolved.Rules = append(resolved.Rules, r.rules...)
		if opts.MaxRules > 0 && len(resolved.Rules) > opts.MaxRules {
			return nil, fmt.Errorf("total rules (%d) exceed max_rules (%d)", len(resolved.Rules), opts.MaxRules)
		}
	}

	return resolved, nil
}

func parseExtraRules(lines []string, group string, noResolve bool) ([]model.Rule, error) {
	cleaned := make([]string, 0, len(lines))
	for _, l := range lines {
		if t := strings.TrimSpace(l); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	if len(cleaned) == 0 {
		return nil, nil
	}
	return ruleset.Parse([]byte(strings.Join(cleaned, "\n")), "list", group, noResolve)
}

func mergeAndDedupRules(extra, base []model.Rule) []model.Rule {
	if len(extra) == 0 {
		return base
	}
	out := make([]model.Rule, 0, len(extra)+len(base))
	seen := make(map[string]struct{}, len(extra)+len(base))
	add := func(r model.Rule) {
		tUpper := strings.ToUpper(r.Type)
		if tUpper != "RULE-SET" && tUpper != "MATCH" {
			key := tUpper + "\x00" + strings.ToLower(r.Value)
			if _, ok := seen[key]; ok {
				return
			}
			seen[key] = struct{}{}
		}
		out = append(out, r)
	}
	for _, r := range extra {
		add(r)
	}
	for _, r := range base {
		add(r)
	}
	return out
}

func resolveGroup(g model.ProxyGroup, proxies []model.Proxy) (ResolvedGroup, error) {
	rg := ResolvedGroup{
		Name:      g.Name,
		Type:      g.Type,
		URL:       g.URL,
		Interval:  g.Interval,
		Tolerance: g.Tolerance,
	}
	if rg.Type == "" {
		rg.Type = "select"
	}
	if (rg.Type == "url-test" || rg.Type == "fallback" || rg.Type == "load-balance") && rg.URL == "" {
		rg.URL = "https://www.gstatic.com/generate_204"
	}
	if (rg.Type == "url-test" || rg.Type == "fallback" || rg.Type == "load-balance") && rg.Interval <= 0 {
		rg.Interval = 300
	}

	seen := make(map[string]bool)
	addUnique := func(name string) {
		if name == "" || seen[name] {
			return
		}
		seen[name] = true
		rg.Proxies = append(rg.Proxies, name)
	}

	for _, p := range g.Proxies {
		addUnique(p)
	}

	if g.Filter != "" {
		re, err := regexp.Compile(g.Filter)
		if err != nil {
			return ResolvedGroup{}, fmt.Errorf("invalid filter regex %q: %w", g.Filter, err)
		}
		for _, p := range proxies {
			if re.MatchString(p.Name) {
				addUnique(p.Name)
			}
		}
	}

	if len(rg.Proxies) == 0 {
		rg.Proxies = []string{"DIRECT"}
	}
	return rg, nil
}
