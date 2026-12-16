package filter

import (
	"context"
	"fmt"
	"regexp"

	"super-sub/internal/model"
)

// RegexFilter keeps or discards proxies whose names match any of the given regular expressions.
type RegexFilter struct {
	Patterns []*regexp.Regexp
	Keep     bool // true = keep matching (include), false = discard matching (exclude)
}

// NewRegexFilter compiles patterns into a RegexFilter.
func NewRegexFilter(patterns []string, keep bool) (*RegexFilter, error) {
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, pat := range patterns {
		if pat == "" {
			continue
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return nil, fmt.Errorf("invalid regex %q: %w", pat, err)
		}
		compiled = append(compiled, re)
	}
	return &RegexFilter{Patterns: compiled, Keep: keep}, nil
}

func (f *RegexFilter) Name() string {
	if f.Keep {
		return "RegexIncludeFilter"
	}
	return "RegexExcludeFilter"
}

func (f *RegexFilter) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if len(f.Patterns) == 0 {
		return proxies, nil
	}
	out := make([]model.Proxy, 0, len(proxies))
	for _, p := range proxies {
		matched := false
		for _, re := range f.Patterns {
			if re.MatchString(p.Name) {
				matched = true
				break
			}
		}
		if (f.Keep && matched) || (!f.Keep && !matched) {
			out = append(out, p)
		}
	}
	return out, nil
}
