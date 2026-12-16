package producer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"super-sub/internal/model"
	"super-sub/internal/producer/mihomo"
	"super-sub/internal/producer/opts"
	"super-sub/internal/producer/singbox"
	"super-sub/internal/producer/surge"
	"super-sub/internal/profile"
)

func TestBaseTemplatesAppliedAcrossProducers(t *testing.T) {
	proxies := []model.Proxy{
		{
			Name:     "HK-01",
			Type:     model.TypeSS,
			Server:   "198.51.100.1",
			Port:     8388,
			Cipher:   "aes-128-gcm",
			Password: "secret",
		},
	}

	prof := &profile.ResolvedProfile{
		Name: "custom-tpl-test",
		Groups: []profile.ResolvedGroup{
			{Name: "Proxy", Type: "select", Proxies: []string{"HK-01", "DIRECT"}},
		},
		Rules: []model.Rule{
			{Type: "MATCH", Policy: "Proxy"},
		},
		BaseTemplates: map[string]string{
			"mihomo": "mixed-port: 7899\nallow-lan: false\ndns:\n  enable: true\n  enhanced-mode: fake-ip\n",
			"singbox": `{"log":{"level":"warn"},"route":{"auto_detect_interface":true}}`,
			"surge": "[General]\nloglevel = info\ndns-server = system, 223.5.5.5\n",
		},
	}

	// 1. Mihomo
	mBytes, err := (mihomo.Producer{}).Produce(proxies, opts.ProduceOptions{Profile: prof})
	if err != nil {
		t.Fatalf("mihomo Produce failed: %v", err)
	}
	var mDoc map[string]any
	if err := yaml.Unmarshal(mBytes, &mDoc); err != nil {
		t.Fatalf("mihomo YAML unmarshal failed: %v", err)
	}
	if mDoc["mixed-port"] != 7899 {
		t.Errorf("expected mihomo mixed-port 7899, got %v", mDoc["mixed-port"])
	}
	if _, ok := mDoc["dns"].(map[string]any); !ok {
		t.Errorf("expected custom mihomo dns block to be preserved")
	}
	if _, ok := mDoc["proxies"].([]any); !ok {
		t.Errorf("expected mihomo proxies to be injected")
	}

	// 2. Sing-box
	sBytes, err := (singbox.Producer{}).Produce(proxies, opts.ProduceOptions{Profile: prof})
	if err != nil {
		t.Fatalf("singbox Produce failed: %v", err)
	}
	var sDoc map[string]any
	if err := json.Unmarshal(sBytes, &sDoc); err != nil {
		t.Fatalf("singbox JSON unmarshal failed: %v", err)
	}
	if logMap, ok := sDoc["log"].(map[string]any); !ok || logMap["level"] != "warn" {
		t.Errorf("expected singbox log.level warn, got %v", sDoc["log"])
	}
	if routeMap, ok := sDoc["route"].(map[string]any); !ok || routeMap["auto_detect_interface"] != true || routeMap["final"] != "Proxy" {
		t.Errorf("expected singbox route.auto_detect_interface=true & final=Proxy, got %v", sDoc["route"])
	}

	// 3. Surge
	sgBytes, err := (surge.Producer{}).Produce(proxies, opts.ProduceOptions{Profile: prof})
	if err != nil {
		t.Fatalf("surge Produce failed: %v", err)
	}
	sgOut := string(sgBytes)
	if !strings.Contains(sgOut, "dns-server = system, 223.5.5.5") {
		t.Errorf("expected custom surge [General] dns-server, got:\n%s", sgOut)
	}
	if !strings.Contains(sgOut, "[Proxy]") || !strings.Contains(sgOut, "[Rule]") {
		t.Errorf("expected [Proxy] and [Rule] sections in surge output:\n%s", sgOut)
	}
}
