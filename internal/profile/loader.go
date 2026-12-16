package profile

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
	"super-sub/internal/profile/acl4ssr"
)

// Load parses a Profile from ACL4SSR .ini, Clash/Mihomo YAML, Sing-box JSON, Surge .conf, or native YAML/JSON.
func Load(raw []byte, sourceName string) (model.Profile, error) {
	return LoadWithFormat(raw, sourceName, "auto")
}

// LoadWithFormat parses a Profile using the specified format ("auto", "clash", "mihomo", "singbox", "surge", "acl4ssr", "ini", "native").
func LoadWithFormat(raw []byte, sourceName, format string) (model.Profile, error) {
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return model.Profile{}, fmt.Errorf("empty profile content")
	}

	switch strings.ToLower(strings.TrimSpace(format)) {
	case "acl4ssr", "ini":
		return acl4ssr.ParseINI(raw, sourceName)
	case "clash", "mihomo":
		return ParseClashYAML(raw, sourceName)
	case "singbox", "sing-box":
		return ParseSingboxJSON(raw, sourceName)
	case "surge":
		return ParseSurgeConf(raw, sourceName)
	case "native":
		return parseNativeProfile(raw, sourceName)
	case "", "auto":
		if looksLikeSingboxJSON(text) {
			return ParseSingboxJSON(raw, sourceName)
		}
		if looksLikeSurgeConf(text) {
			return ParseSurgeConf(raw, sourceName)
		}
		if looksLikeINI(text) {
			return acl4ssr.ParseINI(raw, sourceName)
		}
		if looksLikeClashYAML(text) {
			return ParseClashYAML(raw, sourceName)
		}
		return parseNativeProfile(raw, sourceName)
	default:
		return model.Profile{}, fmt.Errorf("unsupported profile format %q", format)
	}
}

func parseNativeProfile(raw []byte, sourceName string) (model.Profile, error) {
	var prof model.Profile
	if err := yaml.Unmarshal(raw, &prof); err != nil {
		return model.Profile{}, fmt.Errorf("parse profile yaml: %w", err)
	}
	if prof.Name == "" {
		prof.Name = sourceName
	}
	if len(prof.Groups) == 0 && len(prof.Rulesets) == 0 {
		return model.Profile{}, fmt.Errorf("profile %q has no groups or rulesets", prof.Name)
	}
	return prof, nil
}

func looksLikeINI(text string) bool {
	return strings.Contains(text, "custom_proxy_group=") ||
		strings.Contains(text, "ruleset=") ||
		strings.Contains(text, "surge_ruleset=") ||
		strings.Contains(text, "[custom]")
}

func looksLikeSingboxJSON(text string) bool {
	return strings.HasPrefix(text, "{") &&
		(strings.Contains(text, `"outbounds"`) || strings.Contains(text, `"route"`))
}

func looksLikeSurgeConf(text string) bool {
	lower := strings.ToLower(text)
	return strings.Contains(lower, "[proxy group]") || strings.Contains(lower, "[rule]")
}

func looksLikeClashYAML(text string) bool {
	return strings.Contains(text, "proxy-groups:") || strings.Contains(text, "rule-providers:")
}
