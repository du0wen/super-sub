package uri

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

func parseVLESS(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("vless parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("vless %w", err)
	}
	q := u.Query()
	proxy := model.Proxy{
		Name:   defaultName(u.Fragment, u.Hostname(), port),
		Type:   model.TypeVLESS,
		Server: u.Hostname(),
		Port:   port,
		UUID:   u.User.Username(),
		VLESS: &model.VLESSOptions{
			Flow:           q.Get("flow"),
			Encryption:     q.Get("encryption"),
			PacketEncoding: q.Get("packetEncoding"),
		},
	}
	applyCommonQueryTLSAndTransport(&proxy, q)
	return proxy, nil
}

func parseTrojan(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("trojan parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("trojan %w", err)
	}
	q := u.Query()
	// Trojan uses TLS by default unless security=none
	if !q.Has("security") {
		q.Set("security", "tls")
	}
	proxy := model.Proxy{
		Name:     defaultName(u.Fragment, u.Hostname(), port),
		Type:     model.TypeTrojan,
		Server:   u.Hostname(),
		Port:     port,
		Password: u.User.Username(),
	}
	applyCommonQueryTLSAndTransport(&proxy, q)
	return proxy, nil
}

// applyCommonQueryTLSAndTransport populates TLS and Transport fields from standard Xray/V2Ray share URI params.
func applyCommonQueryTLSAndTransport(proxy *model.Proxy, q url.Values) {
	if udp := parseBoolParam(q.Get("udp")); udp != model.TriUnset {
		proxy.UDP = udp
	}
	if tfo := parseBoolParam(q.Get("tfo")); tfo != model.TriUnset {
		proxy.TFO = tfo
	}

	sec := strings.ToLower(q.Get("security"))
	if sec == "tls" || sec == "reality" || q.Get("sni") != "" || q.Get("pbk") != "" {
		tlsCfg := &model.TLSConfig{
			Enabled:           true,
			SNI:               q.Get("sni"),
			ALPN:              splitCSV(q.Get("alpn")),
			ClientFingerprint: q.Get("fp"),
		}
		if tlsCfg.SNI == "" {
			tlsCfg.SNI = q.Get("peer")
		}
		if scv := parseBoolParam(q.Get("allowInsecure")); scv != model.TriUnset {
			tlsCfg.SkipCertVerify = scv
		} else if scv := parseBoolParam(q.Get("insecure")); scv != model.TriUnset {
			tlsCfg.SkipCertVerify = scv
		}
		if sec == "reality" || q.Get("pbk") != "" {
			tlsCfg.Reality = &model.RealityConfig{
				PublicKey: q.Get("pbk"),
				ShortID:   q.Get("sid"),
			}
		}
		proxy.TLS = tlsCfg
	}

	netType := strings.ToLower(q.Get("type"))
	if netType != "" && netType != "tcp" {
		tr := &model.TransportConfig{
			Type:        netType,
			Path:        q.Get("path"),
			Host:        q.Get("host"),
			ServiceName: q.Get("serviceName"),
			Mode:        q.Get("mode"),
		}
		if ed := q.Get("ed"); ed != "" {
			if n, err := strconv.Atoi(ed); err == nil && n > 0 {
				tr.MaxEarlyData = n
				tr.EarlyDataHeaderName = "Sec-WebSocket-Protocol"
			}
		}
		proxy.Transport = tr
	}
}
