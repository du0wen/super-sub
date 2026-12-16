package clash

import (
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
)

type clashConfig struct {
	Proxies []map[string]any `yaml:"proxies"`
}

// Parse parses Clash / Mihomo YAML proxies list into []model.Proxy.
func Parse(raw []byte) ([]model.Proxy, bool, error) {
	var cfg clashConfig
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, false, nil
	}
	if len(cfg.Proxies) == 0 {
		return nil, false, nil
	}

	out := make([]model.Proxy, 0, len(cfg.Proxies))
	for _, item := range cfg.Proxies {
		p, err := parseItem(item)
		if err != nil {
			continue
		}
		out = append(out, p)
	}
	return out, true, nil
}

func parseItem(m map[string]any) (model.Proxy, error) {
	rawType := strings.ToLower(getString(m, "type"))
	server := getString(m, "server")
	port := getInt(m, "port")
	name := getString(m, "name")
	if rawType == "" || server == "" || port <= 0 {
		return model.Proxy{}, fmt.Errorf("missing required clash proxy fields")
	}
	if name == "" {
		name = fmt.Sprintf("%s:%d", server, port)
	}

	p := model.Proxy{
		Name:            name,
		Server:          server,
		Port:            port,
		Password:        getString(m, "password"),
		Username:        getString(m, "username"),
		UUID:            getString(m, "uuid"),
		Cipher:          getString(m, "cipher"),
		UnderlyingProxy: getString(m, "dialer-proxy"),
	}

	if v, ok := getBoolPtr(m, "udp"); ok {
		p.UDP = model.FromBool(v)
	}
	if v, ok := getBoolPtr(m, "tfo"); ok {
		p.TFO = model.FromBool(v)
	}

	switch rawType {
	case "ss":
		p.Type = model.TypeSS
		if plugin := getString(m, "plugin"); plugin != "" {
			p.SS = &model.SSOptions{
				Plugin:     plugin,
				PluginOpts: getMap(m, "plugin-opts"),
			}
		}
	case "ssr":
		p.Type = model.TypeSSR
		p.SSR = &model.SSROptions{
			Protocol:      getString(m, "protocol"),
			ProtocolParam: getString(m, "protocol-param"),
			Obfs:          getString(m, "obfs"),
			ObfsParam:     getString(m, "obfs-param"),
		}
	case "vmess":
		p.Type = model.TypeVMess
		aid := getInt(m, "alterId")
		p.VMess = &model.VMessOptions{
			AlterID: aid,
			AEAD:    aid == 0,
			Packet:  getString(m, "packet-encoding"),
		}
		parseClashTLSAndTransport(&p, m, false)
	case "vless":
		p.Type = model.TypeVLESS
		p.VLESS = &model.VLESSOptions{
			Flow:           getString(m, "flow"),
			PacketEncoding: getString(m, "packet-encoding"),
		}
		parseClashTLSAndTransport(&p, m, false)
	case "trojan":
		p.Type = model.TypeTrojan
		parseClashTLSAndTransport(&p, m, true)
	case "hysteria2":
		p.Type = model.TypeHysteria2
		p.Hysteria2 = &model.Hysteria2Options{
			Obfs:         getString(m, "obfs"),
			ObfsPassword: getString(m, "obfs-password"),
			Ports:        getString(m, "ports"),
			Up:           getString(m, "up"),
			Down:         getString(m, "down"),
			HopInterval:  getInt(m, "hop-interval"),
		}
		parseClashTLSAndTransport(&p, m, true)
	case "tuic":
		p.Type = model.TypeTUIC
		p.TUIC = &model.TUICOptions{
			CongestionController: getString(m, "congestion-controller"),
			UDPRelayMode:         getString(m, "udp-relay-mode"),
			DisableSNI:           getBool(m, "disable-sni"),
			ReduceRTT:            getBool(m, "reduce-rtt"),
			HeartbeatInterval:    getInt(m, "heartbeat-interval"),
		}
		parseClashTLSAndTransport(&p, m, true)
	case "wireguard":
		p.Type = model.TypeWireGuard
		var reserved []uint8
		if rawRes, ok := m["reserved"].([]any); ok {
			for _, v := range rawRes {
				if n, ok := toInt(v); ok && n >= 0 && n <= 255 {
					reserved = append(reserved, uint8(n))
				}
			}
		}
		p.WireGuard = &model.WireGuardOptions{
			PrivateKey:   getString(m, "private-key"),
			PublicKey:    getString(m, "public-key"),
			PreSharedKey: getString(m, "pre-shared-key"),
			IP:           getString(m, "ip"),
			IPv6:         getString(m, "ipv6"),
			Reserved:     reserved,
			MTU:          getInt(m, "mtu"),
			DNS:          getStringSlice(m, "dns"),
		}
	case "snell":
		p.Type = model.TypeSnell
		obfsOpts := getMap(m, "obfs-opts")
		p.Snell = &model.SnellOptions{
			Version:  getInt(m, "version"),
			PSK:      getString(m, "psk"),
			Obfs:     getString(obfsOpts, "mode"),
			ObfsHost: getString(obfsOpts, "host"),
		}
	case "anytls":
		p.Type = model.TypeAnyTLS
		p.AnyTLS = &model.AnyTLSOptions{
			IdleSessionCheckInterval: getInt(m, "idle-session-check-interval"),
			IdleSessionTimeout:       getInt(m, "idle-session-timeout"),
			MinIdleSession:           getInt(m, "min-idle-session"),
		}
		parseClashTLSAndTransport(&p, m, true)
	case "socks5":
		p.Type = model.TypeSOCKS5
		parseClashTLSAndTransport(&p, m, false)
	case "http":
		if getBool(m, "tls") {
			p.Type = model.TypeHTTPS
		} else {
			p.Type = model.TypeHTTP
		}
		parseClashTLSAndTransport(&p, m, false)
	default:
		return model.Proxy{}, fmt.Errorf("unsupported clash proxy type %q", rawType)
	}

	return p, nil
}

