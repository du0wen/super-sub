package operator

import (
	"context"
	"fmt"
	"strings"

	"super-sub/internal/model"
)

// AppendTypeOperator prepends the protocol tag (e.g. "[SS] ", "[VLESS] ") to node names.
type AppendTypeOperator struct{}

func (AppendTypeOperator) Name() string { return "AppendTypeOperator" }

func (AppendTypeOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	out := make([]model.Proxy, len(proxies))
	for i, p := range proxies {
		c := p.Clone()
		tag := fmt.Sprintf("[%s]", strings.ToUpper(string(c.Type)))
		if !strings.HasPrefix(c.Name, tag) {
			c.Name = tag + " " + c.Name
		}
		out[i] = c
	}
	return out, nil
}
