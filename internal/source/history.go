package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const historyURL = "https://api.finmindtrade.com/api/v4/data"

const HistoryInterval = 12 * time.Second

type HistoryBar struct {
	Date market.Date
	market.Bar
}

type historyResponse struct {
	Status  int    `json:"status"`
	Message string `json:"msg"`
	Data    []struct {
		Date     string  `json:"date"`
		Code     string  `json:"stock_id"`
		Turnover float64 `json:"Trading_money"`
		Open     float64 `json:"open"`
		High     float64 `json:"max"`
		Low      float64 `json:"min"`
		Close    float64 `json:"close"`
	} `json:"data"`
}

func HistoryKey(code string) string { return "history/" + code }

func HistoryItems(codes []string, from, to market.Date) []Item {
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key: HistoryKey(code),
			URL: fmt.Sprintf("%s?dataset=TaiwanStockPrice&data_id=%s&start_date=%s&end_date=%s", historyURL, code, from, to),
			Validate: func(body []byte) error {
				_, err := ParseHistory(body, code)
				return ignoreNoData(err)
			},
		})
	}
	return items
}

func ParseHistory(body []byte, code string) ([]HistoryBar, error) {
	var parsed historyResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode history: %w", err)
	}
	if parsed.Status != 200 {
		return nil, fmt.Errorf("unexpected history status %d: %s", parsed.Status, parsed.Message)
	}
	if parsed.Data == nil {
		return nil, errors.New("history has no data field")
	}
	if len(parsed.Data) == 0 {
		return nil, ErrNoData
	}
	bars := make([]HistoryBar, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		if row.Code != code {
			return nil, fmt.Errorf("history of %s contains %s", code, row.Code)
		}
		date, err := strconv.Atoi(strings.ReplaceAll(row.Date, "-", ""))
		if err != nil {
			return nil, fmt.Errorf("invalid history date %q: %w", row.Date, err)
		}
		bars = append(bars, HistoryBar{market.Date(date), market.Bar{
			Open: row.Open, High: row.High, Low: row.Low, Close: row.Close, Turnover: row.Turnover,
		}})
	}
	return bars, nil
}
