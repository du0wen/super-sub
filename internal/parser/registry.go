package parser

import (
	"bytes"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/parser/clash"
	"super-sub/internal/parser/surge"
	"super-sub/internal/parser/uri"
)

// Parse auto-detects the subscription format (Clash YAML, Surge INI, Base64 URI list,
// or mixed line-based URIs/Surge lines) and returns normalized model.Proxy entries.
func Parse(raw []byte, source string) ([]model.Proxy, error) {
	// Strip UTF-8 BOM if present
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return nil, nil
	}

	// 1. Try Clash / Mihomo YAML
	if proxies, ok, err := clash.Parse([]byte(text)); ok && err == nil && len(proxies) > 0 {
		return tagSource(proxies, source), nil
	}

	// 2. Try Surge [Proxy] section
	if proxies, ok := surge.ParseSection(text); ok {
		return tagSource(proxies, source), nil
	}

	// 3. Try decoding whole-payload Base64 subscription
	if !strings.Contains(text, "://") && !strings.Contains(text, "\n") {
		if decoded, err := uri.DecodeBase64Flexible(text); err == nil {
			decStr := strings.TrimSpace(string(decoded))
			if strings.Contains(decStr, "://") {
				text = decStr
			}
		}
	}

	// 4. Line-by-line parsing (URI schemes + fallback single-line Surge)
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	out := make([]model.Proxy, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if p, ok, err := uri.ParseLine(line); ok {
			if err == nil {
				p.Source = source
				out = append(out, p)
			}
			continue
		}
		if p, ok, err := surge.ParseLine(line); ok && err == nil {
			p.Source = source
			out = append(out, p)
		}
	}
	return out, nil
}

func tagSource(proxies []model.Proxy, source string) []model.Proxy {
	if source == "" {
		return proxies
	}
	for i := range proxies {
		proxies[i].Source = source
	}
	return proxies
}
