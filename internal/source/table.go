package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

var (
	ErrNoData       = errors.New("source has no data for this query")
	ErrIncomplete   = errors.New("交易所的資料還沒到齊")
	ErrNotPublished = errors.New("source has not published this date yet")
)

type table struct {
	Fields []string `json:"fields"`
	Data   [][]any  `json:"data"`
}

type response struct {
	table
	Stat   string  `json:"stat"`
	Status string  `json:"status"`
	Tables []table `json:"tables"`
}

func decodeTable(body []byte, requiredField string) (table, error) {
	var parsed response
	if err := json.Unmarshal(body, &parsed); err != nil {
		return table{}, fmt.Errorf("decode response: %w", err)
	}
	if strings.Contains(parsed.Stat, "沒有符合條件") {
		return table{}, ErrNoData
	}
	if strings.Contains(parsed.Stat, "大於可查詢最大日期") {
		return table{}, ErrNotPublished
	}
	if !strings.EqualFold(parsed.Stat+parsed.Status, "ok") {
		return table{}, fmt.Errorf("unexpected status %q", parsed.Stat+parsed.Status)
	}
	for _, candidate := range append(parsed.Tables, parsed.table) {
		if candidate.column(requiredField) >= 0 {
			return candidate, nil
		}
	}
	if len(parsed.Data) == 0 && len(parsed.Tables) == 0 {
		return table{}, ErrNoData
	}
	return table{}, fmt.Errorf("no table with field %q", requiredField)
}

func (t table) column(names ...string) int {
	for _, name := range names {
		for i, field := range t.Fields {
			if field == name {
				return i
			}
		}
	}
	return -1
}

func (t table) columns(names ...string) ([]int, error) {
	indexes := make([]int, len(names))
	for i, name := range names {
		if indexes[i] = t.column(strings.Split(name, "|")...); indexes[i] < 0 {
			return nil, fmt.Errorf("field %q missing from %v", name, t.Fields)
		}
	}
	return indexes, nil
}

func text(row []any, i int) string {
	if i >= len(row) || row[i] == nil {
		return ""
	}
	if value, ok := row[i].(float64); ok {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}
	return strings.TrimSpace(fmt.Sprint(row[i]))
}

func number(raw string) (float64, error) {
	clean := strings.ReplaceAll(strings.TrimSpace(raw), ",", "")
	if clean == "" || strings.Trim(clean, "-") == "" {
		return 0, nil
	}
	return strconv.ParseFloat(clean, 64)
}

func rocDate(raw string) (market.Date, error) {
	normalized := strings.NewReplacer("年", "/", "月", "/", "日", "").Replace(raw)
	parts := strings.Split(normalized, "/")
	if len(parts) != 3 {
		return 0, fmt.Errorf("invalid ROC date %q", raw)
	}
	var values [3]int
	for i, part := range parts {
		value, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return 0, fmt.Errorf("invalid ROC date %q: %w", raw, err)
		}
		values[i] = value
	}
	return market.Date((values[0]+1911)*10000 + values[1]*100 + values[2]), nil
}
