package source

import (
	"fmt"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type HistoryBar struct {
	Date   market.Date
	Change float64
	market.Bar
}

func HistoryKey(code string) string { return "history/" + code }

func HistorySharesKey(code string) string { return "history-shares/" + code }

func HistorySharesItems(codes []string, from, to market.Date) []Item {
	return shareItems(HistorySharesKey, codes, from, to)
}

func HistoryItems(codes []string, from, to market.Date) []Item {
	return priceItems(HistoryKey, codes, from, to)
}

func priceItems(key func(string) string, codes []string, from, to market.Date) []Item {
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key: key(code),
			URL: finmindQuery("TaiwanStockPrice", code, from, to),
			Validate: func(body []byte) error {
				_, err := ParseHistory(body, code)
				return ignoreNoData(err)
			},
		})
	}
	return items
}

func shareItems(key func(string) string, codes []string, from, to market.Date) []Item {
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key:      key(code),
			URL:      finmindQuery("TaiwanStockShareholding", code, from, to),
			Validate: checkRows(ParseShareHistory),
		})
	}
	return items
}

func ParseHistory(body []byte, code string) ([]HistoryBar, error) {
	rows, err := decodeFinMind[struct {
		Date     string  `json:"date"`
		Code     string  `json:"stock_id"`
		Turnover float64 `json:"Trading_money"`
		Open     float64 `json:"open"`
		High     float64 `json:"max"`
		Low      float64 `json:"min"`
		Close    float64 `json:"close"`
		Change   float64 `json:"spread"`
	}](body)
	if err != nil {
		return nil, err
	}
	bars := make([]HistoryBar, 0, len(rows))
	for _, row := range rows {
		if row.Code != code {
			return nil, fmt.Errorf("history of %s contains %s", code, row.Code)
		}
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		bars = append(bars, HistoryBar{date, row.Change, market.Bar{
			Open: row.Open, High: row.High, Low: row.Low, Close: row.Close, Turnover: row.Turnover,
		}})
	}
	return bars, nil
}
