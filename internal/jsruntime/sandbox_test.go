package jsruntime_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"super-sub/internal/jsruntime"
	"super-sub/internal/model"
)

func TestSandboxOperatorFilterAndTimeout(t *testing.T) {
	sb := jsruntime.NewSandbox(200 * time.Millisecond)
	proxies := []model.Proxy{
		{Name: "HK-1", Type: model.TypeSS, Server: "1.1.1.1", Port: 8388},
		{Name: "JP-1", Type: model.TypeVLESS, Server: "2.2.2.2", Port: 443},
	}

	t.Run("operator mutates names", func(t *testing.T) {
		script := `
		function operator(proxies, args) {
			return proxies.map(function(p) {
				p.name = args.prefix + p.name;
				return p;
			});
		}`
		out, err := sb.RunOperator(context.Background(), script, proxies, map[string]any{"prefix": "[VIP] "})
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 2 || out[0].Name != "[VIP] HK-1" || out[1].Name != "[VIP] JP-1" {
			t.Fatalf("unexpected operator output: %+v", out)
		}
	})

	t.Run("filter boolean mask", func(t *testing.T) {
		script := `
		function filter(proxies) {
			return proxies.map(function(p) { return p.name.indexOf("HK") !== -1; });
		}`
		out, err := sb.RunFilter(context.Background(), script, proxies, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(out) != 1 || out[0].Name != "HK-1" {
			t.Fatalf("unexpected filter output: %+v", out)
		}
	})

	t.Run("response transformer", func(t *testing.T) {
		script := `
		function transform(content, headers, args) {
			return content + "\n# transformed";
		}`
		out, err := sb.RunResponseTransformer(context.Background(), script, "line1", nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(out, "# transformed") {
			t.Fatalf("unexpected transform output: %q", out)
		}
	})

	t.Run("infinite loop interrupted on timeout", func(t *testing.T) {
		script := `function operator(proxies) { while (true) {} }`
		start := time.Now()
		_, err := sb.RunOperator(context.Background(), script, proxies, nil)
		if err == nil {
			t.Fatalf("expected timeout error")
		}
		if time.Since(start) > 2*time.Second {
			t.Fatalf("timeout took too long: %v", time.Since(start))
		}
	})
}