func parseClashTLSAndTransport(p *model.Proxy, m map[string]any, defaultTLS bool) {
	tlsEnabled := defaultTLS
	if v, ok := getBoolPtr(m, "tls"); ok {
		tlsEnabled = v
	}
	sni := getString(m, "sni")
	if sni == "" {
		sni = getString(m, "servername")
	}
	realityMap := getMap(m, "reality-opts")
	if len(realityMap) > 0 {
		tlsEnabled = true
	}

	if tlsEnabled || sni != "" || getString(m, "fingerprint") != "" || getString(m, "client-fingerprint") != "" {
		tlsCfg := &model.TLSConfig{
			Enabled:           true,
			SNI:               sni,
			ALPN:              getStringSlice(m, "alpn"),
			Fingerprint:       getString(m, "fingerprint"),
			ClientFingerprint: getString(m, "client-fingerprint"),
		}
		if scv, ok := getBoolPtr(m, "skip-cert-verify"); ok {
			tlsCfg.SkipCertVerify = model.FromBool(scv)
		}
		if len(realityMap) > 0 {
			tlsCfg.Reality = &model.RealityConfig{
				PublicKey: getString(realityMap, "public-key"),
				ShortID:   getString(realityMap, "short-id"),
			}
		}
		p.TLS = tlsCfg
	}

	netType := strings.ToLower(getString(m, "network"))
	if netType != "" && netType != "tcp" {
		tr := &model.TransportConfig{Type: netType}
		switch netType {
		case "ws":
			if opts := getMap(m, "ws-opts"); len(opts) > 0 {
				tr.Path = getString(opts, "path")
				headers := getStringMap(opts, "headers")
				if h, ok := headers["Host"]; ok {
					tr.Host = h
				}
				if len(headers) > 0 {
					tr.Headers = headers
				}
				tr.MaxEarlyData = getInt(opts, "max-early-data")
				tr.EarlyDataHeaderName = getString(opts, "early-data-header-name")
			}
		case "grpc":
			if opts := getMap(m, "grpc-opts"); len(opts) > 0 {
				tr.ServiceName = getString(opts, "grpc-service-name")
			}
		case "h2":
			if opts := getMap(m, "h2-opts"); len(opts) > 0 {
				tr.Path = getString(opts, "path")
				if hosts := getStringSlice(opts, "host"); len(hosts) > 0 {
					tr.Host = hosts[0]
				}
			}
		case "http":
			if opts := getMap(m, "http-opts"); len(opts) > 0 {
				if paths := getStringSlice(opts, "path"); len(paths) > 0 {
					tr.Path = paths[0]
				}
				tr.Mode = getString(opts, "method")
			}
		}
		p.Transport = tr
	}
}

func getString(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch s := v.(type) {
	case string:
		return s
	case int, int64, float64, bool:
		return fmt.Sprintf("%v", s)
	default:
		return ""
	}
}

func getInt(m map[string]any, key string) int {
	if m == nil {
		return 0
	}
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}
	n, _ := toInt(v)
	return n
}

func toInt(v any) (int, bool) {
	switch x := v.(type) {
	case int:
		return x, true
	case int64:
		return int(x), true
	case float64:
		return int(x), true
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(x))
		return n, err == nil
	default:
		return 0, false
	}
}

func getBool(m map[string]any, key string) bool {
	b, _ := getBoolPtr(m, key)
	return b
}

func getBoolPtr(m map[string]any, key string) (bool, bool) {
	if m == nil {
		return false, false
	}
	v, ok := m[key]
	if !ok || v == nil {
		return false, false
	}
	switch x := v.(type) {
	case bool:
		return x, true
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1", "yes":
			return true, true
		case "false", "0", "no":
			return false, true
		}
	}
	return false, false
}

func getMap(m map[string]any, key string) map[string]any {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	if res, ok := v.(map[string]any); ok {
		return res
	}
	return nil
}

func getStringMap(m map[string]any, key string) map[string]string {
	raw := getMap(m, key)
	if len(raw) == 0 {
		return nil
	}
	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			out[k] = s
		} else if v != nil {
			out[k] = fmt.Sprintf("%v", v)
		}
	}
	return out
}

func getStringSlice(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	v, ok := m[key]
	if !ok || v == nil {
		return nil
	}
	switch xs := v.(type) {
	case []string:
		return xs
	case []any:
		out := make([]string, 0, len(xs))
		for _, item := range xs {
			if item != nil {
				out = append(out, fmt.Sprintf("%v", item))
			}
		}
		return out
	case string:
		if xs != "" {
			return []string{xs}
		}
	}
	return nil
}

// Unused helper placeholder kept clean; avoid method on TransportConfig in clash package.
var _ = (*model.TransportConfig)(nil)
