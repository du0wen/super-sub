package filter

import (
	"context"
	"strings"

	"super-sub/internal/model"
)

// TypeFilter keeps or discards proxies by their protocol type.
type TypeFilter struct {
	Types map[model.ProxyType]bool
	Keep  bool
}

// NewTypeFilter constructs a TypeFilter for the given protocol names.
func NewTypeFilter(types []string, keep bool) *TypeFilter {
	m := make(map[model.ProxyType]bool, len(types))
	for _, t := range types {
		norm := model.ProxyType(strings.ToLower(strings.TrimSpace(t)))
		if norm != "" {
			m[norm] = true
		}
	}
	return &TypeFilter{Types: m, Keep: keep}
}

func (f *TypeFilter) Name() string { return "TypeFilter" }

func (f *TypeFilter) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if len(f.Types) == 0 {
		return proxies, nil
	}
	out := make([]model.Proxy, 0, len(proxies))
	for _, p := range proxies {
		inSet := f.Types[p.Type]
		if (f.Keep && inSet) || (!f.Keep && !inSet) {
			out = append(out, p)
		}
	}
	return out, nil
}
