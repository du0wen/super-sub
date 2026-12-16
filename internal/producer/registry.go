package producer

import (
	"fmt"
	"strings"

	"super-sub/internal/model"
	jsonprod "super-sub/internal/producer/json"
	"super-sub/internal/producer/mihomo"
	"super-sub/internal/producer/opts"
	"super-sub/internal/producer/quanx"
	"super-sub/internal/producer/singbox"
	"super-sub/internal/producer/surge"
	uriprod "super-sub/internal/producer/uri"
)

// ProduceOptions is an alias for opts.ProduceOptions.
type ProduceOptions = opts.ProduceOptions

// Producer converts normalized proxies into a target client configuration format.
type Producer interface {
	Name() string
	ContentType() string
	Supports(model.ProxyType) bool
	Produce(proxies []model.Proxy, options opts.ProduceOptions) ([]byte, error)
}

// Registry maps target names and aliases to Producer implementations.
type Registry struct {
	producers map[string]Producer
}

// NewRegistry creates a Registry pre-populated with all Phase 1 producers.
func NewRegistry() *Registry {
	r := &Registry{
		producers: make(map[string]Producer),
	}
	m := mihomo.Producer{}
	sb := singbox.Producer{}
	sg := surge.Producer{}
	qx := quanx.Producer{}
	plainURI := uriprod.Producer{Base64Encode: false}
	mixedURI := uriprod.Producer{Base64Encode: true}
	js := jsonprod.Producer{}

	r.Register(m, "mihomo", "clash", "clashmeta", "clash.meta", "meta", "stash")
	r.Register(sb, "singbox", "sing-box")
	r.Register(sg, "surge", "surfboard")
	r.Register(qx, "quanx", "quantumultx", "qx")
	r.Register(plainURI, "uri")
	r.Register(mixedURI, "mixed", "v2ray", "v2", "shadowrocket")
	r.Register(js, "json")

	return r
}

// Register binds a Producer to one or more case-insensitive target names.
func (r *Registry) Register(p Producer, aliases ...string) {
	for _, a := range aliases {
		r.producers[strings.ToLower(strings.TrimSpace(a))] = p
	}
}

// Get looks up a Producer by target name (case-insensitive).
func (r *Registry) Get(target string) (Producer, error) {
	norm := strings.ToLower(strings.TrimSpace(target))
	if p, ok := r.producers[norm]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("unsupported target %q", target)
}

// DetectTargetFromUA infers the target client format from an HTTP User-Agent header.
func DetectTargetFromUA(ua string) string {
	l := strings.ToLower(ua)
	switch {
	case strings.Contains(l, "sing-box"), strings.Contains(l, "sfa"),
		strings.Contains(l, "sfi"), strings.Contains(l, "sfm"), strings.Contains(l, "sft"):
		return "singbox"
	case strings.Contains(l, "clash"), strings.Contains(l, "mihomo"),
		strings.Contains(l, "stash"), strings.Contains(l, "verge"), strings.Contains(l, "flclash"):
		return "mihomo"
	case strings.Contains(l, "surge"), strings.Contains(l, "surfboard"):
		return "surge"
	case strings.Contains(l, "quantumult"), strings.Contains(l, "quanx"):
		return "quanx"
	case strings.Contains(l, "shadowrocket"), strings.Contains(l, "v2ray"),
		strings.Contains(l, "nekobox"), strings.Contains(l, "nekoray"):
		return "mixed"
	default:
		return "mixed"
	}
}
