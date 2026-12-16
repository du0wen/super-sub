package ruleset

import (
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
)

// Format converts normalized rules into the target format:
// "clash" / "mihomo", "clash-payload", "surge", "quanx", "singbox".
func Format(rules []model.Rule, target string) ([]byte, error) {
	t := strings.ToLower(strings.TrimSpace(target))
	switch t {
	case "", "clash", "mihomo":
		return []byte(strings.Join(FormatClashLines(rules), "\n")), nil
	case "clash-payload":
		return formatClashPayload(rules)
	case "surge":
		return []byte(strings.Join(FormatSurgeLines(rules), "\n")), nil
	case "quanx":
		return []byte(strings.Join(FormatQuanXLines(rules), "\n")), nil
	case "singbox", "sing-box":
		return json.MarshalIndent(FormatSingboxRules(rules), "", "  ")
	default:
		return nil, fmt.Errorf("unsupported ruleset target %q", target)
	}
}

// FormatClashLines formats rules as Clash/Mihomo `rules:` string entries.
func FormatClashLines(rules []model.Rule) []string {
	out := make([]string, 0, len(rules))
	for _, r := range rules {
		rType, ok := normalizeClashRuleType(r.Type)
		if !ok {
			continue
		}
		if rType == "MATCH" {
			out = append(out, fmt.Sprintf("MATCH,%s", r.Policy))
			continue
		}
		if rType == "RULE-SET" {
			line := fmt.Sprintf("RULE-SET,%s,%s", r.Value, r.Policy)
			if r.NoResolve {
				line += ",no-resolve"
			}
			out = append(out, line)
			continue
		}
		line := fmt.Sprintf("%s,%s", rType, r.Value)
		if r.Policy != "" {
			line += "," + r.Policy
		}
		if r.NoResolve && supportsNoResolve(rType) {
			line += ",no-resolve"
		}
		out = append(out, line)
	}
	return out
}

// FormatSurgeLines formats rules as Surge [Rule] lines.
func FormatSurgeLines(rules []model.Rule) []string {
	out := make([]string, 0, len(rules))
	for _, r := range rules {
		rType, ok := normalizeSurgeRuleType(r.Type)
		if !ok {
			continue
		}
		if rType == "FINAL" {
			out = append(out, fmt.Sprintf("FINAL,%s", r.Policy))
			continue
		}
		line := fmt.Sprintf("%s,%s", rType, r.Value)
		if r.Policy != "" {
			line += "," + r.Policy
		}
		if r.NoResolve && supportsNoResolve(rType) {
			line += ",no-resolve"
		}
		out = append(out, line)
	}
	return out
}

// FormatQuanXLines formats rules as Quantumult X [filter_local] lines.
func FormatQuanXLines(rules []model.Rule) []string {
	out := make([]string, 0, len(rules))
	for _, r := range rules {
		rType, ok := normalizeQuanXRuleType(r.Type)
		if !ok {
			continue
		}
		if rType == "FINAL" {
			out = append(out, fmt.Sprintf("FINAL,%s", r.Policy))
			continue
		}
		line := fmt.Sprintf("%s,%s", rType, r.Value)
		if r.Policy != "" {
			line += "," + r.Policy
		}
		out = append(out, line)
	}
	return out
}

func formatClashPayload(rules []model.Rule) ([]byte, error) {
	items := make([]string, 0, len(rules))
	for _, r := range rules {
		rType, ok := normalizeClashRuleType(r.Type)
		if !ok || rType == "MATCH" || rType == "RULE-SET" {
			continue
		}
		items = append(items, fmt.Sprintf("%s,%s", rType, r.Value))
	}
	return yaml.Marshal(map[string]any{"payload": items})
}

func normalizeClashRuleType(rType string) (string, bool) {
	t := strings.ToUpper(strings.TrimSpace(rType))
	switch t {
	case "DEST-PORT":
		t = "DST-PORT"
	case "HOST":
		t = "DOMAIN"
	case "HOST-SUFFIX":
		t = "DOMAIN-SUFFIX"
	case "HOST-KEYWORD":
		t = "DOMAIN-KEYWORD"
	case "HOST-WILDCARD":
		t = "DOMAIN-WILDCARD"
	case "IP6-CIDR":
		t = "IP-CIDR6"
	case "SRC-IP":
		t = "SRC-IP-CIDR"
	case "FINAL":
		t = "MATCH"
	}
	switch t {
	case "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-REGEX", "DOMAIN-WILDCARD", "GEOSITE",
		"IP-CIDR", "IP-CIDR6", "IP-SUFFIX", "IP-ASN", "GEOIP",
		"SRC-GEOIP", "SRC-IP-ASN", "SRC-IP-CIDR", "SRC-IP-SUFFIX",
		"DST-PORT", "SRC-PORT", "IN-PORT", "IN-TYPE", "IN-USER", "IN-NAME",
		"PROCESS-PATH", "PROCESS-PATH-REGEX", "PROCESS-NAME", "PROCESS-NAME-REGEX",
		"UID", "NETWORK", "DSCP", "RULE-SET", "MATCH":
		return t, true
	default:
		return "", false
	}
}

