package filter

import (
	"context"
	"regexp"

	"super-sub/internal/model"
)

var uselessPattern = regexp.MustCompile(`(?i)(剩余流量|过期时间|到期时间|距离下次|套餐到期|官网|网址|更新订阅|重置流量|测试节点|官方|频道|客服|群|expire|traffic|reset|website)`)

// UselessFilter removes informational/advertisement nodes (e.g. traffic/expiry notices).
type UselessFilter struct{}

func (UselessFilter) Name() string { return "UselessFilter" }

func (UselessFilter) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	out := make([]model.Proxy, 0, len(proxies))
	for _, p := range proxies {
		if uselessPattern.MatchString(p.Name) {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}
