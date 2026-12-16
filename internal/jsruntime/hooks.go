package jsruntime

import (
	"context"

	"super-sub/internal/model"
)

// ScriptOperator adapts a JS operator script to pipeline.Processor.
type ScriptOperator struct {
	Sandbox *Sandbox
	Script  string
	Args    map[string]any
}

func (o *ScriptOperator) Name() string { return "ScriptOperator" }

func (o *ScriptOperator) Process(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if o.Sandbox == nil || o.Script == "" {
		return proxies, nil
	}
	return o.Sandbox.RunOperator(ctx, o.Script, proxies, o.Args)
}

// ScriptFilter adapts a JS filter script to pipeline.Processor.
type ScriptFilter struct {
	Sandbox *Sandbox
	Script  string
	Args    map[string]any
}

func (f *ScriptFilter) Name() string { return "ScriptFilter" }

func (f *ScriptFilter) Process(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if f.Sandbox == nil || f.Script == "" {
		return proxies, nil
	}
	return f.Sandbox.RunFilter(ctx, f.Script, proxies, f.Args)
}
