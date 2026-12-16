package operator

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"super-sub/internal/model"
)

// RenameRule defines a single regex replacement pair.
type RenameRule struct {
	Pattern     *regexp.Regexp
	Replacement string
}

// RegexRenameOperator renames proxy nodes using ordered regex rules.
type RegexRenameOperator struct {
	Rules []RenameRule
}

// ParseSubconverterRename parses subconverter-style `old@new` expressions (separated by newline or `\n`).
func ParseSubconverterRename(exprs []string) (*RegexRenameOperator, error) {
	var rules []RenameRule
	for _, raw := range exprs {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		oldPat, newStr, ok := strings.Cut(raw, "@")
		if !ok {
			oldPat = raw
			newStr = ""
		}
		re, err := regexp.Compile(oldPat)
		if err != nil {
			return nil, fmt.Errorf("invalid rename regex %q: %w", oldPat, err)
		}
		rules = append(rules, RenameRule{Pattern: re, Replacement: newStr})
	}
	return &RegexRenameOperator{Rules: rules}, nil
}

func (o *RegexRenameOperator) Name() string { return "RegexRenameOperator" }

func (o *RegexRenameOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if len(o.Rules) == 0 {
		return proxies, nil
	}
	out := make([]model.Proxy, len(proxies))
	for i, p := range proxies {
		c := p.Clone()
		for _, r := range o.Rules {
			c.Name = r.Pattern.ReplaceAllString(c.Name, r.Replacement)
		}
		c.Name = strings.TrimSpace(c.Name)
		out[i] = c
	}
	return out, nil
}

// RegexDeleteOperator removes substrings matching any of the given regexes from node names.
type RegexDeleteOperator struct {
	Patterns []*regexp.Regexp
}

func NewRegexDeleteOperator(patterns []string) (*RegexDeleteOperator, error) {
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, pat := range patterns {
		if pat == "" {
			continue
		}
		re, err := regexp.Compile(pat)
		if err != nil {
			return nil, fmt.Errorf("invalid delete regex %q: %w", pat, err)
		}
		compiled = append(compiled, re)
	}
	return &RegexDeleteOperator{Patterns: compiled}, nil
}

func (o *RegexDeleteOperator) Name() string { return "RegexDeleteOperator" }

func (o *RegexDeleteOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if len(o.Patterns) == 0 {
		return proxies, nil
	}
	out := make([]model.Proxy, len(proxies))
	for i, p := range proxies {
		c := p.Clone()
		for _, re := range o.Patterns {
			c.Name = re.ReplaceAllString(c.Name, "")
		}
		c.Name = strings.TrimSpace(c.Name)
		out[i] = c
	}
	return out, nil
}
