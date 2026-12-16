package pipeline

import (
	"context"
	"fmt"
	"strings"

	"super-sub/internal/model"
	"super-sub/internal/pipeline/filter"
	"super-sub/internal/pipeline/operator"
)

// Processor transforms or filters a slice of proxies.
type Processor interface {
	Name() string
	Process(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error)
}

// Chain executes a sequence of Processors in order.
type Chain struct {
	Processors []Processor
}

// Run executes all processors in the chain sequentially.
func (c *Chain) Run(ctx context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	current := proxies
	var err error
	for _, p := range c.Processors {
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		current, err = p.Process(ctx, current)
		if err != nil {
			return nil, fmt.Errorf("processor %s: %w", p.Name(), err)
		}
	}
	return current, nil
}

// ConvertOptions represents standard stateless /sub pipeline parameters.
type ConvertOptions struct {
	RemoveUseless  bool
	Include        []string
	Exclude        []string
	IncludeTypes   []string
	ExcludeTypes   []string
	IncludeRegions []string
	ExcludeRegions []string
	Rename         []string
	Emoji          *bool
	AppendType     bool
	UDP            model.TriBool
	TFO            model.TriBool
	SkipCertVerify model.TriBool
	Sort           bool
	SortDesc       bool
	Dedup          bool
}

// BuildFromOptions constructs a standard processing Chain from ConvertOptions.
func BuildFromOptions(opts ConvertOptions) (*Chain, error) {
	var procs []Processor

	if opts.RemoveUseless {
		procs = append(procs, filter.UselessFilter{})
	}
	if len(opts.Include) > 0 {
		f, err := filter.NewRegexFilter(opts.Include, true)
		if err != nil {
			return nil, err
		}
		procs = append(procs, f)
	}
	if len(opts.Exclude) > 0 {
		f, err := filter.NewRegexFilter(opts.Exclude, false)
		if err != nil {
			return nil, err
		}
		procs = append(procs, f)
	}
	if len(opts.IncludeTypes) > 0 {
		procs = append(procs, filter.NewTypeFilter(opts.IncludeTypes, true))
	}
	if len(opts.ExcludeTypes) > 0 {
		procs = append(procs, filter.NewTypeFilter(opts.ExcludeTypes, false))
	}
	if len(opts.IncludeRegions) > 0 {
		procs = append(procs, &filter.RegionFilter{Regions: opts.IncludeRegions, Keep: true})
	}
	if len(opts.ExcludeRegions) > 0 {
		procs = append(procs, &filter.RegionFilter{Regions: opts.ExcludeRegions, Keep: false})
	}

	if opts.UDP != model.TriUnset || opts.TFO != model.TriUnset || opts.SkipCertVerify != model.TriUnset {
		procs = append(procs, operator.QuickSettingOperator{
			UDP:            opts.UDP,
			TFO:            opts.TFO,
			SkipCertVerify: opts.SkipCertVerify,
		})
	}

	if len(opts.Rename) > 0 {
		op, err := operator.ParseSubconverterRename(opts.Rename)
		if err != nil {
			return nil, err
		}
		procs = append(procs, op)
	}

	if opts.Emoji != nil {
		if *opts.Emoji {
			procs = append(procs, operator.FlagEmojiOperator{Add: true})
		} else {
			procs = append(procs, operator.FlagEmojiOperator{Remove: true})
		}
	}

	if opts.AppendType {
		procs = append(procs, operator.AppendTypeOperator{})
	}

	if opts.Sort {
		order := operator.SortAsc
		if opts.SortDesc {
			order = operator.SortDesc
		}
		procs = append(procs, operator.SortOperator{Order: order})
	}

	if opts.Dedup {
		procs = append(procs, operator.DeduplicateOperator{Mode: operator.DedupRename})
	}

	return &Chain{Processors: procs}, nil
}

// SplitPipesOrNewlines splits subconverter-style multi-value query strings.
func SplitPipesOrNewlines(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	var out []string
	for _, line := range strings.Split(s, "\n") {
		for _, part := range strings.Split(line, "|") {
			if t := strings.TrimSpace(part); t != "" {
				out = append(out, t)
			}
		}
	}
	return out
}
