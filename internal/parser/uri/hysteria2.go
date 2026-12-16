package uri

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

func parseHysteria2(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("hysteria2 parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("hysteria2 %w", err)
	}
	q := u.Query()

	password := u.User.Username()
	if pass, ok := u.User.Password(); ok && pass != "" {
		password = password + ":" + pass
	}

	tlsCfg := &model.TLSConfig{
		Enabled:     true,
		SNI:         q.Get("sni"),
		ALPN:        splitCSV(q.Get("alpn")),
		Fingerprint: q.Get("pinSHA256"),
	}
	if scv := parseBoolParam(q.Get("insecure")); scv != model.TriUnset {
		tlsCfg.SkipCertVerify = scv
	}

	ports := q.Get("mport")
	if ports == "" {
		ports = q.Get("ports")
	}

	return model.Proxy{
		Name:     defaultName(u.Fragment, u.Hostname(), port),
		Type:     model.TypeHysteria2,
		Server:   u.Hostname(),
		Port:     port,
		Password: password,
		TLS:      tlsCfg,
		Hysteria2: &model.Hysteria2Options{
			Obfs:         q.Get("obfs"),
			ObfsPassword: q.Get("obfs-password"),
			Ports:        ports,
			Up:           q.Get("upmbps"),
			Down:         q.Get("downmbps"),
		},
	}, nil
}

func parseTUIC(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("tuic parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("tuic %w", err)
	}
	q := u.Query()
	uuid := u.User.Username()
	pass, _ := u.User.Password()

	tlsCfg := &model.TLSConfig{
		Enabled: true,
		SNI:     q.Get("sni"),
		ALPN:    splitCSV(q.Get("alpn")),
	}
	if scv := parseBoolParam(q.Get("allow_insecure")); scv != model.TriUnset {
		tlsCfg.SkipCertVerify = scv
	} else if scv := parseBoolParam(q.Get("insecure")); scv != model.TriUnset {
		tlsCfg.SkipCertVerify = scv
	}

	return model.Proxy{
		Name:     defaultName(u.Fragment, u.Hostname(), port),
		Type:     model.TypeTUIC,
		Server:   u.Hostname(),
		Port:     port,
		UUID:     uuid,
		Password: pass,
		TLS:      tlsCfg,
		TUIC: &model.TUICOptions{
			CongestionController: q.Get("congestion_control"),
			UDPRelayMode:         q.Get("udp_relay_mode"),
			DisableSNI:           parseBoolParam(q.Get("disable_sni")) == model.TriTrue,
			ReduceRTT:            parseBoolParam(q.Get("reduce_rtt")) == model.TriTrue,
		},
	}, nil
}

func parseWireGuard(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("wireguard parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("wireguard %w", err)
	}
	q := u.Query()
	privKey := u.User.Username()
	if privKey == "" {
		privKey = q.Get("privatekey")
	}
	mtu, _ := strconv.Atoi(q.Get("mtu"))
	var reserved []uint8
	for _, part := range splitCSV(q.Get("reserved")) {
		if n, err := strconv.Atoi(part); err == nil && n >= 0 && n <= 255 {
			reserved = append(reserved, uint8(n))
		}
	}

	var ip4, ip6 string
	for _, addr := range splitCSV(q.Get("address")) {
		addr = strings.SplitN(addr, "/", 2)[0]
		if strings.Contains(addr, ":") {
			ip6 = addr
		} else {
			ip4 = addr
		}
	}

	return model.Proxy{
		Name:   defaultName(u.Fragment, u.Hostname(), port),
		Type:   model.TypeWireGuard,
		Server: u.Hostname(),
		Port:   port,
		UDP:    model.TriTrue,
		WireGuard: &model.WireGuardOptions{
			PrivateKey:   privKey,
			PublicKey:    q.Get("publickey"),
			PreSharedKey: q.Get("presharedkey"),
			IP:           ip4,
			IPv6:         ip6,
			Reserved:     reserved,
			MTU:          mtu,
			DNS:          splitCSV(q.Get("dns")),
		},
	}, nil
}

func parseAnyTLS(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("anytls parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("anytls %w", err)
	}
	q := u.Query()
	tlsCfg := &model.TLSConfig{
		Enabled:           true,
		SNI:               q.Get("sni"),
		ALPN:              splitCSV(q.Get("alpn")),
		ClientFingerprint: q.Get("fp"),
	}
	if scv := parseBoolParam(q.Get("insecure")); scv != model.TriUnset {
		tlsCfg.SkipCertVerify = scv
	}
	interval, _ := strconv.Atoi(q.Get("idle_session_check_interval"))
	timeout, _ := strconv.Atoi(q.Get("idle_session_timeout"))
	minSess, _ := strconv.Atoi(q.Get("min_idle_session"))

	return model.Proxy{
		Name:     defaultName(u.Fragment, u.Hostname(), port),
		Type:     model.TypeAnyTLS,
		Server:   u.Hostname(),
		Port:     port,
		Password: u.User.Username(),
		TLS:      tlsCfg,
		AnyTLS: &model.AnyTLSOptions{
			IdleSessionCheckInterval: interval,
			IdleSessionTimeout:       timeout,
			MinIdleSession:           minSess,
		},
	}, nil
}

func parseSocksHTTP(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("socks/http parse: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	q := u.Query()

	if scheme == "tg" {
		// tg://socks?server=1.2.3.4&port=1080&user=u&pass=p&remark=name
		host := strings.ToLower(u.Hostname())
		server := q.Get("server")
		port, err := parsePort(q.Get("port"))
		if err != nil {
			return model.Proxy{}, fmt.Errorf("tg link %w", err)
		}
		pType := model.TypeSOCKS5
		if host == "http" {
			pType = model.TypeHTTP
		}
		name := q.Get("remark")
		if name == "" {
			name = q.Get("remarks")
		}
		return model.Proxy{
			Name:     defaultName(name, server, port),
			Type:     pType,
			Server:   server,
			Port:     port,
			Username: q.Get("user"),
			Password: q.Get("pass"),
		}, nil
	}

	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("%s %w", scheme, err)
	}
	pType := model.TypeSOCKS5
	var tlsCfg *model.TLSConfig
	switch scheme {
	case "http":
		pType = model.TypeHTTP
	case "https":
		pType = model.TypeHTTPS
		tlsCfg = &model.TLSConfig{Enabled: true}
	}

	user := u.User.Username()
	pass, _ := u.User.Password()
	if user != "" && pass == "" && !strings.Contains(u.User.String(), ":") {
		// Some socks:// links base64-encode user:pass
		if b, err := DecodeBase64Flexible(user); err == nil && strings.Contains(string(b), ":") {
			parts := strings.SplitN(string(b), ":", 2)
			user, pass = parts[0], parts[1]
		}
	}

	return model.Proxy{
		Name:     defaultName(u.Fragment, u.Hostname(), port),
		Type:     pType,
		Server:   u.Hostname(),
		Port:     port,
		Username: user,
		Password: pass,
		TLS:      tlsCfg,
	}, nil
}
