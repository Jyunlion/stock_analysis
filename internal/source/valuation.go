package source

import "github.com/jyunlion/stock_analysis/internal/market"

type PriceRatios struct {
	Date                         market.Date
	PriceToEarnings, PriceToBook float64
}

func ValuationKey(code string) string { return "valuation/" + code }

func ValuationItems(codes []string, from, to market.Date) []Item {
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key:      ValuationKey(code),
			URL:      finmindQuery("TaiwanStockPER", code, from, to),
			Validate: checkRows(ParsePriceRatios),
		})
	}
	return items
}

func ParsePriceRatios(body []byte) ([]PriceRatios, error) {
	rows, err := decodeFinMind[struct {
		Date string  `json:"date"`
		PER  float64 `json:"PER"`
		PBR  float64 `json:"PBR"`
	}](body)
	if err != nil {
		return nil, err
	}
	ratios := make([]PriceRatios, 0, len(rows))
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		ratios = append(ratios, PriceRatios{Date: date, PriceToEarnings: row.PER, PriceToBook: row.PBR})
	}
	return ratios, nil
}
