package profile

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
)

// ParseClashYAML parses a Clash / Mihomo YAML configuration into a native Profile.
func ParseClashYAML(raw []byte, sourceName string) (model.Profile, error) {
	type clashGroup struct {
		Name      string   `yaml:"name"`
		Type      string   `yaml:"type"`
		Proxies   []string `yaml:"proxies"`
		Filter    string   `yaml:"filter"`
		URL       string   `yaml:"url"`
		Interval  int      `yaml:"interval"`
		Tolerance int      `yaml:"tolerance"`
	}
	type clashProvider struct {
		URL      string `yaml:"url"`
		Behavior string `yaml:"behavior"`
		Interval int    `yaml:"interval"`
	}
	var doc struct {
		ProxyGroups   []clashGroup             `yaml:"proxy-groups"`
		RuleProviders map[string]clashProvider `yaml:"rule-providers"`
		Rules         []string                 `yaml:"rules"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return model.Profile{}, fmt.Errorf("parse clash yaml: %w", err)
	}

	prof := model.Profile{Name: sourceName}
	for _, g := range doc.ProxyGroups {
		if strings.TrimSpace(g.Name) == "" {
			continue
		}
		gType := strings.TrimSpace(g.Type)
		if gType == "" {
			gType = "select"
		}
		prof.Groups = append(prof.Groups, model.ProxyGroup{
			Name:      g.Name,
			Type:      gType,
			Proxies:   g.Proxies,
			Filter:    g.Filter,
			URL:       g.URL,
			Interval:  g.Interval,
			Tolerance: g.Tolerance,
		})
	}

	for _, ruleLine := range doc.Rules {
		line := strings.TrimSpace(ruleLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ",")
		if len(parts) < 2 {
			continue
		}
		ruleType := strings.ToUpper(strings.TrimSpace(parts[0]))
		if ruleType == "RULE-SET" && len(parts) >= 3 {
			provName := strings.TrimSpace(parts[1])
			group := strings.TrimSpace(parts[2])
			noResolve := len(parts) >= 4 && strings.EqualFold(strings.TrimSpace(parts[3]), "no-resolve")
			prov, ok := doc.RuleProviders[provName]
			if ok && prov.URL != "" {
				prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
					Group:     group,
					Source:    prov.URL,
					Format:    clashBehaviorToFormat(prov.Behavior),
					Mode:      "provider",
					NoResolve: noResolve,
					Interval:  prov.Interval,
				})
			}
			continue
		}

		// Standard Clash rule: TYPE,VALUE,GROUP[,no-resolve] or MATCH,GROUP
		if ruleType == "MATCH" || ruleType == "FINAL" {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
				Group:  strings.TrimSpace(parts[1]),
				Source: "FINAL",
				Format: "inline",
				Mode:   "inline",
			})
			continue
		}
		if len(parts) >= 3 {
			noResolve := strings.EqualFold(strings.TrimSpace(parts[len(parts)-1]), "no-resolve")
			groupIdx := len(parts) - 1
			if noResolve {
				groupIdx = len(parts) - 2
			}
			if groupIdx >= 2 {
				group := strings.TrimSpace(parts[groupIdx])
				src := strings.Join(parts[:groupIdx], ",")
				prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
					Group:     group,
					Source:    src,
					Format:    "inline",
					Mode:      "inline",
					NoResolve: noResolve,
				})
			}
		}
	}

	if len(prof.Groups) == 0 && len(prof.Rulesets) == 0 {
		return model.Profile{}, fmt.Errorf("clash config %q has no proxy-groups or rules", sourceName)
	}
	return prof, nil
}

func clashBehaviorToFormat(behavior string) string {
	switch strings.ToLower(strings.TrimSpace(behavior)) {
	case "domain":
		return "clash-domain"
	case "ipcidr":
		return "clash-ipcidr"
	default:
		return "clash-classic"
	}
}

// ParseSingboxJSON parses a Sing-box JSON configuration into a native Profile.
func ParseSingboxJSON(raw []byte, sourceName string) (model.Profile, error) {
	var doc struct {
		Outbounds []struct {
			Tag       string   `json:"tag"`
			Type      string   `json:"type"`
			Outbounds []string `json:"outbounds"`
			URL       string   `json:"url"`
			Interval  string   `json:"interval"`
			Tolerance int      `json:"tolerance"`
		} `json:"outbounds"`
		Route struct {
			RuleSet []struct {
				Tag    string `json:"tag"`
				Type   string `json:"type"`
				Format string `json:"format"`
				URL    string `json:"url"`
			} `json:"rule_set"`
			Rules []struct {
				Outbound     string   `json:"outbound"`
				RuleSet      []string `json:"rule_set"`
				Domain       []string `json:"domain"`
				DomainSuffix []string `json:"domain_suffix"`
				IPCIDR       []string `json:"ip_cidr"`
				GeoIP        []string `json:"geoip"`
				Geosite      []string `json:"geosite"`
			} `json:"rules"`
		} `json:"route"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return model.Profile{}, fmt.Errorf("parse sing-box json: %w", err)
	}

	prof := model.Profile{Name: sourceName}
	for _, ob := range doc.Outbounds {
		if ob.Tag == "" {
			continue
		}
		var gType string
		switch strings.ToLower(ob.Type) {
		case "selector":
			gType = "select"
		case "urltest":
			gType = "url-test"
		default:
			continue
		}
		prof.Groups = append(prof.Groups, model.ProxyGroup{
			Name:      ob.Tag,
			Type:      gType,
			Proxies:   ob.Outbounds,
			URL:       ob.URL,
			Interval:  parseDurationSeconds(ob.Interval),
			Tolerance: ob.Tolerance,
		})
	}

	rsMap := make(map[string]struct{ url, format string })
	for _, rs := range doc.Route.RuleSet {
		if rs.Tag != "" && rs.URL != "" {
			fmtName := "clash-classic"
			if strings.EqualFold(rs.Format, "source") {
				fmtName = "surge"
			}
			rsMap[rs.Tag] = struct{ url, format string }{url: rs.URL, format: fmtName}
		}
	}

	for _, r := range doc.Route.Rules {
		if r.Outbound == "" {
			continue
		}
		for _, tag := range r.RuleSet {
			if ref, ok := rsMap[tag]; ok {
				prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
					Group:  r.Outbound,
					Source: ref.url,
					Format: ref.format,
					Mode:   "provider",
				})
			}
		}
		for _, d := range r.Domain {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{Group: r.Outbound, Source: "DOMAIN," + d, Format: "inline", Mode: "inline"})
		}
		for _, d := range r.DomainSuffix {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{Group: r.Outbound, Source: "DOMAIN-SUFFIX," + d, Format: "inline", Mode: "inline"})
		}
		for _, ip := range r.IPCIDR {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{Group: r.Outbound, Source: "IP-CIDR," + ip, Format: "inline", Mode: "inline"})
		}
		for _, g := range r.GeoIP {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{Group: r.Outbound, Source: "GEOIP," + strings.ToUpper(g), Format: "inline", Mode: "inline"})
		}
		for _, gs := range r.Geosite {
			prof.Rulesets = append(prof.Rulesets, model.RulesetRef{Group: r.Outbound, Source: "GEOSITE," + gs, Format: "inline", Mode: "inline"})
		}
	}

	if len(prof.Groups) == 0 && len(prof.Rulesets) == 0 {
		return model.Profile{}, fmt.Errorf("sing-box config %q has no selector/urltest outbounds or route rules", sourceName)
	}
	return prof, nil
}

