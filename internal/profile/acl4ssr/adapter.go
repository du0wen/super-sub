package acl4ssr

import (
	"fmt"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

// ParseINI compiles an ACL4SSR-style .ini external config into a canonical model.Profile IR.
func ParseINI(content []byte, name string) (model.Profile, error) {
	prof := model.Profile{
		Name: name,
	}
	if prof.Name == "" {
		prof.Name = "ACL4SSR"
	}

	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	lines := strings.Split(text, "\n")

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			continue
		}

		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.ToLower(strings.TrimSpace(key))
		val = strings.TrimSpace(val)
		if val == "" || strings.HasPrefix(val, "!!import:") {
			continue
		}

		switch key {
		case "custom_proxy_group":
			if g, ok := parseProxyGroup(val); ok {
				prof.Groups = append(prof.Groups, g)
			}
		case "ruleset", "surge_ruleset":
			if rs, ok := parseRuleset(val); ok {
				prof.Rulesets = append(prof.Rulesets, rs)
			}
		}
	}

	if len(prof.Groups) == 0 && len(prof.Rulesets) == 0 {
		return model.Profile{}, fmt.Errorf("no proxy groups or rulesets found in ACL4SSR INI")
	}
	return prof, nil
}

// parseProxyGroup parses: Name`type`token1`token2...[`url`interval[,timeout][,tolerance]]
func parseProxyGroup(val string) (model.ProxyGroup, bool) {
	parts := strings.Split(val, "`")
	if len(parts) < 3 {
		return model.ProxyGroup{}, false
	}

	g := model.ProxyGroup{
		Name: strings.TrimSpace(parts[0]),
		Type: strings.ToLower(strings.TrimSpace(parts[1])),
	}
	if g.Name == "" || g.Type == "" {
		return model.ProxyGroup{}, false
	}

	tokens := parts[2:]
	// Scan for test URL (starts with http:// or https://) which marks trailing timing params
	urlIdx := -1
	for i, tok := range tokens {
		lt := strings.ToLower(strings.TrimSpace(tok))
		if strings.HasPrefix(lt, "http://") || strings.HasPrefix(lt, "https://") {
			urlIdx = i
			break
		}
	}

	endIdx := len(tokens)
	if urlIdx != -1 {
		g.URL = strings.TrimSpace(tokens[urlIdx])
		endIdx = urlIdx
		if urlIdx+1 < len(tokens) {
			timing := strings.Split(tokens[urlIdx+1], ",")
			if len(timing) >= 1 {
				if n, err := strconv.Atoi(strings.TrimSpace(timing[0])); err == nil {
					g.Interval = n
				}
			}
			if len(timing) >= 3 {
				if n, err := strconv.Atoi(strings.TrimSpace(timing[2])); err == nil {
					g.Tolerance = n
				}
			}
		}
	}

	var filters []string
	for _, tok := range tokens[:endIdx] {
		tok = strings.TrimSpace(tok)
		if tok == "" {
			continue
		}
		if strings.HasPrefix(tok, "[]") {
			g.Proxies = append(g.Proxies, strings.TrimPrefix(tok, "[]"))
		} else {
			filters = append(filters, tok)
		}
	}
	if len(filters) > 0 {
		g.Filter = strings.Join(filters, "|")
	}

	return g, true
}

// parseRuleset parses: Group,[format:]Source[,interval]
func parseRuleset(val string) (model.RulesetRef, bool) {
	group, rest, ok := strings.Cut(val, ",")
	if !ok {
		return model.RulesetRef{}, false
	}
	group = strings.TrimSpace(group)
	rest = strings.TrimSpace(rest)
	if group == "" || rest == "" {
		return model.RulesetRef{}, false
	}

	// Inline rule: e.g. `[]GEOIP,CN` or `[]FINAL`
	if strings.HasPrefix(rest, "[]") {
		return model.RulesetRef{
			Group:  group,
			Source: rest,
			Format: "inline",
			Mode:   "inline",
		}, true
	}

	// Strip optional trailing numeric interval `,86400`
	var interval int
	if lastComma := strings.LastIndex(rest, ","); lastComma != -1 {
		tail := strings.TrimSpace(rest[lastComma+1:])
		if n, err := strconv.Atoi(tail); err == nil && n > 0 {
			interval = n
			rest = strings.TrimSpace(rest[:lastComma])
		}
	}

	format := "surge"
	for _, prefix := range []string{"clash-domain:", "clash-ipcidr:", "clash-classic:", "quanx:", "surge:"} {
		if strings.HasPrefix(strings.ToLower(rest), prefix) {
			format = strings.TrimSuffix(prefix, ":")
			rest = strings.TrimSpace(rest[len(prefix):])
			break
		}
	}

	return model.RulesetRef{
		Group:    group,
		Source:   rest,
		Format:   format,
		Interval: interval,
	}, true
}
