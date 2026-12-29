package source

import (
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func RecentKey(kind OTCKind, code string, to market.Date) string {
	return "recent-" + strings.TrimPrefix(string(kind), "otc-") + "/" + to.Compact() + "-" + code
}

func RecentItems(kind OTCKind, codes []string, from, to market.Date) []Item {
	items := OTCItems(kind, codes, from, to)
	for i, code := range codes {
		items[i].Key = RecentKey(kind, code, to)
	}
	return items
}
