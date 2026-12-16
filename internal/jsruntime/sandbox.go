package jsruntime

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/dop251/goja"

	"super-sub/internal/model"
)

// Sandbox executes user-supplied JavaScript in an isolated Goja runtime
// with strict execution timeout and no filesystem/OS access.
type Sandbox struct {
	timeout time.Duration
}

// NewSandbox creates a Sandbox with the given execution timeout.
func NewSandbox(timeout time.Duration) *Sandbox {
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	return &Sandbox{timeout: timeout}
}

func (s *Sandbox) newVM(ctx context.Context) (*goja.Runtime, func()) {
	vm := goja.New()
	vm.SetFieldNameMapper(goja.TagFieldNameMapper("json", true))

	// Inject controlled $log helper
	_ = vm.Set("$log", map[string]any{
		"info": func(msg string, args ...any) {
			slog.Info("[js] "+msg, "args", args)
		},
		"warn": func(msg string, args ...any) {
			slog.Warn("[js] "+msg, "args", args)
		},
		"error": func(msg string, args ...any) {
			slog.Error("[js] "+msg, "args", args)
		},
	})

	timer := time.AfterFunc(s.timeout, func() {
		vm.Interrupt("js execution timeout")
	})
	stopCtx := context.AfterFunc(ctx, func() {
		vm.Interrupt("context canceled")
	})

	cleanup := func() {
		timer.Stop()
		stopCtx()
	}
	return vm, cleanup
}

// RunOperator executes a JS operator script expecting `function operator(proxies, args)`
// (with automatic fallback to Sub-Store `function filter(proxies, args)`) and returns
// the transformed or filtered proxy slice.
func (s *Sandbox) RunOperator(ctx context.Context, script string, proxies []model.Proxy, args map[string]any) ([]model.Proxy, error) {
	vm, cleanup := s.newVM(ctx)
	defer cleanup()

	if _, err := vm.RunString(script); err != nil {
		return nil, fmt.Errorf("js compile/run: %w", err)
	}

	fnVal := vm.Get("operator")
	fn, ok := goja.AssertFunction(fnVal)
	fnName := "operator"
	if !ok {
		fnVal = vm.Get("filter")
		fn, ok = goja.AssertFunction(fnVal)
		fnName = "filter"
	}
	if !ok {
		return nil, fmt.Errorf("js script must define function operator(proxies, args)")
	}

	rawProxies, err := proxiesToGeneric(proxies)
	if err != nil {
		return nil, err
	}
	if args == nil {
		args = map[string]any{}
	}

	res, err := fn(goja.Undefined(), vm.ToValue(rawProxies), vm.ToValue(args))
	if err != nil {
		return nil, fmt.Errorf("js %s(): %w", fnName, err)
	}

	return decodeProxyResult(res.Export(), proxies)
}

// RunFilter executes a JS filter script expecting `function filter(proxies, args)`
// (or `function operator(proxies, args)`).
// The function may return either a []bool mask matching len(proxies) or a filtered []proxy array.
func (s *Sandbox) RunFilter(ctx context.Context, script string, proxies []model.Proxy, args map[string]any) ([]model.Proxy, error) {
	vm, cleanup := s.newVM(ctx)
	defer cleanup()

	if _, err := vm.RunString(script); err != nil {
		return nil, fmt.Errorf("js compile/run: %w", err)
	}

	fnVal := vm.Get("filter")
	fn, ok := goja.AssertFunction(fnVal)
	fnName := "filter"
	if !ok {
		fnVal = vm.Get("operator")
		fn, ok = goja.AssertFunction(fnVal)
		fnName = "operator"
	}
	if !ok {
		return nil, fmt.Errorf("js script must define function filter(proxies, args)")
	}

	rawProxies, err := proxiesToGeneric(proxies)
	if err != nil {
		return nil, err
	}
	if args == nil {
		args = map[string]any{}
	}

	res, err := fn(goja.Undefined(), vm.ToValue(rawProxies), vm.ToValue(args))
	if err != nil {
		return nil, fmt.Errorf("js %s(): %w", fnName, err)
	}

	return decodeProxyResult(res.Export(), proxies)
}

func decodeProxyResult(exported any, proxies []model.Proxy) ([]model.Proxy, error) {
	if arr, ok := exported.([]any); ok {
		if len(arr) == 0 {
			return nil, nil
		}
		// Check if it's a boolean mask
		if _, isBool := arr[0].(bool); isBool {
			out := make([]model.Proxy, 0, len(proxies))
			for i, item := range arr {
				if i >= len(proxies) {
					break
				}
				if keep, ok := item.(bool); ok && keep {
					out = append(out, proxies[i])
				}
			}
			return out, nil
		}
	}

	return genericToProxies(exported)
}

// RunResponseTransformer executes `function transform(content, headers, args)` on rendered output text.
func (s *Sandbox) RunResponseTransformer(ctx context.Context, script string, content string, headers map[string]string, args map[string]any) (string, error) {
	vm, cleanup := s.newVM(ctx)
	defer cleanup()

	if _, err := vm.RunString(script); err != nil {
		return "", fmt.Errorf("js compile/run: %w", err)
	}

	fnVal := vm.Get("transform")
	fn, ok := goja.AssertFunction(fnVal)
	if !ok {
		return "", fmt.Errorf("js script must define function transform(content, headers, args)")
	}

	if headers == nil {
		headers = map[string]string{}
	}
	if args == nil {
		args = map[string]any{}
	}

	res, err := fn(goja.Undefined(), vm.ToValue(content), vm.ToValue(headers), vm.ToValue(args))
	if err != nil {
		return "", fmt.Errorf("js transform(): %w", err)
	}
	return res.String(), nil
}

func proxiesToGeneric(proxies []model.Proxy) ([]any, error) {
	b, err := json.Marshal(proxies)
	if err != nil {
		return nil, fmt.Errorf("marshal proxies for js: %w", err)
	}
	var out []any
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("unmarshal generic proxies: %w", err)
	}
	return out, nil
}

func genericToProxies(v any) ([]model.Proxy, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal js result: %w", err)
	}
	var out []model.Proxy
	if err := json.Unmarshal(b, &out); err != nil {
		return nil, fmt.Errorf("unmarshal js proxies: %w", err)
	}
	return out, nil
}
