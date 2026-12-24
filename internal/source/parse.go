package source

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"golang.org/x/text/encoding/traditionalchinese"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type Quote struct {
	Code, Name string
	Bar        market.Bar
}

type Issued struct {
	Code   string
	Shares float64
}

const (
	marginBalanceField = "今日餘額"
	marginLongColumn   = 6
	marginLimitColumn  = 7
	marginShortColumn  = 12
	sharesPerLot       = 1000
)

type InstitutionalFlow struct {
	Code string
	market.Flow
}

type CorporateAction struct {
	Code string
	market.Action
}

type Delisting struct {
	Code, Name string
	Date       market.Date
}

type RevenueRow struct {
	Code    string
	Amount  float64
	YearAgo float64
}

func ParseCalendar(body []byte) ([]market.Date, error) {
	parsed, err := decodeTable(body, "日期")
	if err != nil {
		return nil, err
	}
	days := make([]market.Date, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		day, err := rocDate(text(row, 0))
		if err != nil {
			return nil, err
		}
		days = append(days, day)
	}
	return days, nil
}

func ParseQuotes(body []byte) ([]Quote, error) {
	parsed, err := decodeTable(body, "收盤價")
	if err != nil {
		return nil, err
	}
	at, err := parsed.columns("證券代號", "證券名稱", "開盤價", "最高價", "最低價", "收盤價", "成交金額")
	if err != nil {
		return nil, err
	}
	quotes := make([]Quote, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		values, err := numbers(row, at[2:])
		if err != nil {
			return nil, err
		}
		quotes = append(quotes, Quote{text(row, at[0]), text(row, at[1]), market.Bar{
			Open: values[0], High: values[1], Low: values[2], Close: values[3], Turnover: values[4],
		}})
	}
	return quotes, nil
}

func ParseIssued(body []byte) ([]Issued, error) {
	parsed, err := decodeTable(body, "發行股數")
	if err != nil {
		return nil, err
	}
	at, err := parsed.columns("證券代號", "發行股數")
	if err != nil {
		return nil, err
	}
	issued := make([]Issued, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		values, err := numbers(row, at[1:])
		if err != nil {
			return nil, err
		}
		issued = append(issued, Issued{text(row, at[0]), values[0]})
	}
	return issued, nil
}

func ParseFlows(body []byte, date market.Date) ([]InstitutionalFlow, error) {
	parsed, err := decodeTable(body, "投信買賣超股數")
	if err != nil {
		return nil, err
	}
	at, err := parsed.columns("證券代號", "外資買賣超股數|外陸資買賣超股數(不含外資自營商)", "投信買賣超股數", "自營商買賣超股數")
	if err != nil {
		return nil, err
	}
	flows := make([]InstitutionalFlow, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		values, err := numbers(row, at[1:])
		if err != nil {
			return nil, err
		}
		flows = append(flows, InstitutionalFlow{text(row, at[0]), market.Flow{
			Date: date, Foreign: values[0], Trust: values[1], Dealer: values[2],
		}})
	}
	return flows, nil
}

type MarginBalance struct {
	Code string
	market.Margin
}

func ParseMargins(body []byte, date market.Date) ([]MarginBalance, error) {
	parsed, err := decodeTable(body, marginBalanceField)
	if err != nil {
		return nil, err
	}
	if len(parsed.Fields) <= marginShortColumn || parsed.Fields[marginLongColumn] != marginBalanceField || parsed.Fields[marginShortColumn] != marginBalanceField {
		return nil, fmt.Errorf("unexpected margin fields %v", parsed.Fields)
	}
	balances := make([]MarginBalance, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		code := text(row, 0)
		if code == "" {
			continue
		}
		values, err := numbers(row, []int{marginLongColumn, marginShortColumn, marginLimitColumn})
		if err != nil {
			return nil, err
		}
		balances = append(balances, MarginBalance{code, market.Margin{
			Date: date, Long: values[0] * sharesPerLot, Short: values[1] * sharesPerLot, Limit: values[2] * sharesPerLot,
		}})
	}
	return balances, nil
}

func ParseActions(body []byte) ([]CorporateAction, error) {
	parsed, err := decodeTable(body, "開盤競價基準")
	if err != nil {
		return nil, err
	}
	at, err := parsed.columns("資料日期|恢復買賣日期", "股票代號|ETF代號", "除權息前收盤價|停止買賣前收盤價格", "減除股利參考價|恢復買賣參考價")
	if err != nil {
		return nil, err
	}
	actions := make([]CorporateAction, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		date, err := rocDate(text(row, at[0]))
		if err != nil {
			return nil, err
		}
		values, err := numbers(row, at[2:])
		if err != nil {
			return nil, err
		}
		if values[0] <= 0 || values[1] <= 0 {
			return nil, fmt.Errorf("%s on %s has no reference price", text(row, at[1]), date)
		}
		actions = append(actions, CorporateAction{text(row, at[1]), market.Action{Date: date, PrevClose: values[0], Reference: values[1]}})
	}
	return actions, nil
}

func ParseDelistings(body []byte) ([]Delisting, error) {
	parsed, err := decodeTable(body, "終止上市日期")
	if err != nil {
		return nil, err
	}
	at, err := parsed.columns("終止上市日期", "公司名稱", "上市編號")
	if err != nil {
		return nil, err
	}
	delistings := make([]Delisting, 0, len(parsed.Data))
	for _, row := range parsed.Data {
		date, err := rocDate(text(row, at[0]))
		if err != nil {
			return nil, err
		}
		delistings = append(delistings, Delisting{text(row, at[2]), text(row, at[1]), date})
	}
	return delistings, nil
}

var foreignRevenueRow = regexp.MustCompile(`(?i)<td align=center>\s*(\d{4})\s*</td>\s*<td align=left>[^<]*</td>\s*<td nowrap>\s*(-?[\d,]*)\s*</td>\s*<td nowrap>\s*-?[\d,]*\s*</td>\s*<td nowrap>\s*(-?[\d,]*)\s*</td>`)

func ParseForeignRevenues(body []byte) ([]RevenueRow, error) {
	if !bytes.Contains(bytes.ToLower(body), []byte("</html>")) || bytes.Contains(body, []byte("SECURITY REASONS")) {
		return nil, fmt.Errorf("incomplete revenue page of %d bytes", len(body))
	}
	decoded, err := traditionalchinese.Big5.NewDecoder().Bytes(body)
	if err != nil {
		return nil, fmt.Errorf("decode big5: %w", err)
	}
	if !strings.Contains(string(decoded), "營業收入") {
		return nil, fmt.Errorf("revenue table missing from page of %d bytes", len(body))
	}
	var rows []RevenueRow
	for _, match := range foreignRevenueRow.FindAllSubmatch(decoded, -1) {
		amount, err := number(string(match[2]))
		if err != nil {
			return nil, err
		}
		yearAgo, err := number(string(match[3]))
		if err != nil {
			return nil, err
		}
		rows = append(rows, RevenueRow{string(match[1]), amount * 1000, yearAgo * 1000})
	}
	return rows, nil
}

func numbers(row []any, columns []int) ([]float64, error) {
	values := make([]float64, len(columns))
	for i, column := range columns {
		value, err := number(text(row, column))
		if err != nil {
			return nil, fmt.Errorf("parse row %v: %w", row, err)
		}
		values[i] = value
	}
	return values, nil
}
