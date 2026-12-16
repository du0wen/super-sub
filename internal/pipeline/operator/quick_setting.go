package operator

import (
	"context"

	"super-sub/internal/model"
)

// QuickSettingOperator applies global boolean overrides (UDP, TFO, SkipCertVerify).
type QuickSettingOperator struct {
	UDP            model.TriBool
	TFO            model.TriBool
	SkipCertVerify model.TriBool
}

func (o QuickSettingOperator) Name() string { return "QuickSettingOperator" }

func (o QuickSettingOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if o.UDP == model.TriUnset && o.TFO == model.TriUnset && o.SkipCertVerify == model.TriUnset {
		return proxies, nil
	}
	out := make([]model.Proxy, len(proxies))
	for i, p := range proxies {
		c := p.Clone()
		if o.UDP != model.TriUnset {
			c.UDP = o.UDP
		}
		if o.TFO != model.TriUnset {
			c.TFO = o.TFO
		}
		if o.SkipCertVerify != model.TriUnset && c.TLS != nil {
			c.TLS.SkipCertVerify = o.SkipCertVerify
		}
		out[i] = c
	}
	return out, nil
}
