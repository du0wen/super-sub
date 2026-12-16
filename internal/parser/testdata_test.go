package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"super-sub/internal/parser"
	"super-sub/internal/profile"
	"super-sub/internal/ruleset"
)

func TestTestdataFixtures(t *testing.T) {
	root := filepath.Join("..", "..", "testdata")

	t.Run("subs/mixed.txt", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "subs", "mixed.txt"))
		if err != nil {
			t.Fatal(err)
		}
		proxies, err := parser.Parse(raw, "mixed.txt")
		if err != nil {
			t.Fatal(err)
		}
		if len(proxies) != 6 {
			t.Fatalf("expected 6 proxies, got %d", len(proxies))
		}
	})

	t.Run("subs/clash.yaml", func(t *testing.T) {
		raw, err := os.ReadFile(filepath.Join(root, "subs", "clash.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		proxies, err := parser.Parse(raw, "clash.yaml")
		if err != nil {
			t.Fatal(err)
		}
		if len(proxies) != 2 {
			t.Fatalf("expected 2 proxies, got %d", len(proxies))
		}
	})

	t.Run("profiles/acl4ssr_mini.ini and native.yaml", func(t *testing.T) {
		for _, name := range []string{"acl4ssr_mini.ini", "native.yaml"} {
			raw, err := os.ReadFile(filepath.Join(root, "profiles", name))
			if err != nil {
				t.Fatal(err)
			}
			prof, err := profile.Load(raw, name)
			if err != nil {
				t.Fatalf("profile.Load(%s): %v", name, err)
			}
			if len(prof.Groups) != 3 || len(prof.Rulesets) != 2 {
				t.Fatalf("%s: unexpected groups=%d rulesets=%d", name, len(prof.Groups), len(prof.Rulesets))
			}
		}
	})

	t.Run("rulesets", func(t *testing.T) {
		rawList, err := os.ReadFile(filepath.Join(root, "rulesets", "sample.list"))
		if err != nil {
			t.Fatal(err)
		}
		rules, err := ruleset.Parse(rawList, "surge", "Proxy", false)
		if err != nil || len(rules) != 4 {
			t.Fatalf("sample.list parse failed: len=%d err=%v", len(rules), err)
		}

		rawClash, err := os.ReadFile(filepath.Join(root, "rulesets", "clash_domain.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		cRules, err := ruleset.Parse(rawClash, "clash-domain", "Proxy", false)
		if err != nil || len(cRules) != 3 {
			t.Fatalf("clash_domain.yaml parse failed: len=%d err=%v", len(cRules), err)
		}
	})
}
