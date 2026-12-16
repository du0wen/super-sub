package mihomo

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
	"super-sub/internal/ruleset"
)

// Producer generates Clash / Clash.Meta (Mihomo) YAML output.
type Producer struct{}

func (Producer) Name() string        { return "mihomo" }
func (Producer) ContentType() string { return "text/yaml; charset=utf-8" }

func (Producer) Supports(t model.ProxyType) bool {
	switch t {
	case model.TypeSS, model.TypeSSR, model.TypeVMess, model.TypeVLESS,
		model.TypeTrojan, model.TypeHysteria2, model.TypeTUIC,
		model.TypeWireGuard, model.TypeSnell, model.TypeAnyTLS,
		model.TypeSOCKS5, model.TypeHTTP, model.TypeHTTPS:
		return true
	default:
		return false
	}
}

func (p Producer) Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error) {
	items := make([]map[string]any, 0, len(proxies))
	names := make([]string, 0, len(proxies))
	for _, proxy := range proxies {
		if !p.Supports(proxy.Type) {
			continue
		}
		m, ok := convertProxy(proxy)
		if !ok {
			continue
		}
		items = append(items, m)
		names = append(names, proxy.Name)
	}

	if options.ListOnly {
		doc := map[string]any{
			"proxies": items,
		}
		return yaml.Marshal(doc)
	}

	var proxyGroups []map[string]any
	var rules []string
	var ruleProviders map[string]map[string]any

	if options.Profile != nil {
		for _, g := range options.Profile.Groups {
			gm := map[string]any{
				"name":    g.Name,
				"type":    g.Type,
				"proxies": g.Proxies,
			}
			if g.URL != "" {
				gm["url"] = g.URL
			}
			if g.Interval > 0 {
				gm["interval"] = g.Interval
			}
			if g.Tolerance > 0 {
				gm["tolerance"] = g.Tolerance
			}
			proxyGroups = append(proxyGroups, gm)
		}
		if len(options.Profile.RuleProviders) > 0 {
			ruleProviders = make(map[string]map[string]any, len(options.Profile.RuleProviders))
			for provName, ref := range options.Profile.RuleProviders {
				behavior := "classical"
				switch ref.Format {
				case "clash-domain":
					behavior = "domain"
				case "clash-ipcidr":
					behavior = "ipcidr"
				}
				interval := ref.Interval
				if interval <= 0 {
					interval = 86400
				}
				ruleProviders[provName] = map[string]any{
					"type":     "http",
					"behavior": behavior,
					"url":      ref.Source,
					"path":     "./ruleset/" + provName + ".yaml",
					"interval": interval,
				}
			}
		}
		rules = ruleset.FormatClashLines(options.Profile.Rules)
	} else {
		autoProxies := append([]string(nil), names...)
		selectProxies := append([]string{"Auto"}, names...)
		selectProxies = append(selectProxies, "DIRECT")
		proxyGroups = []map[string]any{
			{
				"name":    "Proxy",
				"type":    "select",
				"proxies": selectProxies,
			},
			{
				"name":     "Auto",
				"type":     "url-test",
				"proxies":  autoProxies,
				"url":      "https://www.gstatic.com/generate_204",
				"interval": 300,
			},
		}
		rules = []string{
			"GEOIP,CN,DIRECT",
			"MATCH,Proxy",
		}
	}

	doc := map[string]any{
		"mixed-port": 7890,
		"allow-lan":  true,
		"mode":       "rule",
		"log-level":  "info",
	}
	if options.Profile != nil && len(options.Profile.BaseTemplates) > 0 {
		tpl := strings.TrimSpace(options.Profile.BaseTemplates["mihomo"])
		if tpl == "" {
			tpl = strings.TrimSpace(options.Profile.BaseTemplates["clash"])
		}
		if tpl != "" {
			var customDoc map[string]any
			if err := yaml.Unmarshal([]byte(tpl), &customDoc); err != nil {
				return nil, fmt.Errorf("parse mihomo base template: %w", err)
			}
			if customDoc != nil {
				doc = customDoc
			}
		}
	}
	doc["proxies"] = items
	doc["proxy-groups"] = proxyGroups
	doc["rules"] = rules
	if len(ruleProviders) > 0 {
		if existing, ok := doc["rule-providers"].(map[string]any); ok {
			for k, v := range ruleProviders {
				existing[k] = v
			}
		} else {
			doc["rule-providers"] = ruleProviders
		}
	}

	return yaml.Marshal(doc)
}

