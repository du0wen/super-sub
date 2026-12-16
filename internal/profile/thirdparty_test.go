package profile

import (
	"testing"
)

func TestLoadThirdPartyFormats(t *testing.T) {
	t.Run("ClashYAML", func(t *testing.T) {
		raw := []byte(`
proxy-groups:
  - name: Proxy
    type: select
    proxies: [Auto, DIRECT]
  - name: Auto
    type: url-test
    url: http://www.gstatic.com/generate_204
    interval: 300
rule-providers:
  apple:
    type: http
    behavior: domain
    url: https://example.com/apple.yaml
    interval: 86400
rules:
  - RULE-SET,apple,DIRECT
  - GEOIP,CN,DIRECT,no-resolve
  - MATCH,Proxy
`)
		prof, err := Load(raw, "clash-test")
		if err != nil {
			t.Fatalf("Load clash yaml failed: %v", err)
		}
		if len(prof.Groups) != 2 || prof.Groups[0].Name != "Proxy" {
			t.Fatalf("unexpected groups: %+v", prof.Groups)
		}
		if len(prof.Rulesets) != 3 {
			t.Fatalf("expected 3 rulesets, got %d", len(prof.Rulesets))
		}
		if prof.Rulesets[0].Format != "clash-domain" || prof.Rulesets[0].Mode != "provider" {
			t.Errorf("unexpected provider ruleset: %+v", prof.Rulesets[0])
		}
		if !prof.Rulesets[1].NoResolve || prof.Rulesets[1].Source != "GEOIP,CN" {
			t.Errorf("unexpected inline ruleset: %+v", prof.Rulesets[1])
		}
	})

	t.Run("SingboxJSON", func(t *testing.T) {
		raw := []byte(`{
  "outbounds": [
    {"type": "selector", "tag": "Proxy", "outbounds": ["Auto", "direct"]},
    {"type": "urltest", "tag": "Auto", "outbounds": ["hk-1"], "interval": "5m", "tolerance": 50}
  ],
  "route": {
    "rule_set": [
      {"tag": "geosite-cn", "type": "remote", "format": "binary", "url": "https://example.com/cn.srs"}
    ],
    "rules": [
      {"rule_set": ["geosite-cn"], "outbound": "direct"},
      {"ip_cidr": ["10.0.0.0/8"], "outbound": "direct"}
    ]
  }
}`)
		prof, err := Load(raw, "sb-test")
		if err != nil {
			t.Fatalf("Load singbox json failed: %v", err)
		}
		if len(prof.Groups) != 2 || prof.Groups[1].Interval != 300 {
			t.Fatalf("unexpected groups: %+v", prof.Groups)
		}
		if len(prof.Rulesets) != 2 {
			t.Fatalf("expected 2 rulesets, got %d", len(prof.Rulesets))
		}
	})

	t.Run("SurgeConf", func(t *testing.T) {
		raw := []byte(`
[Proxy Group]
Proxy = select, Auto, DIRECT
Auto = url-test, policy-regex-filter=HK, url=http://www.gstatic.com/generate_204, interval=300, tolerance=50

[Rule]
RULE-SET,https://example.com/lan.list,DIRECT,no-resolve
FINAL,Proxy
`)
		prof, err := Load(raw, "surge-test")
		if err != nil {
			t.Fatalf("Load surge conf failed: %v", err)
		}
		if len(prof.Groups) != 2 || prof.Groups[1].Filter != "HK" {
			t.Fatalf("unexpected groups: %+v", prof.Groups)
		}
		if len(prof.Rulesets) != 2 || prof.Rulesets[0].Format != "surge" || !prof.Rulesets[0].NoResolve {
			t.Fatalf("unexpected rulesets: %+v", prof.Rulesets)
		}
	})
}
