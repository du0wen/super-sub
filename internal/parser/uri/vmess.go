package uri

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"super-sub/internal/model"
)

type vmessJSON struct {
	V    any    `json:"v"`
	PS   string `json:"ps"`
	Add  string `json:"add"`
	Port any    `json:"port"`
	ID   string `json:"id"`
	Aid  any    `json:"aid"`
	Scy  string `json:"scy"`
	Net  string `json:"net"`
	Type string `json:"type"`
	Host string `json:"host"`
	Path string `json:"path"`
	TLS  string `json:"tls"`
	SNI  string `json:"sni"`
	ALPN string `json:"alpn"`
	FP   string `json:"fp"`
}

func parseVMess(raw string) (model.Proxy, error) {
	body, fragName := splitFragment(raw)
	payload := strings.TrimPrefix(body, "vmess://")

	// Standard URL format: vmess://uuid@host:port?params#name
	if strings.Contains(payload, "@") && !strings.HasPrefix(payload, "ey") {
		return parseVMessURL(raw)
	}

	decoded, err := DecodeBase64Flexible(payload)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("vmess decode: %w", err)
	}

	var vj vmessJSON
	if err := json.Unmarshal(decoded, &vj); err != nil {
		return model.Proxy{}, fmt.Errorf("vmess unmarshal json: %w", err)
	}

	port, err := anyToInt(vj.Port)
	if err != nil || port <= 0 || port > 65535 {
		return model.Proxy{}, fmt.Errorf("vmess invalid port %v", vj.Port)
	}
	aid, _ := anyToInt(vj.Aid)
	cipher := vj.Scy
	if cipher == "" {
		cipher = "auto"
	}
	name := vj.PS
	if name == "" {
		name = fragName
	}

	proxy := model.Proxy{
		Name:   defaultName(name, vj.Add, port),
		Type:   model.TypeVMess,
		Server: vj.Add,
		Port:   port,
		UUID:   vj.ID,
		Cipher: cipher,
		VMess: &model.VMessOptions{
			AlterID: aid,
			AEAD:    aid == 0,
		},
	}

	if strings.EqualFold(vj.TLS, "tls") {
		proxy.TLS = &model.TLSConfig{
			Enabled:           true,
			SNI:               vj.SNI,
			ALPN:              splitCSV(vj.ALPN),
			ClientFingerprint: vj.FP,
		}
		if proxy.TLS.SNI == "" && vj.Host != "" {
			proxy.TLS.SNI = vj.Host
		}
	}

	netType := strings.ToLower(strings.TrimSpace(vj.Net))
	if netType != "" && netType != "tcp" {
		tr := &model.TransportConfig{
			Type: netType,
			Path: vj.Path,
			Host: vj.Host,
		}
		if netType == "grpc" {
			tr.ServiceName = vj.Path
			tr.Path = ""
			tr.Mode = vj.Type
		}
		proxy.Transport = tr
	}

	return proxy, nil
}

func parseVMessURL(raw string) (model.Proxy, error) {
	u, err := url.Parse(raw)
	if err != nil {
		return model.Proxy{}, fmt.Errorf("vmess url parse: %w", err)
	}
	port, err := parsePort(u.Port())
	if err != nil {
		return model.Proxy{}, fmt.Errorf("vmess %w", err)
	}
	q := u.Query()
	cipher := q.Get("encryption")
	if cipher == "" {
		cipher = "auto"
	}
	aid, _ := strconv.Atoi(q.Get("alterId"))
	proxy := model.Proxy{
		Name:   defaultName(u.Fragment, u.Hostname(), port),
		Type:   model.TypeVMess,
		Server: u.Hostname(),
		Port:   port,
		UUID:   u.User.Username(),
		Cipher: cipher,
		VMess: &model.VMessOptions{
			AlterID: aid,
			AEAD:    aid == 0,
		},
	}
	applyCommonQueryTLSAndTransport(&proxy, q)
	return proxy, nil
}

func anyToInt(v any) (int, error) {
	switch val := v.(type) {
	case float64:
		return int(val), nil
	case int:
		return val, nil
	case string:
		if strings.TrimSpace(val) == "" {
			return 0, nil
		}
		return strconv.Atoi(strings.TrimSpace(val))
	default:
		return 0, fmt.Errorf("unexpected type %T", v)
	}
}
