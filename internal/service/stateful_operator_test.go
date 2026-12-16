package service

import (
	"context"
	"testing"

	"super-sub/internal/jsruntime"
	"super-sub/internal/model"
	"super-sub/internal/store"
)

func TestBuildOperatorChainQuickSettingAndCustom(t *testing.T) {
	svc := &StatefulService{
		jsSandbox: jsruntime.NewSandbox(0),
	}

	chain, err := svc.buildOperatorChain([]store.OperatorSpec{
		{
			Type:    "quick_setting",
			Enabled: true,
			Config: map[string]any{
				"udp": "true",
				"tfo": "false",
				"scv": "true",
			},
		},
		{
			Type:    "custom",
			Enabled: true,
			Script: `function operator(proxies, args) {
				return proxies.map(function(p) {
					p.name = p.name + " [CUSTOM]";
					return p;
				});
			}`,
		},
	})
	if err != nil {
		t.Fatalf("buildOperatorChain failed: %v", err)
	}

	in := []model.Proxy{
		{
			Name:   "HK-01",
			Type:   model.TypeVLESS,
			Server: "198.51.100.1",
			Port:   443,
			TLS:    &model.TLSConfig{Enabled: true},
		},
	}

	out, err := chain.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("chain.Run failed: %v", err)
	}
	if len(out) != 1 {
		t.Fatalf("expected 1 proxy, got %d", len(out))
	}
	if out[0].UDP != model.TriTrue {
		t.Errorf("expected UDP TriTrue, got %v", out[0].UDP)
	}
	if out[0].TFO != model.TriFalse {
		t.Errorf("expected TFO TriFalse, got %v", out[0].TFO)
	}
	if out[0].TLS == nil || out[0].TLS.SkipCertVerify != model.TriTrue {
		t.Errorf("expected SkipCertVerify TriTrue, got %+v", out[0].TLS)
	}
	if out[0].Name != "HK-01 [CUSTOM]" {
		t.Errorf("expected name %q, got %q", "HK-01 [CUSTOM]", out[0].Name)
	}
}

func TestBuildOperatorChainUnifiedFilterAndLegacyMask(t *testing.T) {
	svc := &StatefulService{
		jsSandbox: jsruntime.NewSandbox(0),
	}

	chain, err := svc.buildOperatorChain([]store.OperatorSpec{
		{
			Type:    "js_filter",
			Enabled: true,
			Script: `function operator(proxies, args) {
				return proxies.filter(function(p) { return p.type !== "ss"; });
			}`,
		},
		{
			Type:    "js_filter",
			Enabled: true,
			Script: `function filter(proxies, args) {
				return proxies.map(function(p) { return p.name !== "DROP"; });
			}`,
		},
	})
	if err != nil {
		t.Fatalf("buildOperatorChain failed: %v", err)
	}

	in := []model.Proxy{
		{Name: "SS-01", Type: model.TypeSS, Server: "198.51.100.1", Port: 443},
		{Name: "DROP", Type: model.TypeVLESS, Server: "198.51.100.2", Port: 443},
		{Name: "KEEP", Type: model.TypeVLESS, Server: "198.51.100.3", Port: 443},
	}

	out, err := chain.Run(context.Background(), in)
	if err != nil {
		t.Fatalf("chain.Run failed: %v", err)
	}
	if len(out) != 1 || out[0].Name != "KEEP" {
		t.Fatalf("expected only KEEP proxy, got %+v", out)
	}
}
