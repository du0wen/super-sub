package surge

import (
	"fmt"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

// ParseSection parses a full Surge INI config (extracting [Proxy]) into []model.Proxy.
func ParseSection(content string) ([]model.Proxy, bool) {
	lines := strings.Split(content, "\n")
	inProxy := false
	foundSection := false
	var proxies []model.Proxy

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			sec := strings.ToLower(strings.TrimSpace(line[1 : len(line)-1]))
			inProxy = sec == "proxy"
			if inProxy {
				foundSection = true
			}
			continue
		}
		if !inProxy {
			continue
		}
		if p, ok, err := ParseLine(line); ok && err == nil {
			proxies = append(proxies, p)
		}
	}
	return proxies, foundSection
}

// ParseLine parses a single Surge proxy line: `name = type, server, port, ...`.
func ParseLine(line string) (model.Proxy, bool, error) {
	line = strings.TrimSpace(line)
	eqIdx := strings.Index(line, "=")
	if eqIdx <= 0 {
		return model.Proxy{}, false, nil
	}
	name := strings.TrimSpace(line[:eqIdx])
	rest := strings.TrimSpace(line[eqIdx+1:])
	if rest == "" {
		return model.Proxy{}, false, nil
	}

	parts := splitSurgeArgs(rest)
	if len(parts) == 0 {
		return model.Proxy{}, false, nil
	}
	pType := strings.ToLower(strings.TrimSpace(parts[0]))
	if pType == "direct" || pType == "reject" || pType == "reject-tinygif" {
		return model.Proxy{}, false, nil
	}

	if len(parts) < 3 {
		return model.Proxy{}, true, fmt.Errorf("surge line %q: insufficient fields", name)
	}
	server := strings.TrimSpace(parts[1])
	port, err := strconv.Atoi(strings.TrimSpace(parts[2]))
	if err != nil || port <= 0 || port > 65535 {
		return model.Proxy{}, true, fmt.Errorf("surge line %q: invalid port %q", name, parts[2])
	}

	kv := make(map[string]string)
	for _, arg := range parts[3:] {
		if k, v, ok := strings.Cut(arg, "="); ok {
			kv[strings.ToLower(strings.TrimSpace(k))] = strings.TrimSpace(v)
		}
	}

	p := model.Proxy{
		Name:     name,
		Server:   server,
		Port:     port,
		Password: kv["password"],
		Username: kv["username"],
	}

	if u, ok := kv["udp-relay"]; ok {
		p.UDP = parseSurgeBool(u)
	}
	if t, ok := kv["tfo"]; ok {
		p.TFO = parseSurgeBool(t)
	}

	switch pType {
	case "ss", "custom":
		p.Type = model.TypeSS
		p.Cipher = kv["encrypt-method"]
		if obfs := kv["obfs"]; obfs != "" {
			p.SS = &model.SSOptions{
				Plugin: "obfs",
				PluginOpts: map[string]any{
					"mode": obfs,
					"host": kv["obfs-host"],
				},
			}
		}
	case "vmess":
		p.Type = model.TypeVMess
		p.UUID = kv["username"]
		p.Username = ""
		p.Cipher = kv["encrypt-method"]
		if p.Cipher == "" {
			p.Cipher = "auto"
		}
		p.VMess = &model.VMessOptions{
			AEAD: kv["vmess-aead"] == "true",
		}
		applySurgeTLS(&p, kv, false)
		applySurgeWS(&p, kv)
	case "trojan":
		p.Type = model.TypeTrojan
		applySurgeTLS(&p, kv, true)
		applySurgeWS(&p, kv)
	case "snell":
		p.Type = model.TypeSnell
		ver, _ := strconv.Atoi(kv["version"])
		p.Snell = &model.SnellOptions{
			Version:  ver,
			PSK:      kv["psk"],
			Obfs:     kv["obfs"],
			ObfsHost: kv["obfs-host"],
		}
	case "hysteria2":
		p.Type = model.TypeHysteria2
		p.Hysteria2 = &model.Hysteria2Options{
			Down: kv["download-bandwidth"],
		}
		applySurgeTLS(&p, kv, true)
	case "tuic":
		p.Type = model.TypeTUIC
		p.Password = kv["token"]
		p.TUIC = &model.TUICOptions{}
		applySurgeTLS(&p, kv, true)
	case "http":
		p.Type = model.TypeHTTP
	case "https":
		p.Type = model.TypeHTTPS
		applySurgeTLS(&p, kv, true)
	case "socks5":
		p.Type = model.TypeSOCKS5
	case "socks5-tls":
		p.Type = model.TypeSOCKS5
		applySurgeTLS(&p, kv, true)
	default:
		return model.Proxy{}, false, nil
	}

	return p, true, nil
}

func applySurgeTLS(p *model.Proxy, kv map[string]string, defaultTLS bool) {
	tlsEnabled := defaultTLS
	if v, ok := kv["tls"]; ok {
		tlsEnabled = v == "true"
	}
	if !tlsEnabled && kv["sni"] == "" {
		return
	}
	tlsCfg := &model.TLSConfig{
		Enabled: true,
		SNI:     kv["sni"],
	}
	if scv, ok := kv["skip-cert-verify"]; ok {
		tlsCfg.SkipCertVerify = parseSurgeBool(scv)
	}
	p.TLS = tlsCfg
}

func applySurgeWS(p *model.Proxy, kv map[string]string) {
	if kv["ws"] == "true" {
		tr := &model.TransportConfig{
			Type: "ws",
			Path: kv["ws-path"],
		}
		if hdr := kv["ws-headers"]; hdr != "" {
			if k, v, ok := strings.Cut(hdr, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Host") {
				tr.Host = strings.TrimSpace(v)
			}
		}
		p.Transport = tr
	}
}

func parseSurgeBool(v string) model.TriBool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1":
		return model.TriTrue
	case "false", "0":
		return model.TriFalse
	default:
		return model.TriUnset
	}
}

func splitSurgeArgs(s string) []string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			inQuote = !inQuote
			cur.WriteByte(c)
			continue
		}
		if c == ',' && !inQuote {
			parts = append(parts, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(c)
	}
	if cur.Len() > 0 {
		parts = append(parts, strings.TrimSpace(cur.String()))
	}
	return parts
}
