package filter

import (
	"context"
	"regexp"
	"strings"

	"super-sub/internal/model"
)

var regionRegexes = map[string]*regexp.Regexp{
	"HK": regexp.MustCompile(`(?i)(香港|HK|Hong\s?Kong|🇭🇰)`),
	"TW": regexp.MustCompile(`(?i)(台湾|台灣|TW|Taiwan|台北|🇹🇼)`),
	"JP": regexp.MustCompile(`(?i)(日本|JP|Japan|东京|大阪|🇯🇵)`),
	"SG": regexp.MustCompile(`(?i)(新加坡|狮城|SG|Singapore|🇸🇬)`),
	"US": regexp.MustCompile(`(?i)(美国|美國|US|USA|United\s?States|洛杉矶|硅谷|纽约|🇺🇸)`),
	"KR": regexp.MustCompile(`(?i)(韩国|韓國|KR|Korea|首尔|🇰🇷)`),
	"UK": regexp.MustCompile(`(?i)(英国|英國|UK|GB|Britain|London|伦敦|🇬🇧)`),
	"DE": regexp.MustCompile(`(?i)(德国|德國|DE|Germany|法兰克福|🇩🇪)`),
	"FR": regexp.MustCompile(`(?i)(法国|法國|FR|France|巴黎|🇫🇷)`),
	"CA": regexp.MustCompile(`(?i)(加拿大|CA|Canada|多伦多|温哥华|🇨🇦)`),
	"AU": regexp.MustCompile(`(?i)(澳大利亚|澳洲|AU|Australia|悉尼|🇦🇺)`),
	"RU": regexp.MustCompile(`(?i)(俄罗斯|俄羅斯|RU|Russia|莫斯科|🇷🇺)`),
	"IN": regexp.MustCompile(`(?i)(印度|IN|India|孟买|🇮🇳)`),
	"NL": regexp.MustCompile(`(?i)(荷兰|荷蘭|NL|Netherlands|阿姆斯特丹|🇳🇱)`),
	"TR": regexp.MustCompile(`(?i)(土耳其|TR|Turkey|🇹🇷)`),
	"AR": regexp.MustCompile(`(?i)(阿根廷|AR|Argentina|🇦🇷)`),
}

// RegionFilter keeps or discards proxies matching specified region codes (e.g. HK, JP, US).
type RegionFilter struct {
	Regions []string
	Keep    bool
}

func (f *RegionFilter) Name() string { return "RegionFilter" }

func (f *RegionFilter) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if len(f.Regions) == 0 {
		return proxies, nil
	}
	var res []*regexp.Regexp
	for _, r := range f.Regions {
		if re, ok := regionRegexes[strings.ToUpper(strings.TrimSpace(r))]; ok {
			res = append(res, re)
		}
	}
	if len(res) == 0 {
		return proxies, nil
	}
	out := make([]model.Proxy, 0, len(proxies))
	for _, p := range proxies {
		matched := false
		for _, re := range res {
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
