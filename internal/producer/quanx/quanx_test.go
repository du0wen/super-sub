package quanx_test

import (
	"strings"
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/producer"
	"super-sub/internal/producer/opts"
	"super-sub/internal/producer/quanx"
	"super-sub/internal/profile"
)

func TestQuanXProduceListOnly(t *testing.T) {
	proxies := []model.Proxy{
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
			Name:   "SG-VMess",
			Type:   model.TypeVMess,
			Server: "198.51.100.2",
			Port:   443,
			UUID:   "11111111-1111-1111-1111-111111111111",
			Cipher: "auto",
			TLS:    &model.TLSConfig{Enabled: true, SNI: "ws.example.com"},
			Transport: &model.TransportConfig{
				Type: "ws",
				Path: "/ws",
				Host: "ws.example.com",
			},
		},
		{
			Name:     "JP-Trojan",
			Type:     model.TypeTrojan,
			Server:   "198.51.100.3",
			Port:     443,
			Password: "pass",
			TLS:      &model.TLSConfig{Enabled: true, SNI: "tj.example.com", SkipCertVerify: model.TriTrue},
		},
	}

	out, err := (quanx.Producer{}).Produce(proxies, opts.ProduceOptions{ListOnly: true})
	if err != nil {
		t.Fatalf("Produce failed: %v", err)
	}
	text := string(out)
	for _, want := range []string{
		"shadowsocks=198.51.100.1:8388, method=aes-128-gcm, password=secret, udp-relay=true, tag=HK-SS",
		"vmess=198.51.100.2:443, method=auto, password=11111111-1111-1111-1111-111111111111, obfs=wss, obfs-host=ws.example.com, obfs-uri=/ws, tag=SG-VMess",
		"trojan=198.51.100.3:443, password=pass, over-tls=true, tls-host=tj.example.com, tls-verification=false, tag=JP-Trojan",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("expected line %q in output:\n%s", want, text)
		}
	}
}

func TestQuanXProduceFullConfigWithProfile(t *testing.T) {
	proxies := []model.Proxy{
		{Name: "HK-01", Type: model.TypeSS, Server: "198.51.100.1", Port: 8388, Cipher: "aes-128-gcm", Password: "secret"},
	}
	prof := &profile.ResolvedProfile{
		Name: "qx-prof",
		Groups: []profile.ResolvedGroup{
			{Name: "Proxy", Type: "select", Proxies: []string{"HK-01", "DIRECT"}},
		},
		Rules: []model.Rule{
			{Type: "DOMAIN-SUFFIX", Value: "google.com", Policy: "Proxy"},
			{Type: "MATCH", Policy: "Proxy"},
		},
		BaseTemplates: map[string]string{
			"quanx": "[general]\nserver_check_url=http://cp.cloudflare.com/generate_204\n",
		},
	}

	out, err := (quanx.Producer{}).Produce(proxies, opts.ProduceOptions{Profile: prof})
	if err != nil {
		t.Fatalf("Produce failed: %v", err)
	}
	text := string(out)
	for _, want := range []string{
		"server_check_url=http://cp.cloudflare.com/generate_204",
		"[server_local]",
		"shadowsocks=198.51.100.1:8388",
		"[policy]",
		"static=Proxy, HK-01, direct",
		"[filter_local]",
		"HOST-SUFFIX,google.com,Proxy",
		"FINAL,Proxy",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("expected %q in config:\n%s", want, text)
		}
	}
}

func TestDetectQuanXFromUA(t *testing.T) {
	if got := producer.DetectTargetFromUA("Quantumult%20X/1.4.0 (iPhone; iOS 17.0)"); got != "quanx" {
		t.Fatalf("expected quanx, got %q", got)
	}
}

func TestQuanXPolicyFallbackAndUnsupportedProxyFiltering(t *testing.T) {
	proxies := []model.Proxy{
		{Name: "HK-01", Type: model.TypeSS, Server: "198.51.100.1", Port: 8388, Cipher: "aes-128-gcm", Password: "secret"},
		{Name: "Hy2-Only", Type: model.TypeHysteria2, Server: "198.51.100.2", Port: 443, Password: "pass"},
	}
	prof := &profile.ResolvedProfile{
		Name: "qx-fallback-test",
		Groups: []profile.ResolvedGroup{
			{Name: "Proxy", Type: "select", Proxies: []string{"🇦🇺 澳洲节点", "DIRECT"}},
			{Name: "🇦🇺 澳洲节点", Type: "url-test", URL: "http://www.gstatic.com/generate_204", Interval: 600, Proxies: []string{"DIRECT"}},
			{Name: "Hy2-Fallback", Type: "fallback", URL: "http://www.gstatic.com/generate_204", Interval: 600, Proxies: []string{"Hy2-Only"}},
			{Name: "HK-Auto", Type: "url-test", URL: "http://www.gstatic.com/generate_204", Interval: 600, Proxies: []string{"HK-01", "DIRECT"}},
		},
		Rules: []model.Rule{
			{Type: "MATCH", Policy: "Proxy"},
		},
	}

	out, err := (quanx.Producer{}).Produce(proxies, opts.ProduceOptions{Profile: prof})
	if err != nil {
		t.Fatalf("Produce failed: %v", err)
	}
	text := string(out)

	for _, want := range []string{
		"static=Proxy, 🇦🇺 澳洲节点, direct\n",
		"static=🇦🇺 澳洲节点, direct\n",
		"static=Hy2-Fallback, direct\n",
		"url-latency-benchmark=HK-Auto, HK-01, check-interval=600\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("expected %q in output:\n%s", want, text)
		}
	}

	for _, unwanted := range []string{
		"url-latency-benchmark=🇦🇺 澳洲节点",
		"available=Hy2-Fallback",
		"Hy2-Only",
	} {
		if strings.Contains(text, unwanted) {
			t.Errorf("unexpected %q in output:\n%s", unwanted, text)
		}
	}
}

func TestQuanXNoImplicitGeneralOrDNSWithoutBaseTemplate(t *testing.T) {
	proxies := []model.Proxy{
		{Name: "HK-01", Type: model.TypeSS, Server: "198.51.100.1", Port: 8388, Cipher: "aes-128-gcm", Password: "secret"},
	}

	out, err := (quanx.Producer{}).Produce(proxies, opts.ProduceOptions{})
	if err != nil {
		t.Fatalf("Produce failed: %v", err)
	}
	text := string(out)
	if !strings.HasPrefix(text, "[server_local]\n") {
		t.Fatalf("expected output to start with [server_local] without implicit [general]/[dns]:\n%s", text)
	}
	for _, unwanted := range []string{"[general]", "[dns]"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("did not expect implicit %q in output:\n%s", unwanted, text)
		}
	}
}
