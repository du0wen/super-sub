package quanx

import (
	"fmt"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
	"super-sub/internal/ruleset"
)

// Producer generates Quantumult X server lines or full .conf configuration.
type Producer struct{}

func (Producer) Name() string        { return "quanx" }
func (Producer) ContentType() string { return "text/plain; charset=utf-8" }

func (Producer) Supports(t model.ProxyType) bool {
	switch t {
	case model.TypeSS, model.TypeSSR, model.TypeVMess, model.TypeVLESS,
		model.TypeTrojan, model.TypeHTTP, model.TypeHTTPS, model.TypeSOCKS5:
		return true
	default:
		return false
	}
}

func (p Producer) Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error) {
	var proxyLines []string
	var names []string

	for _, proxy := range proxies {
		if !p.Supports(proxy.Type) {
			continue
		}
		if line, ok := formatQuanXLine(proxy); ok {
			proxyLines = append(proxyLines, line)
			names = append(names, proxy.Name)
		}
	}

	if options.ListOnly {
		return []byte(strings.Join(proxyLines, "\n")), nil
	}

	var sb strings.Builder
	if options.Profile != nil && strings.TrimSpace(options.Profile.BaseTemplates["quanx"]) != "" {
		sb.WriteString(strings.TrimSpace(options.Profile.BaseTemplates["quanx"]))
		sb.WriteString("\n\n")
	} else {
		sb.WriteString("[general]\n")
		sb.WriteString("server_check_url=http://www.gstatic.com/generate_204\n")
		sb.WriteString("geo_location_checker=http://ip-api.com/json/?lang=zh-CN\n\n")
	}

	sb.WriteString("[server_local]\n")
	for _, l := range proxyLines {
		sb.WriteString(l)
		sb.WriteByte('\n')
	}

	sb.WriteString("\n[policy]\n")
	if options.Profile != nil && len(options.Profile.Groups) > 0 {
		validProxies := make(map[string]struct{}, len(names))
		for _, n := range names {
			validProxies[n] = struct{}{}
		}
		validGroups := make(map[string]struct{}, len(options.Profile.Groups))
		for _, g := range options.Profile.Groups {
			validGroups[g.Name] = struct{}{}
		}

		for _, g := range options.Profile.Groups {
			qxType := mapPolicyType(g.Type)
			isAutoGroup := qxType == "url-latency-benchmark" || qxType == "available" || qxType == "round-robin"
			members := make([]string, 0, len(g.Proxies))
			for _, m := range g.Proxies {
				trimmed := strings.TrimSpace(m)
				switch strings.ToUpper(trimmed) {
				case "DIRECT":
					if !isAutoGroup {
						members = append(members, "direct")
					}
				case "REJECT":
					if !isAutoGroup {
						members = append(members, "reject")
					}
				default:
					if _, ok := validProxies[trimmed]; ok {
						members = append(members, trimmed)
					} else if _, ok := validGroups[trimmed]; ok {
						members = append(members, trimmed)
					}
				}
			}
			if len(members) == 0 {
				qxType = "static"
				members = []string{"direct"}
			}
			line := fmt.Sprintf("%s=%s, %s", qxType, g.Name, strings.Join(members, ", "))
			if (qxType == "url-latency-benchmark" || qxType == "available") && g.URL != "" {
				line += ", check-interval=" + fmt.Sprint(maxInt(g.Interval, 600))
			}
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	} else if len(names) > 0 {
		sb.WriteString(fmt.Sprintf("static=Proxy, Auto, %s, direct\n", strings.Join(names, ", ")))
		sb.WriteString(fmt.Sprintf("url-latency-benchmark=Auto, %s, check-interval=600\n", strings.Join(names, ", ")))
	} else {
		sb.WriteString("static=Proxy, direct\n")
	}

	sb.WriteString("\n[filter_local]\n")
	if options.Profile != nil && len(options.Profile.Rules) > 0 {
		for _, l := range ruleset.FormatQuanXLines(options.Profile.Rules) {
			sb.WriteString(l)
			sb.WriteByte('\n')
		}
	} else {
		sb.WriteString("GEOIP,CN,direct\n")
		sb.WriteString("FINAL,Proxy\n")
	}

	return []byte(sb.String()), nil
}

func mapPolicyType(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "url-test":
		return "url-latency-benchmark"
	case "fallback":
		return "available"
	case "load-balance":
		return "round-robin"
	default:
		return "static"
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatQuanXLine(p model.Proxy) (string, bool) {
	addr := fmt.Sprintf("%s:%d", p.Server, p.Port)
	var parts []string

	switch p.Type {
	case model.TypeSS:
		parts = []string{
			"shadowsocks=" + addr,
			"method=" + p.Cipher,
			"password=" + p.Password,
		}
		if p.SS != nil && p.SS.Plugin == "obfs" && p.SS.PluginOpts != nil {
			if m, ok := p.SS.PluginOpts["mode"].(string); ok && m != "" {
				parts = append(parts, "obfs="+m)
			}
			if h, ok := p.SS.PluginOpts["host"].(string); ok && h != "" {
				parts = append(parts, "obfs-host="+h)
			}
		} else if p.Transport != nil && p.Transport.Type == "ws" {
			if p.TLS != nil && p.TLS.Enabled {
				parts = append(parts, "obfs=wss")
			} else {
				parts = append(parts, "obfs=ws")
			}
			parts = appendTransportDetails(parts, p)
		}
	case model.TypeSSR:
		parts = []string{
			"shadowsocks=" + addr,
			"method=" + p.Cipher,
			"password=" + p.Password,
		}
		if p.SSR != nil {
			if p.SSR.Protocol != "" {
				parts = append(parts, "ssr-protocol="+p.SSR.Protocol)
			}
			if p.SSR.ProtocolParam != "" {
				parts = append(parts, "ssr-protocol-param="+p.SSR.ProtocolParam)
			}
			if p.SSR.Obfs != "" {
				parts = append(parts, "obfs="+p.SSR.Obfs)
			}
			if p.SSR.ObfsParam != "" {
				parts = append(parts, "obfs-host="+p.SSR.ObfsParam)
			}
		}
	case model.TypeVMess:
		cipher := p.Cipher
		if cipher == "" {
			cipher = "chacha20-ietf-poly1305"
		}
		parts = []string{
			"vmess=" + addr,
			"method=" + cipher,
			"password=" + p.UUID,
		}
		if p.Transport != nil && p.Transport.Type == "ws" {
			if p.TLS != nil && p.TLS.Enabled {
				parts = append(parts, "obfs=wss")
			} else {
				parts = append(parts, "obfs=ws")
			}
			parts = appendTransportDetails(parts, p)
		} else if p.TLS != nil && p.TLS.Enabled {
			parts = append(parts, "obfs=over-tls")
			parts = appendTLSDetails(parts, p)
		}
	case model.TypeVLESS:
		parts = []string{
			"vless=" + addr,
			"method=none",
			"password=" + p.UUID,
		}
		if p.Transport != nil && p.Transport.Type == "ws" {
			if p.TLS != nil && p.TLS.Enabled {
				parts = append(parts, "obfs=wss")
			} else {
				parts = append(parts, "obfs=ws")
			}
			parts = appendTransportDetails(parts, p)
		} else if p.TLS != nil && p.TLS.Enabled {
			parts = append(parts, "obfs=over-tls")
			parts = appendTLSDetails(parts, p)
		}
	case model.TypeTrojan:
		parts = []string{
			"trojan=" + addr,
			"password=" + p.Password,
		}
		if p.Transport != nil && p.Transport.Type == "ws" {
			parts = append(parts, "obfs=wss")
			parts = appendTransportDetails(parts, p)
		} else {
			parts = append(parts, "over-tls=true")
			parts = appendTLSDetails(parts, p)
		}
	case model.TypeHTTP, model.TypeHTTPS:
		parts = []string{"http=" + addr}
		if p.Username != "" {
			parts = append(parts, "username="+p.Username)
		}
		if p.Password != "" {
			parts = append(parts, "password="+p.Password)
		}
		if p.Type == model.TypeHTTPS || (p.TLS != nil && p.TLS.Enabled) {
			parts = append(parts, "over-tls=true")
			parts = appendTLSDetails(parts, p)
		}
	case model.TypeSOCKS5:
		parts = []string{"socks5=" + addr}
		if p.Username != "" {
			parts = append(parts, "username="+p.Username)
		}
		if p.Password != "" {
			parts = append(parts, "password="+p.Password)
		}
		if p.TLS != nil && p.TLS.Enabled {
			parts = append(parts, "over-tls=true")
			parts = appendTLSDetails(parts, p)
		}
	default:
		return "", false
	}

	if t := p.TFO.Ptr(); t != nil {
		parts = append(parts, fmt.Sprintf("fast-open=%v", *t))
	}
	if u := p.UDP.Ptr(); u != nil {
		parts = append(parts, fmt.Sprintf("udp-relay=%v", *u))
	}
	parts = append(parts, "tag="+p.Name)

	return strings.Join(parts, ", "), true
}

func appendTransportDetails(parts []string, p model.Proxy) []string {
	if p.Transport != nil {
		if p.Transport.Host != "" {
			parts = append(parts, "obfs-host="+p.Transport.Host)
		} else if p.TLS != nil && p.TLS.SNI != "" {
			parts = append(parts, "obfs-host="+p.TLS.SNI)
		}
		if p.Transport.Path != "" {
			parts = append(parts, "obfs-uri="+p.Transport.Path)
		}
	}
	if p.TLS != nil && p.TLS.Enabled {
		if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil {
			parts = append(parts, fmt.Sprintf("tls-verification=%v", !*scv))
		}
	}
	return parts
}

func appendTLSDetails(parts []string, p model.Proxy) []string {
	if p.TLS != nil {
		if p.TLS.SNI != "" {
			parts = append(parts, "tls-host="+p.TLS.SNI)
		}
		if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil {
			parts = append(parts, fmt.Sprintf("tls-verification=%v", !*scv))
		}
	}
	return parts
}
