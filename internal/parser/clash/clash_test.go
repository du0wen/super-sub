package clash_test

import (
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/parser/clash"
)

func TestParseClashYAML(t *testing.T) {
	yml := `
proxies:
  - name: "HK-VLESS"
    type: vless
    server: 198.51.100.10
    port: 443
    uuid: 11111111-1111-1111-1111-111111111111
    tls: true
    servername: hk.example.com
    network: ws
    ws-opts:
      path: /vless
      headers:
        Host: hk.example.com
  - name: "JP-Hy2"
    type: hysteria2
    server: 198.51.100.11
    port: 8443
    password: secret
    sni: jp.example.com
    skip-cert-verify: true
`
	proxies, ok, err := clash.Parse([]byte(yml))
	if err != nil || !ok {
		t.Fatalf("clash.Parse failed: ok=%v err=%v", ok, err)
	}
	if len(proxies) != 2 {
		t.Fatalf("expected 2 proxies, got %d", len(proxies))
	}
	if proxies[0].Type != model.TypeVLESS || proxies[0].Transport == nil || proxies[0].Transport.Path != "/vless" {
		t.Fatalf("unexpected vless proxy: %+v", proxies[0])
	}
	if proxies[1].Type != model.TypeHysteria2 || proxies[1].TLS == nil || proxies[1].TLS.SkipCertVerify != model.TriTrue {
		t.Fatalf("unexpected hy2 proxy: %+v", proxies[1])
	}
}