func convertProxy(p model.Proxy) (map[string]any, bool) {
	m := map[string]any{
		"name":   p.Name,
		"server": p.Server,
		"port":   p.Port,
	}
	if u := p.UDP.Ptr(); u != nil {
		m["udp"] = *u
	}
	if t := p.TFO.Ptr(); t != nil {
		m["tfo"] = *t
	}
	if p.UnderlyingProxy != "" {
		m["dialer-proxy"] = p.UnderlyingProxy
	}

	switch p.Type {
	case model.TypeSS:
		m["type"] = "ss"
		m["cipher"] = p.Cipher
		m["password"] = p.Password
		if p.SS != nil && p.SS.Plugin != "" {
			m["plugin"] = p.SS.Plugin
			if len(p.SS.PluginOpts) > 0 {
				m["plugin-opts"] = p.SS.PluginOpts
			}
		}
	case model.TypeSSR:
		m["type"] = "ssr"
		m["cipher"] = p.Cipher
		m["password"] = p.Password
		if p.SSR != nil {
			m["protocol"] = p.SSR.Protocol
			if p.SSR.ProtocolParam != "" {
				m["protocol-param"] = p.SSR.ProtocolParam
			}
			m["obfs"] = p.SSR.Obfs
			if p.SSR.ObfsParam != "" {
				m["obfs-param"] = p.SSR.ObfsParam
			}
		}
	case model.TypeVMess:
		m["type"] = "vmess"
		m["uuid"] = p.UUID
		cipher := p.Cipher
		if cipher == "" {
			cipher = "auto"
		}
		m["cipher"] = cipher
		aid := 0
		if p.VMess != nil {
			aid = p.VMess.AlterID
		}
		m["alterId"] = aid
		applyTLSAndTransport(m, p, "servername")
	case model.TypeVLESS:
		m["type"] = "vless"
		m["uuid"] = p.UUID
		if p.VLESS != nil && p.VLESS.Flow != "" {
			m["flow"] = p.VLESS.Flow
		}
		applyTLSAndTransport(m, p, "servername")
	case model.TypeTrojan:
		m["type"] = "trojan"
		m["password"] = p.Password
		applyTLSAndTransport(m, p, "sni")
	case model.TypeHysteria2:
		m["type"] = "hysteria2"
		m["password"] = p.Password
		if p.Hysteria2 != nil {
			if p.Hysteria2.Obfs != "" {
				m["obfs"] = p.Hysteria2.Obfs
				m["obfs-password"] = p.Hysteria2.ObfsPassword
			}
			if p.Hysteria2.Ports != "" {
				m["ports"] = p.Hysteria2.Ports
			}
			if p.Hysteria2.Up != "" {
				m["up"] = p.Hysteria2.Up
			}
			if p.Hysteria2.Down != "" {
				m["down"] = p.Hysteria2.Down
			}
		}
		applyTLSAndTransport(m, p, "sni")
	case model.TypeTUIC:
		m["type"] = "tuic"
		m["uuid"] = p.UUID
		if p.Password != "" {
			m["password"] = p.Password
		}
		if p.TUIC != nil {
			if p.TUIC.CongestionController != "" {
				m["congestion-controller"] = p.TUIC.CongestionController
			}
			if p.TUIC.UDPRelayMode != "" {
				m["udp-relay-mode"] = p.TUIC.UDPRelayMode
			}
			if p.TUIC.DisableSNI {
				m["disable-sni"] = true
			}
			if p.TUIC.ReduceRTT {
				m["reduce-rtt"] = true
			}
		}
		applyTLSAndTransport(m, p, "sni")
	case model.TypeWireGuard:
		m["type"] = "wireguard"
		if p.WireGuard != nil {
			m["private-key"] = p.WireGuard.PrivateKey
			m["public-key"] = p.WireGuard.PublicKey
			if p.WireGuard.PreSharedKey != "" {
				m["pre-shared-key"] = p.WireGuard.PreSharedKey
			}
			if p.WireGuard.IP != "" {
				m["ip"] = p.WireGuard.IP
			}
			if p.WireGuard.IPv6 != "" {
				m["ipv6"] = p.WireGuard.IPv6
			}
			if len(p.WireGuard.Reserved) > 0 {
				m["reserved"] = p.WireGuard.Reserved
			}
			if p.WireGuard.MTU > 0 {
				m["mtu"] = p.WireGuard.MTU
			}
			if len(p.WireGuard.DNS) > 0 {
				m["dns"] = p.WireGuard.DNS
			}
		}
	case model.TypeSnell:
		m["type"] = "snell"
		if p.Snell != nil {
			if p.Snell.Version > 0 {
				m["version"] = p.Snell.Version
			}
			m["psk"] = p.Snell.PSK
			if p.Snell.Obfs != "" {
				m["obfs-opts"] = map[string]any{
					"mode": p.Snell.Obfs,
					"host": p.Snell.ObfsHost,
				}
			}
		}
	case model.TypeAnyTLS:
		m["type"] = "anytls"
		m["password"] = p.Password
		if p.AnyTLS != nil {
			if p.AnyTLS.IdleSessionCheckInterval > 0 {
				m["idle-session-check-interval"] = p.AnyTLS.IdleSessionCheckInterval
			}
			if p.AnyTLS.IdleSessionTimeout > 0 {
				m["idle-session-timeout"] = p.AnyTLS.IdleSessionTimeout
			}
			if p.AnyTLS.MinIdleSession > 0 {
				m["min-idle-session"] = p.AnyTLS.MinIdleSession
			}
		}
		applyTLSAndTransport(m, p, "sni")
	case model.TypeSOCKS5:
		m["type"] = "socks5"
		if p.Username != "" {
			m["username"] = p.Username
		}
		if p.Password != "" {
			m["password"] = p.Password
		}
	case model.TypeHTTP, model.TypeHTTPS:
		m["type"] = "http"
		if p.Username != "" {
			m["username"] = p.Username
		}
		if p.Password != "" {
			m["password"] = p.Password
		}
		if p.Type == model.TypeHTTPS {
			m["tls"] = true
		}
		applyTLSAndTransport(m, p, "sni")
	default:
		return nil, false
	}

	return m, true
}

