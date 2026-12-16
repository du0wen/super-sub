package ruleset_test

import (
	"encoding/json"
	"strings"
	"testing"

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
