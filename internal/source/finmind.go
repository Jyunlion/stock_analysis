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

const (
	finmindURL         = "https://api.finmindtrade.com/api/v4/data"
	anonymousInterval  = 12 * time.Second
	registeredInterval = 6 * time.Second
)

func NewFinMindClient(dir string, interval time.Duration, token string) *Client {
	fastest := anonymousInterval
	if token != "" {
		fastest = registeredInterval
	}
	client := NewClient(dir, max(interval, fastest))
	client.token = token
	return client
}

type finmindResponse[T any] struct {
	Status  int    `json:"status"`
	Message string `json:"msg"`
	Data    []T    `json:"data"`
}

func decodeFinMind[T any](body []byte) ([]T, error) {
	var parsed finmindResponse[T]
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("decode finmind response: %w", err)
	}
	if parsed.Status != 200 {
		return nil, fmt.Errorf("unexpected finmind status %d: %s", parsed.Status, parsed.Message)
	}
	if parsed.Data == nil {
		return nil, errors.New("finmind response has no data field")
	}
	if len(parsed.Data) == 0 {
		return nil, ErrNoData
	}
	return parsed.Data, nil
}

func finmindQuery(dataset, code string, from, to market.Date) string {
	query := finmindURL + "?dataset=" + dataset
	if code != "" {
		query += "&data_id=" + code
	}
	if from != 0 {
		query += fmt.Sprintf("&start_date=%s&end_date=%s", from, to)
	}
	return query
}

func finmindDate(text string) (market.Date, error) {
	date, err := strconv.Atoi(strings.ReplaceAll(text, "-", ""))
	if err != nil || len(text) != len("2006-01-02") {
		return 0, fmt.Errorf("invalid finmind date %q", text)
	}
	return market.Date(date), nil
}
