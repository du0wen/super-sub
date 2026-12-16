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
		if r.Type == "MATCH" {
			out = append(out, fmt.Sprintf("MATCH,%s", r.Policy))
			continue
		}
		if r.Type == "RULE-SET" {
			line := fmt.Sprintf("RULE-SET,%s,%s", r.Value, r.Policy)
			if r.NoResolve {
				line += ",no-resolve"
			}
			out = append(out, line)
			continue
		}
		line := fmt.Sprintf("%s,%s", r.Type, r.Value)
		if r.Policy != "" {
			line += "," + r.Policy
		}
		if r.NoResolve && supportsNoResolve(r.Type) {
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
		if r.Type == "MATCH" {
			out = append(out, fmt.Sprintf("FINAL,%s", r.Policy))
			continue
		}
		line := fmt.Sprintf("%s,%s", r.Type, r.Value)
		if r.Policy != "" {
			line += "," + r.Policy
		}
		if r.NoResolve && supportsNoResolve(r.Type) {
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
		rType := r.Type
		switch rType {
		case "DOMAIN":
			rType = "HOST"
		case "DOMAIN-SUFFIX":
			rType = "HOST-SUFFIX"
		case "DOMAIN-KEYWORD":
			rType = "HOST-KEYWORD"
		case "IP-CIDR6":
			rType = "IP6-CIDR"
		case "MATCH":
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
		if r.Type == "MATCH" || r.Type == "RULE-SET" {
			continue
		}
		items = append(items, fmt.Sprintf("%s,%s", r.Type, r.Value))
	}
	return yaml.Marshal(map[string]any{"payload": items})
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
	return strings.HasPrefix(rType, "IP-CIDR") || rType == "GEOIP" || rType == "RULE-SET"
}
