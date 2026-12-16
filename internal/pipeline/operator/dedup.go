package operator

import (
	"context"
	"fmt"

	"super-sub/internal/model"
)

// DeduplicateMode controls how duplicate proxy names are handled.
type DeduplicateMode string

const (
	DedupRename DeduplicateMode = "rename"
	DedupDrop   DeduplicateMode = "drop"
)

// DeduplicateOperator ensures proxy names are unique.
type DeduplicateOperator struct {
	Mode DeduplicateMode
}

func (o DeduplicateOperator) Name() string { return "DeduplicateOperator" }

func (o DeduplicateOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	mode := o.Mode
	if mode == "" {
		mode = DedupRename
	}
	seen := make(map[string]int, len(proxies))
	out := make([]model.Proxy, 0, len(proxies))

	for _, p := range proxies {
		count := seen[p.Name]
		seen[p.Name] = count + 1
		if count == 0 {
			out = append(out, p)
			continue
		}
		if mode == DedupDrop {
			continue
		}
		c := p.Clone()
		candidate := fmt.Sprintf("%s %02d", c.Name, count+1)
		for seen[candidate] > 0 {
			count++
			candidate = fmt.Sprintf("%s %02d", c.Name, count+1)
		}
		seen[candidate] = 1
		c.Name = candidate
		out = append(out, c)
	}
	return out, nil
}
