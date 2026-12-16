package uri_test

import (
	"encoding/base64"
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/parser/uri"
)

func TestParseURIProtocols(t *testing.T) {
	vmessJSON := `{"v":"2","ps":"HK-VMess","add":"example.com","port":443,"id":"11111111-1111-1111-1111-111111111111","aid":0,"net":"ws","path":"/ws","host":"cdn.example.com","tls":"tls","sni":"cdn.example.com"}`
	vmessURI := "vmess://" + base64.StdEncoding.EncodeToString([]byte(vmessJSON))

	ssCred := base64.RawURLEncoding.EncodeToString([]byte("aes-128-gcm:secret"))
	ssURI := "ss://" + ssCred + "@198.51.100.1:8388?udp=true#US-SS"

	vlessURI := "vless://22222222-2222-2222-2222-222222222222@example.org:443?security=reality&pbk=pub123&sid=abcd&fp=chrome&sni=www.apple.com&flow=xtls-rprx-vision&type=tcp#JP-Reality"
	hy2URI := "hysteria2://mypass@hy2.example.com:8443?sni=hy2.example.com&obfs=salamander&obfs-password=obfspw&insecure=1#SG-Hy2"
	tuicURI := "tuic://33333333-3333-3333-3333-333333333333:tuicpw@tuic.example.com:443?congestion_control=bbr&alpn=h3&sni=tuic.example.com#UK-TUIC"
	wgURI := "wireguard://privkey123@wg.example.com:51820?publickey=pubkey456&address=10.0.0.2/32&mtu=1420&reserved=1,2,3#DE-WG"
	anytlsURI := "anytls://anypw@any.example.com:443?sni=any.example.com&fp=chrome#TW-AnyTLS"
	trojanURI := "trojan://trojanpw@tr.example.com:443?sni=tr.example.com&type=grpc&serviceName=grpc_svc#KR-Trojan"
	tgURI := "tg://socks?server=198.51.100.2&port=1080&user=u&pass=p&remark=TG-Socks"

	tests := []struct {
		name     string
		input    string
		wantType model.ProxyType
		wantName string
		check    func(t *testing.T, p model.Proxy)
	}{
		{
			name:     "ss sip002",
			input:    ssURI,
			wantType: model.TypeSS,
			wantName: "US-SS",
			check: func(t *testing.T, p model.Proxy) {
				if p.Cipher != "aes-128-gcm" || p.Password != "secret" || p.Port != 8388 {
					t.Fatalf("unexpected ss fields: %+v", p)
				}
				if p.UDP != model.TriTrue {
					t.Fatalf("expected UDP=true")
				}
			},
		},
		{
			name:     "vmess json",
			input:    vmessURI,
			wantType: model.TypeVMess,
			wantName: "HK-VMess",
			check: func(t *testing.T, p model.Proxy) {
				if p.Transport == nil || p.Transport.Type != "ws" || p.Transport.Path != "/ws" {
					t.Fatalf("unexpected vmess transport: %+v", p.Transport)
				}
				if p.TLS == nil || !p.TLS.Enabled || p.TLS.SNI != "cdn.example.com" {
					t.Fatalf("unexpected vmess tls: %+v", p.TLS)
				}
			},
		},
		{
			name:     "vless reality",
			input:    vlessURI,
			wantType: model.TypeVLESS,
			wantName: "JP-Reality",
			check: func(t *testing.T, p model.Proxy) {
				if p.VLESS == nil || p.VLESS.Flow != "xtls-rprx-vision" {
					t.Fatalf("unexpected vless opts: %+v", p.VLESS)
				}
				if p.TLS == nil || p.TLS.Reality == nil || p.TLS.Reality.PublicKey != "pub123" || p.TLS.Reality.ShortID != "abcd" {
					t.Fatalf("unexpected reality config: %+v", p.TLS)
				}
			},
		},
		{
			name:     "hysteria2",
			input:    hy2URI,
			wantType: model.TypeHysteria2,
			wantName: "SG-Hy2",
			check: func(t *testing.T, p model.Proxy) {
				if p.Hysteria2 == nil || p.Hysteria2.Obfs != "salamander" || p.TLS.SkipCertVerify != model.TriTrue {
					t.Fatalf("unexpected hy2: %+v", p)
				}
			},
		},
		{
			name:     "tuic",
			input:    tuicURI,
			wantType: model.TypeTUIC,
			wantName: "UK-TUIC",
			check: func(t *testing.T, p model.Proxy) {
				if p.TUIC == nil || p.TUIC.CongestionController != "bbr" || p.Password != "tuicpw" {
					t.Fatalf("unexpected tuic: %+v", p)
				}
			},
		},
		{
			name:     "wireguard",
			input:    wgURI,
			wantType: model.TypeWireGuard,
			wantName: "DE-WG",
			check: func(t *testing.T, p model.Proxy) {
				if p.WireGuard == nil || p.WireGuard.PublicKey != "pubkey456" || p.WireGuard.MTU != 1420 || len(p.WireGuard.Reserved) != 3 {
					t.Fatalf("unexpected wg: %+v", p.WireGuard)
				}
			},
		},
		{
			name:     "anytls",
			input:    anytlsURI,
			wantType: model.TypeAnyTLS,
			wantName: "TW-AnyTLS",
		},
		{
			name:     "trojan grpc",
			input:    trojanURI,
			wantType: model.TypeTrojan,
			wantName: "KR-Trojan",
			check: func(t *testing.T, p model.Proxy) {
				if p.Transport == nil || p.Transport.Type != "grpc" || p.Transport.ServiceName != "grpc_svc" {
					t.Fatalf("unexpected trojan transport: %+v", p.Transport)
				}
			},
		},
		{
			name:     "tg socks",
			input:    tgURI,
			wantType: model.TypeSOCKS5,
			wantName: "TG-Socks",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, ok, err := uri.ParseLine(tc.input)
			if !ok || err != nil {
				t.Fatalf("ParseLine(%q) failed: ok=%v err=%v", tc.input, ok, err)
			}
			if p.Type != tc.wantType || p.Name != tc.wantName {
				t.Fatalf("got type=%s name=%q, want type=%s name=%q", p.Type, p.Name, tc.wantType, tc.wantName)
			}
			if tc.check != nil {
				tc.check(t, p)
			}
		})
	}
}