func parseDurationSeconds(s string) int {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0
	}
	if strings.HasSuffix(s, "m") {
		if n, err := strconv.Atoi(strings.TrimSuffix(s, "m")); err == nil {
			return n * 60
		}
	}
	if strings.HasSuffix(s, "s") {
		if n, err := strconv.Atoi(strings.TrimSuffix(s, "s")); err == nil {
			return n
		}
	}
	if n, err := strconv.Atoi(s); err == nil {
		return n
	}
	return 0
}

// ParseSurgeConf parses a Surge .conf configuration ([Proxy Group] and [Rule]) into a native Profile.
func ParseSurgeConf(raw []byte, sourceName string) (model.Profile, error) {
	prof := model.Profile{Name: sourceName}
	var section string
	for _, rawLine := range strings.Split(string(raw), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			continue
		}

		switch section {
		case "proxy group":
			eq := strings.Index(line, "=")
			if eq <= 0 {
				continue
			}
			gName := strings.TrimSpace(line[:eq])
			parts := strings.Split(line[eq+1:], ",")
			if len(parts) == 0 {
				continue
			}
			gType := strings.TrimSpace(parts[0])
			pg := model.ProxyGroup{Name: gName, Type: gType}
			for _, p := range parts[1:] {
				p = strings.TrimSpace(p)
				if p == "" {
					continue
				}
				if kv := strings.SplitN(p, "=", 2); len(kv) == 2 {
					k := strings.ToLower(strings.TrimSpace(kv[0]))
					v := strings.TrimSpace(kv[1])
					switch k {
					case "url":
						pg.URL = v
					case "interval":
						pg.Interval, _ = strconv.Atoi(v)
					case "tolerance":
						pg.Tolerance, _ = strconv.Atoi(v)
					case "policy-regex-filter":
						pg.Filter = v
					}
				} else {
					pg.Proxies = append(pg.Proxies, p)
				}
			}
			prof.Groups = append(prof.Groups, pg)

		case "rule":
			parts := strings.Split(line, ",")
			if len(parts) < 2 {
				continue
			}
			rType := strings.ToUpper(strings.TrimSpace(parts[0]))
			if rType == "RULE-SET" && len(parts) >= 3 {
				src := strings.TrimSpace(parts[1])
				grp := strings.TrimSpace(parts[2])
				noResolve := len(parts) >= 4 && strings.EqualFold(strings.TrimSpace(parts[3]), "no-resolve")
				prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
					Group:     grp,
					Source:    src,
					Format:    "surge",
					Mode:      "inline",
					NoResolve: noResolve,
				})
				continue
			}
			if rType == "FINAL" {
				prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
					Group:  strings.TrimSpace(parts[1]),
					Source: "FINAL",
					Format: "inline",
					Mode:   "inline",
				})
				continue
			}
			if len(parts) >= 3 {
				noResolve := strings.EqualFold(strings.TrimSpace(parts[len(parts)-1]), "no-resolve")
				groupIdx := len(parts) - 1
				if noResolve {
					groupIdx = len(parts) - 2
				}
				if groupIdx >= 2 {
					prof.Rulesets = append(prof.Rulesets, model.RulesetRef{
						Group:     strings.TrimSpace(parts[groupIdx]),
						Source:    strings.Join(parts[:groupIdx], ","),
						Format:    "inline",
						Mode:      "inline",
						NoResolve: noResolve,
					})
				}
			}
		}
	}

	if len(prof.Groups) == 0 && len(prof.Rulesets) == 0 {
		return model.Profile{}, fmt.Errorf("surge config %q has no [Proxy Group] or [Rule] entries", sourceName)
	}
	return prof, nil
}
