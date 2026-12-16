package producer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
	"super-sub/internal/producer"
	"super-sub/internal/producer/opts"
)

func sampleProxies() []model.Proxy {
	return []model.Proxy{
		{
			Name:     "HK-SS",
			Type:     model.TypeSS,
			Server:   "198.51.100.1",
			Port:     8388,
			Cipher:   "aes-128-gcm",
			Password: "secret",
			UDP:      model.TriTrue,
		},
		{
			Name:   "JP-Reality",
			Type:   model.TypeVLESS,
			Server: "198.51.100.2",
			Port:   443,
			UUID:   "11111111-1111-1111-1111-111111111111",
			VLESS:  &model.VLESSOptions{Flow: "xtls-rprx-vision"},
			TLS: &model.TLSConfig{
				Enabled:           true,
				SNI:               "www.apple.com",
				ClientFingerprint: "chrome",
				Reality: &model.RealityConfig{
					PublicKey: "pub123",
					ShortID:   "abcd",
				},
			},
		},
	}
}

func TestProducers(t *testing.T) {
	reg := producer.NewRegistry()
	proxies := sampleProxies()

	t.Run("mihomo", func(t *testing.T) {
		p, err := reg.Get("mihomo")
		if err != nil {
			t.Fatal(err)
		}
		out, err := p.Produce(proxies, opts.ProduceOptions{})
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := yaml.Unmarshal(out, &doc); err != nil {
			t.Fatalf("invalid mihomo yaml: %v", err)
		}
		if _, ok := doc["proxy-groups"]; !ok {
			t.Fatalf("expected proxy-groups in full mihomo output")
		}
	})

	t.Run("singbox", func(t *testing.T) {
		p, err := reg.Get("singbox")
		if err != nil {
			t.Fatal(err)
		}
		out, err := p.Produce(proxies, opts.ProduceOptions{})
		if err != nil {
			t.Fatal(err)
		}
		var doc map[string]any
		if err := json.Unmarshal(out, &doc); err != nil {
			t.Fatalf("invalid singbox json: %v", err)
		}
		if _, ok := doc["outbounds"]; !ok {
			t.Fatalf("expected outbounds in singbox output")
		}
	})

	t.Run("surge", func(t *testing.T) {
		p, err := reg.Get("surge")
		if err != nil {
			t.Fatal(err)
		}
		out, err := p.Produce(proxies, opts.ProduceOptions{})
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out), "[Proxy]") || !strings.Contains(string(out), "HK-SS = ss") {
			t.Fatalf("unexpected surge output:\n%s", string(out))
		}
	})

	t.Run("ua detection", func(t *testing.T) {
		if got := producer.DetectTargetFromUA("clash-verge/v1.7.7"); got != "mihomo" {
			t.Fatalf("got %s, want mihomo", got)
		}
		if got := producer.DetectTargetFromUA("SFA/1.9.0"); got != "singbox" {
			t.Fatalf("got %s, want singbox", got)
		}
		if got := producer.DetectTargetFromUA("Surge/5.0"); got != "surge" {
			t.Fatalf("got %s, want surge", got)
		}
	})
}
