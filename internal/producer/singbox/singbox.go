package singbox

import (
	"encoding/json"
	"fmt"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
	"super-sub/internal/ruleset"
)

// Producer generates sing-box JSON configuration.
type Producer struct{}

func (Producer) Name() string        { return "singbox" }
func (Producer) ContentType() string { return "application/json; charset=utf-8" }

func (Producer) Supports(t model.ProxyType) bool {
	switch t {
	case model.TypeSS, model.TypeVMess, model.TypeVLESS, model.TypeTrojan,
		model.TypeHysteria2, model.TypeTUIC, model.TypeWireGuard,
		model.TypeAnyTLS, model.TypeSOCKS5, model.TypeHTTP, model.TypeHTTPS:
		return true
	default:
		return false
	}
}

func (p Producer) Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error) {
	outbounds := make([]map[string]any, 0, len(proxies)+4)
	tags := make([]string, 0, len(proxies))

	for _, proxy := range proxies {
		if !p.Supports(proxy.Type) {
			continue
		}
		ob, ok := convertOutbound(proxy)
		if !ok {
			continue
		}
		outbounds = append(outbounds, ob)
		tags = append(tags, proxy.Name)
	}

	if options.ListOnly {
		return json.MarshalIndent(map[string]any{
			"outbounds": outbounds,
		}, "", "  ")
	}

	allOutbounds := make([]map[string]any, 0, len(outbounds)+8)
	finalTag := "Proxy"
	var routeRules []map[string]any

	if options.Profile != nil && len(options.Profile.Groups) > 0 {
		finalTag = options.Profile.Groups[0].Name
		for _, g := range options.Profile.Groups {
			sbType := "selector"
			if g.Type == "url-test" || g.Type == "fallback" {
				sbType = "urltest"
			}
			mappedProxies := make([]string, 0, len(g.Proxies))
			for _, gp := range g.Proxies {
				switch strings.ToUpper(gp) {
				case "DIRECT":
					mappedProxies = append(mappedProxies, "direct")
				case "REJECT":
					mappedProxies = append(mappedProxies, "block")
				default:
					mappedProxies = append(mappedProxies, gp)
				}
			}
			ob := map[string]any{
				"type":      sbType,
				"tag":       g.Name,
				"outbounds": mappedProxies,
			}
			if sbType == "urltest" && g.URL != "" {
				ob["url"] = g.URL
			}
			allOutbounds = append(allOutbounds, ob)
		}
		routeRules = ruleset.FormatSingboxRules(options.Profile.Rules)
		for _, r := range options.Profile.Rules {
			if r.Type == "MATCH" && r.Policy != "" {
				finalTag = r.Policy
			}
		}
	} else {
		selector := map[string]any{
			"type":      "selector",
			"tag":       "Proxy",
			"outbounds": append(append([]string{"Auto"}, tags...), "direct"),
			"default":   "Auto",
		}
		auto := map[string]any{
			"type":      "urltest",
			"tag":       "Auto",
			"outbounds": tags,
			"url":       "https://www.gstatic.com/generate_204",
			"interval":  "5m",
		}
		allOutbounds = append(allOutbounds, selector, auto)
		routeRules = []map[string]any{
			{"ip_is_private": true, "outbound": "direct"},
		}
	}

	allOutbounds = append(allOutbounds, outbounds...)
	allOutbounds = append(allOutbounds,
		map[string]any{"type": "direct", "tag": "direct"},
		map[string]any{"type": "block", "tag": "block"},
	)

	doc := map[string]any{
		"log": map[string]any{
			"level": "info",
		},
		"inbounds": []map[string]any{
			{
				"type":        "mixed",
				"tag":         "mixed-in",
				"listen":      "127.0.0.1",
				"listen_port": 2080,
			},
		},
	}
	if options.Profile != nil && len(options.Profile.BaseTemplates) > 0 {
		tpl := strings.TrimSpace(options.Profile.BaseTemplates["singbox"])
		if tpl == "" {
			tpl = strings.TrimSpace(options.Profile.BaseTemplates["sing-box"])
		}
		if tpl != "" {
			var customDoc map[string]any
			if err := json.Unmarshal([]byte(tpl), &customDoc); err != nil {
				return nil, fmt.Errorf("parse singbox base template: %w", err)
			}
			if customDoc != nil {
				doc = customDoc
			}
		}
	}
	doc["outbounds"] = allOutbounds
	if routeMap, ok := doc["route"].(map[string]any); ok {
		routeMap["final"] = finalTag
		routeMap["rules"] = routeRules
	} else {
		doc["route"] = map[string]any{
			"final": finalTag,
			"rules": routeRules,
		}
	}
	return json.MarshalIndent(doc, "", "  ")
}

