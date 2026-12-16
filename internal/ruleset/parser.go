package ruleset

import (
	"fmt"
	"net/netip"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
)

// Parse parses a ruleset payload in the given format ("auto", "surge", "list",
// "clash-domain", "clash-ipcidr", "clash-classic", "quanx", "inline") into normalized rules.
func Parse(content []byte, format, defaultPolicy string, noResolve bool) ([]model.Rule, error) {
	text := strings.TrimSpace(string(content))
	if text == "" {
		return nil, nil
	}

	fmtNorm := strings.ToLower(strings.TrimSpace(format))
	if fmtNorm == "" || fmtNorm == "auto" {
		fmtNorm = detectFormat(text)
	}

	switch fmtNorm {
	case "inline":
		return parseInline(text, defaultPolicy, noResolve)
	case "clash-domain", "clash-ipcidr", "clash-classic":
		return parseClashPayload(content, fmtNorm, defaultPolicy, noResolve)
	case "quanx":
		return parseLineRules(text, defaultPolicy, noResolve, true)
	case "surge", "list", "clash":
		return parseLineRules(text, defaultPolicy, noResolve, false)
	default:
		return nil, fmt.Errorf("unsupported ruleset format %q", format)
	}
}

func detectFormat(text string) string {
	if strings.HasPrefix(text, "[]") {
		return "inline"
	}
	if strings.HasPrefix(text, "payload:") || strings.Contains(text, "\npayload:") {
		return "clash-classic"
	}
	return "surge"
}

func parseInline(text, defaultPolicy string, noResolve bool) ([]model.Rule, error) {
	line := strings.TrimPrefix(strings.TrimSpace(text), "[]")
	if line == "" {
		return nil, nil
	}
	r, ok := parseSingleRuleLine(line, defaultPolicy, noResolve, false)
	if !ok {
		return nil, nil
	}
	return []model.Rule{r}, nil
}

type clashPayloadDoc struct {
	Payload []string `yaml:"payload"`
}

func parseClashPayload(content []byte, fmtNorm, defaultPolicy string, noResolve bool) ([]model.Rule, error) {
	var doc clashPayloadDoc
	if err := yaml.Unmarshal(content, &doc); err != nil {
		return nil, fmt.Errorf("parse clash payload yaml: %w", err)
	}

	out := make([]model.Rule, 0, len(doc.Payload))
	for _, entry := range doc.Payload {
		entry = strings.TrimSpace(entry)
		if entry == "" || strings.HasPrefix(entry, "#") {
			continue
		}

		switch fmtNorm {
		case "clash-domain":
			r := parseClashDomainEntry(entry, defaultPolicy)
			out = append(out, r)
		case "clash-ipcidr":
			rType := "IP-CIDR"
			if strings.Contains(entry, ":") {
				rType = "IP-CIDR6"
			}
			out = append(out, model.Rule{
				Type:      rType,
				Value:     entry,
				Policy:    defaultPolicy,
				NoResolve: noResolve,
			})
		default: // clash-classic (may contain TYPE,VALUE or bare domain/cidr)
			if strings.Contains(entry, ",") {
				if r, ok := parseSingleRuleLine(entry, defaultPolicy, noResolve, false); ok {
					out = append(out, r)
				}
			} else if _, err := netip.ParsePrefix(entry); err == nil {
				rType := "IP-CIDR"
				if strings.Contains(entry, ":") {
					rType = "IP-CIDR6"
				}
				out = append(out, model.Rule{
					Type:      rType,
					Value:     entry,
					Policy:    defaultPolicy,
					NoResolve: noResolve,
				})
			} else {
				out = append(out, parseClashDomainEntry(entry, defaultPolicy))
			}
		}
	}
	return out, nil
}

func parseClashDomainEntry(entry, defaultPolicy string) model.Rule {
	if strings.HasPrefix(entry, "+.") {
		return model.Rule{
			Type:   "DOMAIN-SUFFIX",
			Value:  strings.TrimPrefix(entry, "+."),
			Policy: defaultPolicy,
		}
	}
	if strings.HasPrefix(entry, ".") {
		return model.Rule{
			Type:   "DOMAIN-SUFFIX",
			Value:  strings.TrimPrefix(entry, "."),
			Policy: defaultPolicy,
		}
	}
	return model.Rule{
		Type:   "DOMAIN",
		Value:  entry,
		Policy: defaultPolicy,
	}
}

func parseLineRules(text, defaultPolicy string, noResolve bool, isQuanX bool) ([]model.Rule, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	out := make([]model.Rule, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "//") {
			continue
		}
		if r, ok := parseSingleRuleLine(line, defaultPolicy, noResolve, isQuanX); ok {
			out = append(out, r)
		}
	}
	return out, nil
}

func parseSingleRuleLine(line, defaultPolicy string, defaultNoResolve, isQuanX bool) (model.Rule, bool) {
	// Strip inline comments
	if idx := strings.Index(line, "//"); idx != -1 {
		line = strings.TrimSpace(line[:idx])
	}
	if idx := strings.Index(line, "#"); idx != -1 {
		line = strings.TrimSpace(line[:idx])
	}
	if line == "" {
		return model.Rule{}, false
	}

	parts := strings.Split(line, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	rType := strings.ToUpper(parts[0])
	if isQuanX {
		switch rType {
		case "HOST":
			rType = "DOMAIN"
		case "HOST-SUFFIX":
			rType = "DOMAIN-SUFFIX"
		case "HOST-KEYWORD":
			rType = "DOMAIN-KEYWORD"
		case "IP6-CIDR":
			rType = "IP-CIDR6"
		case "FINAL":
			rType = "MATCH"
		}
	} else if rType == "FINAL" {
		rType = "MATCH"
	}

	if rType == "MATCH" {
		policy := defaultPolicy
		if len(parts) >= 2 && parts[1] != "" {
			policy = parts[1]
		}
		return model.Rule{Type: "MATCH", Policy: policy}, true
	}

	if len(parts) < 2 || parts[1] == "" {
		return model.Rule{}, false
	}

	r := model.Rule{
		Type:      rType,
		Value:     parts[1],
		Policy:    defaultPolicy,
		NoResolve: defaultNoResolve,
	}

	// Check remaining tokens: either `no-resolve` or an explicit policy
	for _, extra := range parts[2:] {
		if strings.EqualFold(extra, "no-resolve") {
			r.NoResolve = true
		} else if extra != "" && r.Policy == "" {
			r.Policy = extra
		}
	}
	return r, true
}
