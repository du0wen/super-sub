package model

import "strings"

// Profile represents a full routing profile IR (proxy groups, rulesets, base templates).
// This forms the foundation for Phase 2 rule and ACL4SSR support.
type Profile struct {
	Name          string            `yaml:"name" json:"name"`
	BaseTemplates map[string]string `yaml:"base_templates,omitempty" json:"base_templates,omitempty"`
	Groups        []ProxyGroup      `yaml:"groups,omitempty" json:"groups,omitempty"`
	Rulesets      []RulesetRef      `yaml:"rulesets,omitempty" json:"rulesets,omitempty"`
}

// ProxyGroup represents a policy group definition.
type ProxyGroup struct {
	Name      string   `yaml:"name" json:"name"`
	Type      string   `yaml:"type" json:"type"` // select, url-test, fallback, load-balance, relay
	Proxies   []string `yaml:"proxies,omitempty" json:"proxies,omitempty"`
	Filter    string   `yaml:"filter,omitempty" json:"filter,omitempty"`
	URL       string   `yaml:"url,omitempty" json:"url,omitempty"`
	Interval  int      `yaml:"interval,omitempty" json:"interval,omitempty"`
	Tolerance int      `yaml:"tolerance,omitempty" json:"tolerance,omitempty"`
}

// RulesetRef references a remote, inline, or saved ruleset bound to a policy group.
type RulesetRef struct {
	Group      string   `yaml:"group" json:"group"`
	Source     string   `yaml:"source,omitempty" json:"source,omitempty"`
	RulesetID  string   `yaml:"ruleset_id,omitempty" json:"ruleset_id,omitempty"`
	RulesetIDs []string `yaml:"ruleset_ids,omitempty" json:"ruleset_ids,omitempty"`
	Format     string   `yaml:"format,omitempty" json:"format,omitempty"` // surge, clash-domain, clash-ipcidr, clash-classic, quanx
	Mode       string   `yaml:"mode,omitempty" json:"mode,omitempty"`     // inline | provider
	NoResolve  bool     `yaml:"no_resolve,omitempty" json:"no_resolve,omitempty"`
	Interval   int      `yaml:"interval,omitempty" json:"interval,omitempty"`
	ExtraRules []string `yaml:"extra_rules,omitempty" json:"extra_rules,omitempty"`
}

// AllRulesetIDs returns deduplicated, non-empty saved ruleset IDs in order.
func (r RulesetRef) AllRulesetIDs() []string {
	var out []string
	seen := make(map[string]struct{})
	add := func(id string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	add(r.RulesetID)
	for _, id := range r.RulesetIDs {
		add(id)
	}
	return out
}
