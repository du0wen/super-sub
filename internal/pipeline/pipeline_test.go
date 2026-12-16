package pipeline_test

import (
	"context"
	"testing"

	"super-sub/internal/model"
	"super-sub/internal/pipeline"
)

func TestPipelineEndToEnd(t *testing.T) {
	emojiTrue := true
	chain, err := pipeline.BuildFromOptions(pipeline.ConvertOptions{
		RemoveUseless: true,
		Exclude:       []string{"测试"},
		Rename:        []string{`节点@Node`},
		Emoji:         &emojiTrue,
		AppendType:    true,
		UDP:           model.TriTrue,
		Sort:          true,
		Dedup:         true,
	})
	if err != nil {
		t.Fatalf("BuildFromOptions: %v", err)
	}

	input := []model.Proxy{
		{Name: "剩余流量：100GB", Type: model.TypeSS, Server: "1.1.1.1", Port: 80},
		{Name: "香港 节点", Type: model.TypeVMess, Server: "2.2.2.2", Port: 443},
		{Name: "香港 节点", Type: model.TypeVLESS, Server: "3.3.3.3", Port: 443},
		{Name: "日本 测试", Type: model.TypeTrojan, Server: "4.4.4.4", Port: 443},
	}

	out, err := chain.Run(context.Background(), input)
	if err != nil {
		t.Fatalf("chain.Run: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("expected 2 proxies after filtering, got %d: %+v", len(out), out)
	}
	if out[0].UDP != model.TriTrue || out[1].UDP != model.TriTrue {
		t.Fatalf("expected UDP=true on all nodes")
	}
	// Sorted ascending: [VLESS] before [VMESS]
	if out[0].Name != "[VLESS] 🇭🇰 香港 Node" || out[1].Name != "[VMESS] 🇭🇰 香港 Node" {
		t.Fatalf("unexpected names: %q, %q", out[0].Name, out[1].Name)
	}
}
