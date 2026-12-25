package source

import "github.com/jyunlion/stock_analysis/internal/market"

const sharesPerLot = 1000

func MarginKey(code string) string { return "margin/" + code }

func MarginItems(codes []string, from, to market.Date) []Item {
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key:      MarginKey(code),
			URL:      finmindQuery("TaiwanStockMarginPurchaseShortSale", code, from, to),
			Validate: checkRows(ParseMargins),
		})
	}
	return items
}

func ParseMargins(body []byte) ([]market.Margin, error) {
	rows, err := decodeFinMind[struct {
		Date  string  `json:"date"`
		Long  float64 `json:"MarginPurchaseTodayBalance"`
		Limit float64 `json:"MarginPurchaseLimit"`
		Short float64 `json:"ShortSaleTodayBalance"`
	}](body)
	if err != nil {
		return nil, err
	}
	margins := make([]market.Margin, 0, len(rows))
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		margins = append(margins, market.Margin{
			Date: date, Long: row.Long * sharesPerLot, Short: row.Short * sharesPerLot, Limit: row.Limit * sharesPerLot,
		})
	}
	return margins, nil
}

func MarginDays(days []market.Date) []market.Date {
	var chosen []market.Date
	for i := 1; i+1 < len(days); i++ {
		if !days[i].SameWeek(days[i+1]) {
			chosen = append(chosen, days[i-1])
		}
	}
	return chosen
}
