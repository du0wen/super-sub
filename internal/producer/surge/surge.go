package surge

import (
	"fmt"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
	"super-sub/internal/ruleset"
)

// Producer generates Surge INI configuration or proxy lines.
type Producer struct{}

func (Producer) Name() string        { return "surge" }
func (Producer) ContentType() string { return "text/plain; charset=utf-8" }

func (Producer) Supports(t model.ProxyType) bool {
	switch t {
	case model.TypeSS, model.TypeVMess, model.TypeTrojan, model.TypeSnell,
		model.TypeHysteria2, model.TypeTUIC, model.TypeHTTP, model.TypeHTTPS, model.TypeSOCKS5:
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
		if line, ok := formatSurgeLine(proxy); ok {
			proxyLines = append(proxyLines, line)
			names = append(names, proxy.Name)
		}
	}

	if options.ListOnly {
		return []byte(strings.Join(proxyLines, "\n")), nil
	}

	var sb strings.Builder
	if options.Profile != nil && strings.TrimSpace(options.Profile.BaseTemplates["surge"]) != "" {
		sb.WriteString(strings.TrimSpace(options.Profile.BaseTemplates["surge"]))
		sb.WriteString("\n\n")
	} else {
		sb.WriteString("[General]\n")
		sb.WriteString("loglevel = notify\n")
		sb.WriteString("skip-proxy = 127.0.0.1, 192.168.0.0/16, 10.0.0.0/8, 172.16.0.0/12, localhost, *.local\n\n")
	}
	sb.WriteString("[Proxy]\n")
	for _, l := range proxyLines {
		sb.WriteString(l)
		sb.WriteByte('\n')
	}
	sb.WriteString("\n[Proxy Group]\n")
	if options.Profile != nil && len(options.Profile.Groups) > 0 {
		for _, g := range options.Profile.Groups {
			line := fmt.Sprintf("%s = %s, %s", g.Name, g.Type, strings.Join(g.Proxies, ", "))
			if g.Type == "url-test" || g.Type == "fallback" || g.Type == "load-balance" {
				if g.URL != "" {
					line += ", url=" + g.URL
				}
				if g.Interval > 0 {
					line += fmt.Sprintf(", interval=%d", g.Interval)
				}
			}
			sb.WriteString(line)
			sb.WriteByte('\n')
		}
	} else if len(names) > 0 {
		sb.WriteString(fmt.Sprintf("Proxy = select, Auto, %s, DIRECT\n", strings.Join(names, ", ")))
		sb.WriteString(fmt.Sprintf("Auto = url-test, %s, url=http://www.gstatic.com/generate_204, interval=600\n", strings.Join(names, ", ")))
	} else {
		sb.WriteString("Proxy = select, DIRECT\n")
	}

	sb.WriteString("\n[Rule]\n")
	if options.Profile != nil && len(options.Profile.Rules) > 0 {
		for _, l := range ruleset.FormatSurgeLines(options.Profile.Rules) {
			sb.WriteString(l)
			sb.WriteByte('\n')
		}
	} else {
		sb.WriteString("GEOIP,CN,DIRECT\n")
		sb.WriteString("FINAL,Proxy\n")
	}
	return []byte(sb.String()), nil
}

func formatSurgeLine(p model.Proxy) (string, bool) {
	var args []string
	switch p.Type {
	case model.TypeSS:
		args = []string{"ss", p.Server, fmt.Sprint(p.Port), "encrypt-method=" + p.Cipher, "password=" + p.Password}
		if p.SS != nil && p.SS.Plugin == "obfs" && p.SS.PluginOpts != nil {
			if m, ok := p.SS.PluginOpts["mode"].(string); ok && m != "" {
				args = append(args, "obfs="+m)
			}
			if h, ok := p.SS.PluginOpts["host"].(string); ok && h != "" {
				args = append(args, "obfs-host="+h)
			}
		}
	case model.TypeVMess:
		args = []string{"vmess", p.Server, fmt.Sprint(p.Port), "username=" + p.UUID}
		if p.VMess != nil && p.VMess.AEAD {
			args = append(args, "vmess-aead=true")
		}
		args = appendSurgeTLSAndWS(args, p)
	case model.TypeTrojan:
		args = []string{"trojan", p.Server, fmt.Sprint(p.Port), "password=" + p.Password}
		args = appendSurgeTLSAndWS(args, p)
	case model.TypeSnell:
		args = []string{"snell", p.Server, fmt.Sprint(p.Port)}
		if p.Snell != nil {
			if p.Snell.PSK != "" {
				args = append(args, "psk="+p.Snell.PSK)
			}
			if p.Snell.Version > 0 {
				args = append(args, fmt.Sprintf("version=%d", p.Snell.Version))
			}
			if p.Snell.Obfs != "" {
				args = append(args, "obfs="+p.Snell.Obfs)
			}
		}
	case model.TypeHysteria2:
		args = []string{"hysteria2", p.Server, fmt.Sprint(p.Port), "password=" + p.Password}
		args = appendSurgeTLSAndWS(args, p)
	case model.TypeTUIC:
		args = []string{"tuic", p.Server, fmt.Sprint(p.Port), "token=" + p.Password}
		args = appendSurgeTLSAndWS(args, p)
	case model.TypeHTTP:
		args = []string{"http", p.Server, fmt.Sprint(p.Port), p.Username, p.Password}
	case model.TypeHTTPS:
		args = []string{"https", p.Server, fmt.Sprint(p.Port), p.Username, p.Password}
		args = appendSurgeTLSAndWS(args, p)
	case model.TypeSOCKS5:
		args = []string{"socks5", p.Server, fmt.Sprint(p.Port), p.Username, p.Password}
	default:
		return "", false
	}

	if u := p.UDP.Ptr(); u != nil {
		args = append(args, fmt.Sprintf("udp-relay=%v", *u))
	}
	if t := p.TFO.Ptr(); t != nil {
		args = append(args, fmt.Sprintf("tfo=%v", *t))
	}

	return fmt.Sprintf("%s = %s", p.Name, strings.Join(args, ", ")), true
}

func appendSurgeTLSAndWS(args []string, p model.Proxy) []string {
	if p.TLS != nil && p.TLS.Enabled {
		args = append(args, "tls=true")
		if p.TLS.SNI != "" {
			args = append(args, "sni="+p.TLS.SNI)
		}
		if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil {
			args = append(args, fmt.Sprintf("skip-cert-verify=%v", *scv))
		}
	}
	if p.Transport != nil && p.Transport.Type == "ws" {
		args = append(args, "ws=true")
		if p.Transport.Path != "" {
			args = append(args, "ws-path="+p.Transport.Path)
		}
		if p.Transport.Host != "" {
			args = append(args, "ws-headers=Host:"+p.Transport.Host)
		}
	}
	return args
}
