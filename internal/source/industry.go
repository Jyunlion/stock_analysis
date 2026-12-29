package source

import (
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const IndustryKey = "industry/all"

var broadIndustries = []string{"電子工業", "化學生技醫療", "創新板股票"}

func IndustryItems(to market.Date) []Item {
	lastDayOfPreviousMonth := market.DateOf(to.Time().AddDate(0, 0, -to.Time().Day()))
	return []Item{{Key: IndustryKey, Settled: lastDayOfPreviousMonth, URL: finmindQuery("TaiwanStockInfo", "", 0, 0), Validate: func(body []byte) error {
		_, err := ParseIndustries(body)
		return err
	}}}
}

func ParseIndustries(body []byte) (map[string]string, error) {
	type row struct {
		Code     string `json:"stock_id"`
		Industry string `json:"industry_category"`
		Date     string `json:"date"`
	}
	rows, err := decodeFinMind[row](body)
	if err != nil {
		return nil, err
	}
	slices.SortStableFunc(rows, func(a, b row) int { return strings.Compare(a.Date, b.Date) })
	industries := map[string]string{}
	for _, item := range rows {
		known := industries[item.Code]
		if known == "" || !slices.Contains(broadIndustries, item.Industry) || slices.Contains(broadIndustries, known) {
			industries[item.Code] = item.Industry
		}
	}
	return industries, nil
}