func applyTLSAndTransport(m map[string]any, p model.Proxy, sniKey string) {
	if p.TLS != nil && p.TLS.Enabled {
		if p.Type == model.TypeVMess || p.Type == model.TypeVLESS {
			m["tls"] = true
		}
		if p.TLS.SNI != "" {
			m[sniKey] = p.TLS.SNI
		}
		if len(p.TLS.ALPN) > 0 {
			m["alpn"] = p.TLS.ALPN
		}
		if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil {
			m["skip-cert-verify"] = *scv
		}
		if p.TLS.Fingerprint != "" {
			m["fingerprint"] = p.TLS.Fingerprint
		}
		if p.TLS.ClientFingerprint != "" {
			m["client-fingerprint"] = p.TLS.ClientFingerprint
		}
		if p.TLS.Reality != nil && p.TLS.Reality.PublicKey != "" {
			m["reality-opts"] = map[string]any{
				"public-key": p.TLS.Reality.PublicKey,
				"short-id":   p.TLS.Reality.ShortID,
			}
		}
	}

	if p.Transport != nil && p.Transport.Type != "" && p.Transport.Type != "tcp" {
		m["network"] = p.Transport.Type
		switch p.Transport.Type {
		case "ws":
			wsOpts := map[string]any{}
			if p.Transport.Path != "" {
				wsOpts["path"] = p.Transport.Path
			}
			headers := map[string]string{}
			for k, v := range p.Transport.Headers {
				headers[k] = v
			}
			if p.Transport.Host != "" {
				headers["Host"] = p.Transport.Host
			}
			if len(headers) > 0 {
				wsOpts["headers"] = headers
			}
			if p.Transport.MaxEarlyData > 0 {
				wsOpts["max-early-data"] = p.Transport.MaxEarlyData
				if p.Transport.EarlyDataHeaderName != "" {
					wsOpts["early-data-header-name"] = p.Transport.EarlyDataHeaderName
				}
			}
			if len(wsOpts) > 0 {
				m["ws-opts"] = wsOpts
			}
		case "grpc":
			if p.Transport.ServiceName != "" {
				m["grpc-opts"] = map[string]any{
					"grpc-service-name": p.Transport.ServiceName,
				}
			}
		case "h2":
			h2Opts := map[string]any{}
			if p.Transport.Path != "" {
				h2Opts["path"] = p.Transport.Path
			}
			if p.Transport.Host != "" {
				h2Opts["host"] = []string{p.Transport.Host}
			}
			if len(h2Opts) > 0 {
				m["h2-opts"] = h2Opts
			}
		}
	}
}

var _ = fmt.Sprintf
