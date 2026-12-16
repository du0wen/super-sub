package uri

import (
	"encoding/base64"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

// ParseLine attempts to parse a single URI proxy line into a model.Proxy.
// Returns (proxy, true, nil) on success, (zero, false, nil) if the line is not a recognized URI scheme,
// or (zero, true, err) if the scheme matched but the payload was malformed.
func ParseLine(line string) (model.Proxy, bool, error) {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
		return model.Proxy{}, false, nil
	}

	idx := strings.Index(line, "://")
	if idx <= 0 {
		return model.Proxy{}, false, nil
	}
	scheme := strings.ToLower(line[:idx])

	switch scheme {
	case "ss":
		p, err := parseSS(line)
		return p, true, err
	case "ssr":
		p, err := parseSSR(line)
		return p, true, err
	case "vmess":
		p, err := parseVMess(line)
		return p, true, err
	case "vless":
		p, err := parseVLESS(line)
		return p, true, err
	case "trojan":
		p, err := parseTrojan(line)
		return p, true, err
	case "hysteria2", "hy2":
		p, err := parseHysteria2(line)
		return p, true, err
	case "tuic":
		p, err := parseTUIC(line)
		return p, true, err
	case "wireguard", "wg":
		p, err := parseWireGuard(line)
		return p, true, err
	case "anytls":
		p, err := parseAnyTLS(line)
		return p, true, err
	case "socks", "socks5", "http", "https", "tg":
		p, err := parseSocksHTTP(line)
		return p, true, err
	default:
		return model.Proxy{}, false, nil
	}
}

// IsProxyURI reports whether the string starts with a known proxy URI scheme.
func IsProxyURI(s string) bool {
	s = strings.TrimSpace(s)
	idx := strings.Index(s, "://")
	if idx <= 0 {
		return false
	}
	switch strings.ToLower(s[:idx]) {
	case "ss", "ssr", "vmess", "vless", "trojan", "hysteria2", "hy2", "tuic",
		"wireguard", "wg", "anytls", "socks", "socks5", "tg":
		return true
	default:
		return false
	}
}

// DecodeBase64Flexible decodes base64 strings regardless of padding or URL-safe alphabet.
func DecodeBase64Flexible(s string) ([]byte, error) {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.ReplaceAll(s, "\n", "")
	if s == "" {
		return nil, fmt.Errorf("empty base64 string")
	}

	// Normalize URL-safe chars and try RawStd / RawURL first after stripping '='.
	trimmed := strings.TrimRight(s, "=")
	if b, err := base64.RawStdEncoding.DecodeString(trimmed); err == nil {
		return b, nil
	}
	if b, err := base64.RawURLEncoding.DecodeString(trimmed); err == nil {
		return b, nil
	}
	if b, err := base64.StdEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	if b, err := base64.URLEncoding.DecodeString(s); err == nil {
		return b, nil
	}
	return nil, fmt.Errorf("invalid base64 payload")
}

// splitFragment separates a URI into (baseWithoutFragment, decodedFragment).
func splitFragment(raw string) (string, string) {
	if idx := strings.LastIndex(raw, "#"); idx != -1 {
		frag := raw[idx+1:]
		if decoded, err := url.PathUnescape(frag); err == nil {
			frag = decoded
		}
		return raw[:idx], strings.TrimSpace(frag)
	}
	return raw, ""
}

func parsePort(s string) (int, error) {
	p, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || p <= 0 || p > 65535 {
		return 0, fmt.Errorf("invalid port %q", s)
	}
	return p, nil
}

func parseBoolParam(v string) model.TriBool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return model.TriTrue
	case "0", "false", "no", "off":
		return model.TriFalse
	default:
		return model.TriUnset
	}
}

func splitCSV(v string) []string {
	if strings.TrimSpace(v) == "" {
		return nil
	}
	parts := strings.Split(v, ",")
	var out []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func defaultName(name, server string, port int) string {
	if strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	return fmt.Sprintf("%s:%d", server, port)
}
