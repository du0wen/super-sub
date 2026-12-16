package ruleset_test

import (
	"encoding/json"
	"strings"
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/ruleset"
)

func TestRulesetParseAndConvert(t *testing.T) {
	t.Run("clash-domain payload to surge and singbox", func(t *testing.T) {
		yml := `
payload:
  - '+.google.com'
  - 'example.org'
`
		rules, err := ruleset.Parse([]byte(yml), "clash-domain", "Proxy", false)
		if err != nil {
			t.Fatal(err)
		}
		if len(rules) != 2 || rules[0].Type != "DOMAIN-SUFFIX" || rules[1].Type != "DOMAIN" {
			t.Fatalf("unexpected rules: %+v", rules)
		}

		surgeOut, err := ruleset.Format(rules, "surge")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(surgeOut), "DOMAIN-SUFFIX,google.com,Proxy") {
			t.Fatalf("unexpected surge output:\n%s", string(surgeOut))
		}

		sbOut, err := ruleset.Format(rules, "singbox")
		if err != nil {
			t.Fatal(err)
		}
		var sbRules []map[string]any
		if err := json.Unmarshal(sbOut, &sbRules); err != nil {
			t.Fatalf("invalid singbox json: %v", err)
		}
		if len(sbRules) != 1 || sbRules[0]["outbound"] != "Proxy" {
			t.Fatalf("unexpected singbox rules: %+v", sbRules)
		}
	})

	t.Run("quanx to clash", func(t *testing.T) {
		qx := "HOST-SUFFIX,apple.com,DIRECT\nIP6-CIDR,2001:db8::/32,DIRECT\n"
		rules, err := ruleset.Parse([]byte(qx), "quanx", "DIRECT", false)
		if err != nil {
			t.Fatal(err)
		}
		out, err := ruleset.Format(rules, "clash")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "DOMAIN-SUFFIX,apple.com,DIRECT") || !strings.Contains(string(out), "IP-CIDR6,2001:db8::/32,DIRECT") {
			t.Fatalf("unexpected clash output:\n%s", string(out))
		}
	})
}

func TestFormatClashSkipsUnsupportedRuleTypes(t *testing.T) {
	rules := []model.Rule{
		{Type: "DOMAIN-SUFFIX", Value: "example.com", Policy: "DIRECT"},
		{Type: "DOMAIN-WILDCARD", Value: "*.dev", Policy: "Proxy"},
		{Type: "HOST-WILDCARD", Value: "*.internal", Policy: "DIRECT"},
		{Type: "URL-REGEX", Value: "(Subject|HELO|SMTP)", Policy: "DIRECT"},
		{Type: "USER-AGENT", Value: "MicroMessenger*", Policy: "DIRECT"},
		{Type: "PROCESS-NAME", Value: "curl", Policy: "DIRECT"},
		{Type: "DEST-PORT", Value: "443", Policy: "Proxy"},
		{Type: "SRC-IP", Value: "192.168.1.0/24", Policy: "DIRECT"},
		{Type: "GEOSITE", Value: "cn", Policy: "DIRECT"},
		{Type: "DOMAIN-REGEX", Value: "^ad\\.", Policy: "REJECT"},
		{Type: "IP-CIDR", Value: "10.0.0.0/8", Policy: "DIRECT", NoResolve: true},
		{Type: "MATCH", Policy: "Proxy"},
	}

	clashJoined := strings.Join(ruleset.FormatClashLines(rules), "\n")
	if strings.Contains(clashJoined, "URL-REGEX") || strings.Contains(clashJoined, "USER-AGENT") {
		t.Fatalf("expected unsupported Surge/QX rule types to be skipped in clash output:\n%s", clashJoined)
	}
	for _, want := range []string{
		"DOMAIN-WILDCARD,*.internal,DIRECT",
		"DST-PORT,443,Proxy",
		"SRC-IP-CIDR,192.168.1.0/24,DIRECT",
		"PROCESS-NAME,curl,DIRECT",
		"MATCH,Proxy",
	} {
		if !strings.Contains(clashJoined, want) {
			t.Fatalf("expected %q in clash output:\n%s", want, clashJoined)
		}
	}

	surgeJoined := strings.Join(ruleset.FormatSurgeLines(rules), "\n")
	if strings.Contains(surgeJoined, "GEOSITE") || strings.Contains(surgeJoined, "DOMAIN-REGEX") || strings.Contains(surgeJoined, "DOMAIN-WILDCARD") {
		t.Fatalf("expected unsupported rule types to be skipped in surge output:\n%s", surgeJoined)
	}
	for _, want := range []string{
		"URL-REGEX,(Subject|HELO|SMTP),DIRECT",
		"USER-AGENT,MicroMessenger*,DIRECT",
		"DEST-PORT,443,Proxy",
		"SRC-IP,192.168.1.0/24,DIRECT",
		"FINAL,Proxy",
	} {
		if !strings.Contains(surgeJoined, want) {
			t.Fatalf("expected %q in surge output:\n%s", want, surgeJoined)
		}
	}

	qxJoined := strings.Join(ruleset.FormatQuanXLines(rules), "\n")
	if strings.Contains(qxJoined, "PROCESS-NAME") || strings.Contains(qxJoined, "URL-REGEX") || strings.Contains(qxJoined, "GEOSITE") {
		t.Fatalf("expected unsupported rule types to be skipped in quanx output:\n%s", qxJoined)
	}
	for _, want := range []string{
		"HOST-SUFFIX,example.com,DIRECT",
		"HOST-WILDCARD,*.dev,Proxy",
		"USER-AGENT,MicroMessenger*,DIRECT",
		"FINAL,Proxy",
	} {
		if !strings.Contains(qxJoined, want) {
			t.Fatalf("expected %q in quanx output:\n%s", want, qxJoined)
		}
	}
}
