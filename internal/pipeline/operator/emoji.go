package operator

import (
	"context"
	"regexp"
	"strings"

	"super-sub/internal/model"
)

type flagRule struct {
	Emoji   string
	Pattern *regexp.Regexp
}

var defaultFlagRules = []flagRule{
	{"🇭🇰", regexp.MustCompile(`(?i)(香港|HK|Hong\s?Kong)`)},
	{"🇹🇼", regexp.MustCompile(`(?i)(台湾|台灣|TW|Taiwan|台北|新北|高雄)`)},
	{"🇯🇵", regexp.MustCompile(`(?i)(日本|JP|Japan|东京|大阪|埼玉|名古屋)`)},
	{"🇸🇬", regexp.MustCompile(`(?i)(新加坡|狮城|SG|Singapore)`)},
	{"🇺🇸", regexp.MustCompile(`(?i)(美国|美國|US|USA|United\s?States|洛杉矶|硅谷|圣何塞|纽约|西雅图|芝加哥|达拉斯)`)},
	{"🇰🇷", regexp.MustCompile(`(?i)(韩国|韓國|KR|Korea|首尔|春川)`)},
	{"🇬🇧", regexp.MustCompile(`(?i)(英国|英國|UK|GB|Britain|London|伦敦|曼彻斯特)`)},
	{"🇩🇪", regexp.MustCompile(`(?i)(德国|德國|DE|Germany|法兰克福|柏林)`)},
	{"🇫🇷", regexp.MustCompile(`(?i)(法国|法國|FR|France|巴黎)`)},
	{"🇨🇦", regexp.MustCompile(`(?i)(加拿大|CA|Canada|多伦多|温哥华|蒙特利尔)`)},
	{"🇦🇺", regexp.MustCompile(`(?i)(澳大利亚|澳洲|AU|Australia|悉尼|墨尔本)`)},
	{"🇷🇺", regexp.MustCompile(`(?i)(俄罗斯|俄羅斯|RU|Russia|莫斯科|圣彼得堡)`)},
	{"🇮🇳", regexp.MustCompile(`(?i)(印度|IN|India|孟买|新德里)`)},
	{"🇳🇱", regexp.MustCompile(`(?i)(荷兰|荷蘭|NL|Netherlands|阿姆斯特丹)`)},
	{"🇹🇷", regexp.MustCompile(`(?i)(土耳其|TR|Turkey|伊斯坦布尔)`)},
	{"🇦🇷", regexp.MustCompile(`(?i)(阿根廷|AR|Argentina|布宜诺斯艾利斯)`)},
	{"🇧🇷", regexp.MustCompile(`(?i)(巴西|BR|Brazil|圣保罗)`)},
	{"🇹🇭", regexp.MustCompile(`(?i)(泰国|泰國|TH|Thailand|曼谷)`)},
	{"🇻🇳", regexp.MustCompile(`(?i)(越南|VN|Vietnam|胡志明|河内)`)},
	{"🇲🇾", regexp.MustCompile(`(?i)(马来西亚|馬來西亞|MY|Malaysia|吉隆坡)`)},
	{"🇵🇭", regexp.MustCompile(`(?i)(菲律宾|菲律賓|PH|Philippines|马尼拉)`)},
	{"🇮🇩", regexp.MustCompile(`(?i)(印尼|印度尼西亚|ID|Indonesia|雅加达)`)},
}

// Matches Unicode regional indicator flag pairs (e.g. 🇭🇰, 🇺🇸).
var leadingFlagRegex = regexp.MustCompile(`^(?:[\x{1F1E6}-\x{1F1FF}]{2}\s*)+`)

// FlagEmojiOperator adds or strips country flag emojis on node names.
type FlagEmojiOperator struct {
	Add    bool
	Remove bool
}

func (o FlagEmojiOperator) Name() string { return "FlagEmojiOperator" }

func (o FlagEmojiOperator) Process(_ context.Context, proxies []model.Proxy) ([]model.Proxy, error) {
	if !o.Add && !o.Remove {
		return proxies, nil
	}
	out := make([]model.Proxy, len(proxies))
	for i, p := range proxies {
		c := p.Clone()
		if o.Remove || o.Add {
			c.Name = strings.TrimSpace(leadingFlagRegex.ReplaceAllString(c.Name, ""))
		}
		if o.Add {
			for _, rule := range defaultFlagRules {
				if rule.Pattern.MatchString(c.Name) {
					c.Name = rule.Emoji + " " + c.Name
					break
				}
			}
		}
		out[i] = c
	}
	return out, nil
}