func convertOutbound(p model.Proxy) (map[string]any, bool) {
	ob := map[string]any{
		"tag":         p.Name,
		"server":      p.Server,
		"server_port": p.Port,
	}

	switch p.Type {
	case model.TypeSS:
		ob["type"] = "shadowsocks"
		ob["method"] = p.Cipher
		ob["password"] = p.Password
		if p.SS != nil && p.SS.Plugin != "" {
			ob["plugin"] = p.SS.Plugin
		}
	case model.TypeVMess:
		ob["type"] = "vmess"
		ob["uuid"] = p.UUID
		cipher := p.Cipher
		if cipher == "" {
			cipher = "auto"
		}
		ob["security"] = cipher
		if p.VMess != nil {
			ob["alter_id"] = p.VMess.AlterID
		}
		applySingboxTLS(ob, p)
		applySingboxTransport(ob, p)
	case model.TypeVLESS:
		ob["type"] = "vless"
		ob["uuid"] = p.UUID
		if p.VLESS != nil && p.VLESS.Flow != "" {
			ob["flow"] = p.VLESS.Flow
		}
		applySingboxTLS(ob, p)
		applySingboxTransport(ob, p)
	case model.TypeTrojan:
		ob["type"] = "trojan"
		ob["password"] = p.Password
		applySingboxTLS(ob, p)
		applySingboxTransport(ob, p)
	case model.TypeHysteria2:
		ob["type"] = "hysteria2"
		ob["password"] = p.Password
		if p.Hysteria2 != nil && p.Hysteria2.Obfs != "" {
			ob["obfs"] = map[string]any{
				"type":     p.Hysteria2.Obfs,
				"password": p.Hysteria2.ObfsPassword,
			}
		}
		applySingboxTLS(ob, p)
	case model.TypeTUIC:
		ob["type"] = "tuic"
		ob["uuid"] = p.UUID
		ob["password"] = p.Password
		if p.TUIC != nil {
			if p.TUIC.CongestionController != "" {
				ob["congestion_control"] = p.TUIC.CongestionController
			}
			if p.TUIC.UDPRelayMode != "" {
				ob["udp_relay_mode"] = p.TUIC.UDPRelayMode
			}
		}
		applySingboxTLS(ob, p)
	case model.TypeWireGuard:
		ob["type"] = "wireguard"
		if p.WireGuard != nil {
			ob["private_key"] = p.WireGuard.PrivateKey
			ob["peer_public_key"] = p.WireGuard.PublicKey
			if p.WireGuard.PreSharedKey != "" {
				ob["pre_shared_key"] = p.WireGuard.PreSharedKey
			}
			var addrs []string
			if p.WireGuard.IP != "" {
				addrs = append(addrs, p.WireGuard.IP+"/32")
			}
			if p.WireGuard.IPv6 != "" {
				addrs = append(addrs, p.WireGuard.IPv6+"/128")
			}
			if len(addrs) > 0 {
				ob["local_address"] = addrs
			}
			if len(p.WireGuard.Reserved) > 0 {
				ob["reserved"] = p.WireGuard.Reserved
			}
			if p.WireGuard.MTU > 0 {
				ob["mtu"] = p.WireGuard.MTU
			}
		}
	case model.TypeAnyTLS:
		ob["type"] = "anytls"
		ob["password"] = p.Password
		applySingboxTLS(ob, p)
	case model.TypeSOCKS5:
		ob["type"] = "socks"
		ob["version"] = "5"
		if p.Username != "" {
			ob["username"] = p.Username
		}
		if p.Password != "" {
			ob["password"] = p.Password
		}
	case model.TypeHTTP, model.TypeHTTPS:
		ob["type"] = "http"
		if p.Username != "" {
			ob["username"] = p.Username
		}
		if p.Password != "" {
			ob["password"] = p.Password
		}
		if p.Type == model.TypeHTTPS {
			applySingboxTLS(ob, p)
		}
	default:
		return nil, false
	}

	return ob, true
}

func applySingboxTLS(ob map[string]any, p model.Proxy) {
	if p.TLS == nil || !p.TLS.Enabled {
		return
	}
	tlsObj := map[string]any{
		"enabled": true,
	}
	if p.TLS.SNI != "" {
		tlsObj["server_name"] = p.TLS.SNI
	}
	if len(p.TLS.ALPN) > 0 {
		tlsObj["alpn"] = p.TLS.ALPN
	}
	if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil && *scv {
		tlsObj["insecure"] = true
	}
	if p.TLS.ClientFingerprint != "" {
		tlsObj["utls"] = map[string]any{
			"enabled":     true,
			"fingerprint": p.TLS.ClientFingerprint,
		}
	}
	if p.TLS.Reality != nil && p.TLS.Reality.PublicKey != "" {
		tlsObj["reality"] = map[string]any{
			"enabled":    true,
			"public_key": p.TLS.Reality.PublicKey,
			"short_id":   p.TLS.Reality.ShortID,
		}
	}
	ob["tls"] = tlsObj
}

func applySingboxTransport(ob map[string]any, p model.Proxy) {
	if p.Transport == nil || p.Transport.Type == "" || p.Transport.Type == "tcp" {
		return
	}
	tr := map[string]any{
		"type": strings.ToLower(p.Transport.Type),
	}
	switch tr["type"] {
	case "ws":
		if p.Transport.Path != "" {
			tr["path"] = p.Transport.Path
		}
		if p.Transport.Host != "" {
			tr["headers"] = map[string]string{"Host": p.Transport.Host}
		}
		if p.Transport.MaxEarlyData > 0 {
			tr["max_early_data"] = p.Transport.MaxEarlyData
			if p.Transport.EarlyDataHeaderName != "" {
				tr["early_data_header_name"] = p.Transport.EarlyDataHeaderName
			}
		}
	case "grpc":
		if p.Transport.ServiceName != "" {
			tr["service_name"] = p.Transport.ServiceName
		}
	case "http", "h2":
		tr["type"] = "http"
		if p.Transport.Path != "" {
			tr["path"] = p.Transport.Path
		}
		if p.Transport.Host != "" {
			tr["host"] = []string{p.Transport.Host}
		}
	}
	ob["transport"] = tr
}
