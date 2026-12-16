package operator

import (
	"context"
	"regexp"
	"sort"
	"strings"

	"super-sub/internal/model"
)

// SortOrder defines how proxies are sorted.
type SortOrder string

const (
	SortAsc  SortOrder = "asc"
	SortDesc SortOrder = "desc"
)

// SortOperator sorts proxies by name (asc/desc) or by regex priority list.
type SortOperator struct {
	Order           SortOrder
	PriorityRegexes []*regexp.Regexp
}

func (o SortOperator) Name() string { return "SortOperator" }

func (o SortOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	out := make([]model.Proxy, len(proxies))
	copy(out, proxies)

	if len(o.PriorityRegexes) > 0 {
		rank := func(name string) int {
			for idx, re := range o.PriorityRegexes {
				if re.MatchString(name) {
					return idx
				}
			}
			return len(o.PriorityRegexes)
		}
		sort.SliceStable(out, func(i, j int) bool {
			ri, rj := rank(out[i].Name), rank(out[j].Name)
			if ri != rj {
				return ri < rj
			}
			return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
		})
		return out, nil
	}

	sort.SliceStable(out, func(i, j int) bool {
		a := strings.ToLower(out[i].Name)
		b := strings.ToLower(out[j].Name)
		if o.Order == SortDesc {
			return a > b
		}
		return a < b
	})
	return out, nil
}
