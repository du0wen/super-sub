package profile_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/model"
	"super-sub/internal/profile"
)

func TestResolveMergesExtraRulesWithDedupAndProviderOrder(t *testing.T) {
	rsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("DOMAIN-SUFFIX,openai.com\nDOMAIN-SUFFIX,chatgpt.com\n"))
	}))
	defer rsSrv.Close()

	fc, err := fetcher.NewClient(config.FetcherConfig{Timeout: 5 * time.Second, AllowPrivateIP: true}, config.CacheConfig{})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	eng := profile.NewEngine(fc, time.Minute)

	// 1. Inline mode: extra_rules merged ahead of remote rules, with deduplication on openai.com
	profInline := model.Profile{
		Name:   "merge-inline",
		Groups: []model.ProxyGroup{{Name: "AI", Type: "select", Proxies: []string{"DIRECT"}}},
		Rulesets: []model.RulesetRef{
			{
				Group:      "AI",
				Source:     rsSrv.URL + "/ai.list",
				Mode:       "inline",
				ExtraRules: []string{"DOMAIN-SUFFIX,my-ai.local", "DOMAIN-SUFFIX,openai.com"},
			},
		},
	}

	resInline, err := eng.Resolve(context.Background(), profInline, nil, profile.ResolveOptions{ExpandRules: true})
	if err != nil {
		t.Fatalf("Resolve inline failed: %v", err)
	}
	if len(resInline.Rules) != 3 {
		t.Fatalf("expected 3 deduplicated rules, got %d: %+v", len(resInline.Rules), resInline.Rules)
	}
	if resInline.Rules[0].Value != "my-ai.local" || resInline.Rules[1].Value != "openai.com" || resInline.Rules[2].Value != "chatgpt.com" {
		t.Fatalf("unexpected merged rule order: %+v", resInline.Rules)
	}
	for _, r := range resInline.Rules {
		if r.Policy != "AI" {
			t.Errorf("expected policy AI, got %q", r.Policy)
		}
	}

	// 2. Provider mode: extra_rules emitted right before RULE-SET
	profProv := model.Profile{
		Name:   "merge-provider",
		Groups: []model.ProxyGroup{{Name: "AI", Type: "select", Proxies: []string{"DIRECT"}}},
		Rulesets: []model.RulesetRef{
			{
				Group:      "AI",
				Source:     rsSrv.URL + "/ai.list",
				Mode:       "provider",
				ExtraRules: []string{"DOMAIN-SUFFIX,my-ai.local"},
			},
		},
	}

	resProv, err := eng.Resolve(context.Background(), profProv, nil, profile.ResolveOptions{ExpandRules: false})
	if err != nil {
		t.Fatalf("Resolve provider failed: %v", err)
	}
	if len(resProv.Rules) != 2 {
		t.Fatalf("expected 2 rules (extra + RULE-SET), got %d: %+v", len(resProv.Rules), resProv.Rules)
	}
	if resProv.Rules[0].Type != "DOMAIN-SUFFIX" || resProv.Rules[0].Value != "my-ai.local" {
		t.Fatalf("expected extra rule first, got %+v", resProv.Rules[0])
	}
	if resProv.Rules[1].Type != "RULE-SET" || resProv.Rules[1].Policy != "AI" {
		t.Fatalf("expected RULE-SET second, got %+v", resProv.Rules[1])
	}
}

func TestResolveSavedRulesetIDCustomAndRemote(t *testing.T) {
	rsSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("DOMAIN-SUFFIX,github.com\n"))
	}))
	defer rsSrv.Close()

	fc, err := fetcher.NewClient(config.FetcherConfig{Timeout: 5 * time.Second, AllowPrivateIP: true}, config.CacheConfig{})
	if err != nil {
		t.Fatalf("NewClient failed: %v", err)
	}
	eng := profile.NewEngine(fc, time.Minute)

	savedMap := map[string]profile.SavedRulesetData{
		"rs-custom": {
			SourceType: "custom",
			Content:    "DOMAIN-SUFFIX,my.lan\nIP-CIDR,10.0.0.0/8",
		},
		"rs-remote": {
			SourceType: "remote",
			URL:        rsSrv.URL + "/dev.list",
			ExtraRules: []string{"DOMAIN-SUFFIX,gist.github.com"},
		},
	}

	prof := model.Profile{
		Name:   "saved-ruleset-test",
		Groups: []model.ProxyGroup{{Name: "Proxy", Type: "select", Proxies: []string{"DIRECT"}}},
		Rulesets: []model.RulesetRef{
			{Group: "DIRECT", RulesetID: "rs-custom"},
			{Group: "Proxy", RulesetID: "rs-remote", Mode: "inline"},
		},
	}

	res, err := eng.Resolve(context.Background(), prof, nil, profile.ResolveOptions{
		ExpandRules: true,
		RulesetLookup: func(_ context.Context, id string) (profile.SavedRulesetData, error) {
			return savedMap[id], nil
		},
	})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if len(res.Rules) != 4 {
		t.Fatalf("expected 4 rules, got %d: %+v", len(res.Rules), res.Rules)
	}
	if res.Rules[0].Value != "my.lan" || res.Rules[0].Policy != "DIRECT" {
		t.Fatalf("unexpected custom rule 0: %+v", res.Rules[0])
	}
	if res.Rules[2].Value != "gist.github.com" || res.Rules[2].Policy != "Proxy" {
		t.Fatalf("unexpected merged remote rule 2: %+v", res.Rules[2])
	}
	if res.Rules[3].Value != "github.com" || res.Rules[3].Policy != "Proxy" {
		t.Fatalf("unexpected remote rule 3: %+v", res.Rules[3])
	}
}
