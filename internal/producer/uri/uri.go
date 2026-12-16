package uri

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
)

// Producer generates plain URI lines or Base64-encoded mixed/v2ray subscriptions.
type Producer struct {
	Base64Encode bool
}

func (p Producer) Name() string {
	if p.Base64Encode {
		return "mixed"
	}
	return "uri"
}

func (Producer) ContentType() string { return "text/plain; charset=utf-8" }

func (Producer) Supports(t model.ProxyType) bool {
	switch t {
	case model.TypeSS, model.TypeVMess, model.TypeVLESS, model.TypeTrojan,
		model.TypeHysteria2, model.TypeTUIC, model.TypeAnyTLS, model.TypeSOCKS5, model.TypeHTTP:
		return true
	default:
		return false
	}
}

func (p Producer) Produce(proxies []model.Proxy, _ opts.ProduceOptions) ([]byte, error) {
	lines := make([]string, 0, len(proxies))
	for _, proxy := range proxies {
		if line, ok := FormatURI(proxy); ok {
			lines = append(lines, line)
		}
	}
	joined := strings.Join(lines, "\n")
	if p.Base64Encode {
		return []byte(base64.StdEncoding.EncodeToString([]byte(joined))), nil
	}
	return []byte(joined), nil
}

// FormatURI serializes a model.Proxy into its share URI representation.
func FormatURI(p model.Proxy) (string, bool) {
	hostPort := net.JoinHostPort(p.Server, fmt.Sprint(p.Port))
	frag := url.PathEscape(p.Name)

	switch p.Type {
	case model.TypeSS:
		cred := base64.RawURLEncoding.EncodeToString([]byte(p.Cipher + ":" + p.Password))
		return fmt.Sprintf("ss://%s@%s#%s", cred, hostPort, frag), true
	case model.TypeVMess:
		payload := map[string]any{
			"v":    "2",
			"ps":   p.Name,
			"add":  p.Server,
			"port": p.Port,
			"id":   p.UUID,
			"aid":  0,
			"scy":  p.Cipher,
			"net":  "tcp",
		}
		if p.VMess != nil {
			payload["aid"] = p.VMess.AlterID
		}
		if p.Transport != nil && p.Transport.Type != "" {
			payload["net"] = p.Transport.Type
			payload["path"] = p.Transport.Path
			payload["host"] = p.Transport.Host
			if p.Transport.Type == "grpc" && p.Transport.ServiceName != "" {
				payload["path"] = p.Transport.ServiceName
			}
		}
		if p.TLS != nil && p.TLS.Enabled {
			payload["tls"] = "tls"
			payload["sni"] = p.TLS.SNI
		}
		b, err := json.Marshal(payload)
		if err != nil {
			return "", false
		}
		return "vmess://" + base64.StdEncoding.EncodeToString(b), true
	case model.TypeVLESS:
		q := url.Values{}
		q.Set("encryption", "none")
		if p.VLESS != nil && p.VLESS.Flow != "" {
			q.Set("flow", p.VLESS.Flow)
		}
		applyQueryTLSAndTransport(q, p)
		return fmt.Sprintf("vless://%s@%s?%s#%s", p.UUID, hostPort, q.Encode(), frag), true
	case model.TypeTrojan:
		q := url.Values{}
		applyQueryTLSAndTransport(q, p)
		raw := fmt.Sprintf("trojan://%s@%s", url.QueryEscape(p.Password), hostPort)
		if len(q) > 0 {
			raw += "?" + q.Encode()
		}
		return raw + "#" + frag, true
	case model.TypeHysteria2:
		q := url.Values{}
		if p.TLS != nil {
			if p.TLS.SNI != "" {
				q.Set("sni", p.TLS.SNI)
			}
			if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil && *scv {
				q.Set("insecure", "1")
			}
		}
		if p.Hysteria2 != nil && p.Hysteria2.Obfs != "" {
			q.Set("obfs", p.Hysteria2.Obfs)
			q.Set("obfs-password", p.Hysteria2.ObfsPassword)
		}
		raw := fmt.Sprintf("hysteria2://%s@%s", url.QueryEscape(p.Password), hostPort)
		if len(q) > 0 {
			raw += "?" + q.Encode()
		}
		return raw + "#" + frag, true
	case model.TypeTUIC:
		q := url.Values{}
		if p.TLS != nil && p.TLS.SNI != "" {
			q.Set("sni", p.TLS.SNI)
		}
		if p.TUIC != nil && p.TUIC.CongestionController != "" {
			q.Set("congestion_control", p.TUIC.CongestionController)
		}
		raw := fmt.Sprintf("tuic://%s:%s@%s", p.UUID, url.QueryEscape(p.Password), hostPort)
		if len(q) > 0 {
			raw += "?" + q.Encode()
		}
		return raw + "#" + frag, true
	case model.TypeAnyTLS:
		q := url.Values{}
		if p.TLS != nil && p.TLS.SNI != "" {
			q.Set("sni", p.TLS.SNI)
		}
		raw := fmt.Sprintf("anytls://%s@%s", url.QueryEscape(p.Password), hostPort)
		if len(q) > 0 {
			raw += "?" + q.Encode()
		}
		return raw + "#" + frag, true
	case model.TypeSOCKS5:
		return fmt.Sprintf("socks5://%s#%s", hostPort, frag), true
	case model.TypeHTTP:
		return fmt.Sprintf("http://%s#%s", hostPort, frag), true
	default:
		return "", false
	}
}

func applyQueryTLSAndTransport(q url.Values, p model.Proxy) {
	if p.TLS != nil && p.TLS.Enabled {
		if p.TLS.Reality != nil && p.TLS.Reality.PublicKey != "" {
			q.Set("security", "reality")
			q.Set("pbk", p.TLS.Reality.PublicKey)
			if p.TLS.Reality.ShortID != "" {
				q.Set("sid", p.TLS.Reality.ShortID)
			}
		} else {
			q.Set("security", "tls")
		}
		if p.TLS.SNI != "" {
			q.Set("sni", p.TLS.SNI)
		}
		if p.TLS.ClientFingerprint != "" {
			q.Set("fp", p.TLS.ClientFingerprint)
		}
		if len(p.TLS.ALPN) > 0 {
			q.Set("alpn", strings.Join(p.TLS.ALPN, ","))
		}
		if scv := p.TLS.SkipCertVerify.Ptr(); scv != nil && *scv {
			q.Set("allowInsecure", "1")
		}
	}
	if p.Transport != nil && p.Transport.Type != "" && p.Transport.Type != "tcp" {
		q.Set("type", p.Transport.Type)
		if p.Transport.Path != "" {
			q.Set("path", p.Transport.Path)
		}
		if p.Transport.Host != "" {
			q.Set("host", p.Transport.Host)
		}
		if p.Transport.ServiceName != "" {
			q.Set("serviceName", p.Transport.ServiceName)
		}
	}
}