func normalizeSurgeRuleType(rType string) (string, bool) {
	t := strings.ToUpper(strings.TrimSpace(rType))
	switch t {
	case "DST-PORT":
		t = "DEST-PORT"
	case "SRC-IP-CIDR":
		t = "SRC-IP"
	case "HOST":
		t = "DOMAIN"
	case "HOST-SUFFIX":
		t = "DOMAIN-SUFFIX"
	case "HOST-KEYWORD":
		t = "DOMAIN-KEYWORD"
	case "IP6-CIDR":
		t = "IP-CIDR6"
	case "MATCH":
		t = "FINAL"
	}
	switch t {
	case "DOMAIN", "DOMAIN-SUFFIX", "DOMAIN-KEYWORD", "DOMAIN-SET",
		"IP-CIDR", "IP-CIDR6", "IP-ASN", "GEOIP",
		"USER-AGENT", "URL-REGEX", "PROCESS-NAME",
		"DEST-PORT", "SRC-IP", "IN-PORT", "PROTOCOL", "SUBNET",
		"RULE-SET", "FINAL":
		return t, true
	default:
		return "", false
	}
}

func normalizeQuanXRuleType(rType string) (string, bool) {
	t := strings.ToUpper(strings.TrimSpace(rType))
	switch t {
	case "DOMAIN":
		t = "HOST"
	case "DOMAIN-SUFFIX":
		t = "HOST-SUFFIX"
	case "DOMAIN-KEYWORD":
		t = "HOST-KEYWORD"
	case "DOMAIN-WILDCARD":
		t = "HOST-WILDCARD"
	case "IP-CIDR6":
		t = "IP6-CIDR"
	case "MATCH":
		t = "FINAL"
	}
	switch t {
	case "HOST", "HOST-SUFFIX", "HOST-KEYWORD", "HOST-WILDCARD",
		"IP-CIDR", "IP6-CIDR", "IP-ASN", "GEOIP",
		"USER-AGENT", "FINAL":
		return t, true
	default:
		return "", false
	}
}

// FormatSingboxRules converts normalized rules into grouped sing-box route.rules objects.
func FormatSingboxRules(rules []model.Rule) []map[string]any {
	type bucket struct {
		policy        string
		domain        []string
		domainSuffix  []string
		domainKeyword []string
		ipCIDR        []string
		geoip         []string
		ruleSet       []string
	}

	var order []string
	buckets := make(map[string]*bucket)
	getBucket := func(policy string) *bucket {
		if b, ok := buckets[policy]; ok {
			return b
		}
		b := &bucket{policy: policy}
		buckets[policy] = b
		order = append(order, policy)
		return b
	}

	for _, r := range rules {
		if r.Type == "MATCH" {
			continue
		}
		b := getBucket(mapSingboxPolicy(r.Policy))
		switch r.Type {
		case "DOMAIN":
			b.domain = append(b.domain, r.Value)
		case "DOMAIN-SUFFIX":
			b.domainSuffix = append(b.domainSuffix, r.Value)
		case "DOMAIN-KEYWORD":
			b.domainKeyword = append(b.domainKeyword, r.Value)
		case "IP-CIDR", "IP-CIDR6":
			b.ipCIDR = append(b.ipCIDR, r.Value)
		case "GEOIP":
			b.geoip = append(b.geoip, strings.ToLower(r.Value))
		case "RULE-SET":
			b.ruleSet = append(b.ruleSet, r.Value)
		}
	}

	var out []map[string]any
	for _, pol := range order {
		b := buckets[pol]
		if len(b.domain) > 0 || len(b.domainSuffix) > 0 || len(b.domainKeyword) > 0 {
			m := map[string]any{"outbound": b.policy}
			if len(b.domain) > 0 {
				m["domain"] = b.domain
			}
			if len(b.domainSuffix) > 0 {
				m["domain_suffix"] = b.domainSuffix
			}
			if len(b.domainKeyword) > 0 {
				m["domain_keyword"] = b.domainKeyword
			}
			out = append(out, m)
		}
		if len(b.ipCIDR) > 0 {
			out = append(out, map[string]any{
				"ip_cidr":  b.ipCIDR,
				"outbound": b.policy,
			})
		}
		if len(b.geoip) > 0 {
			out = append(out, map[string]any{
				"geoip":    b.geoip,
				"outbound": b.policy,
			})
		}
		if len(b.ruleSet) > 0 {
			out = append(out, map[string]any{
				"rule_set": b.ruleSet,
				"outbound": b.policy,
			})
		}
	}
	return out
}

func mapSingboxPolicy(p string) string {
	switch strings.ToUpper(strings.TrimSpace(p)) {
	case "DIRECT":
		return "direct"
	case "REJECT", "REJECT-TINYGIF":
		return "block"
	default:
		return p
	}
}

func supportsNoResolve(rType string) bool {
	return strings.HasPrefix(rType, "IP-CIDR") || rType == "IP-ASN" || rType == "GEOIP" || rType == "RULE-SET"
}
