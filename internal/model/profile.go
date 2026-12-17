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

// DefaultBaseTemplates holds the default per-client configuration skeletons
// populated into a Profile when any client template is left empty.
var DefaultBaseTemplates = map[string]string{
	"mihomo": `mixed-port: 7890
allow-lan: true
mode: rule
log-level: info
ipv6: false
unified-delay: true
tcp-concurrent: true
dns:
  enable: true
  enhanced-mode: fake-ip
  fake-ip-range: 198.18.0.1/16
  nameserver:
    - https://dns.alidns.com/dns-query
    - https://doh.pub/dns-query
tun:
  enable: false
  stack: system
  auto-route: true`,
	"singbox": `{
  "log": {
    "level": "info",
    "timestamp": true
  },
  "dns": {
    "servers": [
      { "tag": "local", "address": "223.5.5.5", "detour": "direct" },
      { "tag": "remote", "address": "https://1.1.1.1/dns-query" }
    ]
  },
  "inbounds": [
    {
      "type": "mixed",
      "tag": "mixed-in",
      "listen": "127.0.0.1",
      "listen_port": 2080
    }
  ],
  "route": {
    "auto_detect_interface": true
  }
}`,
	"surge": `[General]
loglevel = notify
dns-server = system, 223.5.5.5, 119.29.29.29
skip-proxy = 127.0.0.1, 192.168.0.0/16, 10.0.0.0/8, 172.16.0.0/12, localhost, *.local
ipv6 = false`,
	"quanx": `[general]
server_check_url=http://www.gstatic.com/generate_204
geo_location_checker=http://ip-api.com/json/?lang=zh-CN
network_check_url=http://www.baidu.com/

[dns]
server=223.5.5.5
server=119.29.29.29
server=8.8.8.8
server=1.1.1.1`,
}

// EnsureDefaultBaseTemplates fills any missing or empty client base template
// entries with DefaultBaseTemplates so stored profiles remain self-contained.
func (p *Profile) EnsureDefaultBaseTemplates() {
	if p.BaseTemplates == nil {
		p.BaseTemplates = make(map[string]string, len(DefaultBaseTemplates))
	}
	for client, def := range DefaultBaseTemplates {
		if strings.TrimSpace(p.BaseTemplates[client]) == "" {
			p.BaseTemplates[client] = def
		}
	}
}
