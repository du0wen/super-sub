package profile_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"super-sub/internal/config"
	"super-sub/internal/fetcher"
	"super-sub/internal/model"
	"super-sub/internal/profile"
)

func TestACL4SSRAndPongo2(t *testing.T) {
	rsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("DOMAIN-SUFFIX,openai.com\nIP-CIDR,1.2.3.0/24,no-resolve\n"))
	}))
	defer rsServer.Close()

	ini := `
[custom]
custom_proxy_group=Proxy` + "`select`" + `[]Auto` + "`[]HK`[]DIRECT" + `
custom_proxy_group=Auto` + "`url-test`" + `.*` + "`http://www.gstatic.com/generate_204`300,,50" + `
custom_proxy_group=HK` + "`url-test`" + `(香港|HK)` + "`http://www.gstatic.com/generate_204`300" + `
ruleset=Proxy,` + rsServer.URL + `
ruleset=DIRECT,[]GEOIP,CN
ruleset=Proxy,[]FINAL
`
	prof, err := profile.Load([]byte(ini), "test.ini")
	if err != nil {
		t.Fatal(err)
	}
	if len(prof.Groups) != 3 || len(prof.Rulesets) != 3 {
		t.Fatalf("unexpected parsed profile: groups=%d rulesets=%d", len(prof.Groups), len(prof.Rulesets))
	}

	fc, err := fetcher.NewClient(config.FetcherConfig{
		AllowPrivateIP: true,
		Timeout:        5 * time.Second,
	}, config.CacheConfig{})
	if err != nil {
		t.Fatal(err)
	}
	eng := profile.NewEngine(fc, time.Minute)
	proxies := []model.Proxy{
		{Name: "HK-01", Type: model.TypeSS},
		{Name: "US-01", Type: model.TypeVMess},
	}

	resolved, err := eng.Resolve(context.Background(), prof, proxies, profile.ResolveOptions{ExpandRules: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Groups[2].Proxies) != 1 || resolved.Groups[2].Proxies[0] != "HK-01" {
		t.Fatalf("expected HK group to match HK-01, got: %+v", resolved.Groups[2].Proxies)
	}
	if len(resolved.Rules) != 4 {
		t.Fatalf("expected 4 resolved rules, got %d: %+v", len(resolved.Rules), resolved.Rules)
	}

	renderer := profile.NewPongo2Renderer()
	rendered, err := renderer.Render(`{% if target == "mihomo" %}port: {{ default(port, 7890) }}{% endif %}`, map[string]any{
		"target": "mihomo",
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(rendered) != "port: 7890" {
		t.Fatalf("unexpected template render: %q", rendered)
	}
}
