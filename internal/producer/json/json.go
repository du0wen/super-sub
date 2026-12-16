package json

import (
	"encoding/json"

	"super-sub/internal/model"
	"super-sub/internal/producer/opts"
)

// Producer outputs the canonical Proxy IR slice as pretty-printed JSON.
type Producer struct{}

func (Producer) Name() string        { return "json" }
func (Producer) ContentType() string { return "application/json; charset=utf-8" }
func (Producer) Supports(model.ProxyType) bool {
	return true
}

func (Producer) Produce(proxies []model.Proxy, _ opts.ProduceOptions) ([]byte, error) {
	return json.MarshalIndent(proxies, "", "  ")
}
