package surge_test

import (
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/parser/surge"
)

func TestParseSurgeSection(t *testing.T) {
	cfg := `
[General]
loglevel = notify

[Proxy]
DIRECT = direct
HK-SS = ss, 198.51.100.1, 8388, encrypt-method=aes-256-gcm, password=pw, obfs=tls, obfs-host=bing.com, udp-relay=true
JP-Snell = snell, 198.51.100.2, 6160, psk=snellpsk, version=4
`
	proxies, ok := surge.ParseSection(cfg)
	if !ok {
		t.Fatalf("expected surge [Proxy] section to be detected")
	}
	if len(proxies) != 2 {
		t.Fatalf("expected 2 proxies, got %d", len(proxies))
	}
	if proxies[0].Type != model.TypeSS || proxies[0].SS == nil || proxies[0].SS.Plugin != "obfs" {
		t.Fatalf("unexpected ss proxy: %+v", proxies[0])
	}
	if proxies[1].Type != model.TypeSnell || proxies[1].Snell == nil || proxies[1].Snell.Version != 4 {
		t.Fatalf("unexpected snell proxy: %+v", proxies[1])
	}
}
