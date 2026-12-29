package source

import (
	"cmp"
	"fmt"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	OTCListedKey   = "otc-listed/all"
	OTCDelistedKey = "otc-delisted/all"
	OTCSplitKey    = "otc-split/all"
	OTCParValueKey = "otc-parvalue/all"
)

const FirstOTCReductionDay market.Date = 20130116

type OTCKind string

const (
	OTCPrice     OTCKind = "otc-price"
	OTCShares    OTCKind = "otc-shares"
	OTCDividend  OTCKind = "otc-dividend"
	OTCReduction OTCKind = "otc-reduction"
	OTCFlow      OTCKind = "otc-flow"
	OTCRevenue   OTCKind = "otc-revenue"
)

func (kind OTCKind) Key(code string) string { return string(kind) + "/" + code }

type otcSource struct {
	dataset string
	check   func([]byte) error
}

var otcSources = map[OTCKind]otcSource{
	OTCShares:    {"TaiwanStockShareholding", checkRows(ParseShareHistory)},
	OTCDividend:  {"TaiwanStockDividendResult", checkRows(ParseDividendHistory)},
	OTCReduction: {"TaiwanStockCapitalReductionReferencePrice", checkRows(ParseReductionHistory)},
	OTCFlow:      {"TaiwanStockInstitutionalInvestorsBuySell", checkRows(ParseFlowHistory)},
	OTCRevenue:   {"TaiwanStockMonthRevenue", checkRows(ParseRevenueHistory)},
}

func checkRows[T any](parse func([]byte) (T, error)) func([]byte) error {
	return func(body []byte) error {
		_, err := parse(body)
		return ignoreNoData(err)
	}
}

func OTCItems(kind OTCKind, codes []string, from, to market.Date) []Item {
	if kind == OTCPrice {
		return priceItems(kind.Key, codes, from, to)
	}
	items := make([]Item, 0, len(codes))
	for _, code := range codes {
		items = append(items, Item{
			Key:      kind.Key(code),
			URL:      finmindQuery(otcSources[kind].dataset, code, from, to),
			Validate: otcSources[kind].check,
		})
	}
	return items
}

func OTCReferenceItems(from, to market.Date) []Item {
	return []Item{
		{Key: OTCListedKey, URL: finmindQuery("TaiwanStockInfo", "", 0, 0), Validate: checkRows(ParseMarkets)},
		{Key: OTCDelistedKey, URL: finmindQuery("TaiwanStockDelisting", "", 0, 0), Validate: checkRows(ParseDelistingHistory)},
		{Key: OTCSplitKey, URL: finmindQuery("TaiwanStockSplitPrice", "", from, to), Validate: checkRows(ParseSplitHistory)},
		{Key: OTCParValueKey, URL: finmindQuery("TaiwanStockParValueChange", "", from, to), Validate: checkRows(ParseParValueHistory)},
	}
}

type MarketListing struct {
	Code   string `json:"stock_id"`
	Name   string `json:"stock_name"`
	Market string `json:"type"`
}

func (l MarketListing) IsOTC() bool { return l.Market == "tpex" }

func ParseMarkets(body []byte) ([]MarketListing, error) { return decodeFinMind[MarketListing](body) }

func ParseDelistingHistory(body []byte) ([]Delisting, error) {
	rows, err := decodeFinMind[struct {
		Date string `json:"date"`
		Code string `json:"stock_id"`
		Name string `json:"stock_name"`
	}](body)
	if err != nil {
		return nil, err
	}
	delistings := make([]Delisting, 0, len(rows))
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		delistings = append(delistings, Delisting{row.Code, row.Name, date})
	}
	return delistings, nil
}

func ParseShareHistory(body []byte) ([]market.ShareCount, error) {
	rows, err := decodeFinMind[struct {
		Date   string  `json:"date"`
		Issued float64 `json:"NumberOfSharesIssued"`
	}](body)
	if err != nil {
		return nil, err
	}
	counts := make([]market.ShareCount, 0, len(rows))
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		counts = append(counts, market.ShareCount{Date: date, Issued: row.Issued})
	}
	return counts, nil
}

func ParseDividendHistory(body []byte) ([]CorporateAction, error) {
	rows, err := decodeFinMind[struct {
		Date    string  `json:"date"`
		Code    string  `json:"stock_id"`
		Before  float64 `json:"before_price"`
		After   float64 `json:"after_price"`
		Opening float64 `json:"reference_price"`
	}](body)
	if err != nil {
		return nil, err
	}
	actions := make([]CorporateAction, 0, len(rows))
	for _, row := range rows {
		if actions, err = appendAction(actions, row.Code, row.Date, row.Before, cmp.Or(row.Opening, row.After)); err != nil {
			return nil, err
		}
	}
	return actions, nil
}

func ParseReductionHistory(body []byte) ([]CorporateAction, error) {
	rows, err := decodeFinMind[struct {
		Date   string  `json:"date"`
		Code   string  `json:"stock_id"`
		Before float64 `json:"ClosingPriceonTheLastTradingDay"`
		After  float64 `json:"PostReductionReferencePrice"`
	}](body)
	if err != nil {
		return nil, err
	}
	actions := make([]CorporateAction, 0, len(rows))
	for _, row := range rows {
		if actions, err = appendAction(actions, row.Code, row.Date, row.Before, row.After); err != nil {
			return nil, err
		}
	}
	return actions, nil
}

func ParseSplitHistory(body []byte) ([]CorporateAction, error) { return ParseDividendHistory(body) }

func ParseParValueHistory(body []byte) ([]CorporateAction, error) {
	rows, err := decodeFinMind[struct {
		Date   string  `json:"date"`
		Code   string  `json:"stock_id"`
		Before float64 `json:"before_close"`
		After  float64 `json:"after_ref_close"`
	}](body)
	if err != nil {
		return nil, err
	}
	actions := make([]CorporateAction, 0, len(rows))
	for _, row := range rows {
		if actions, err = appendAction(actions, row.Code, row.Date, row.Before, row.After); err != nil {
			return nil, err
		}
	}
	return actions, nil
}

func appendAction(actions []CorporateAction, code, day string, before, after float64) ([]CorporateAction, error) {
	date, err := finmindDate(day)
	if err != nil {
		return nil, err
	}
	if before <= 0 || after <= 0 {
		return nil, fmt.Errorf("%s on %s has no reference price", code, date)
	}
	return append(actions, CorporateAction{code, market.Action{Date: date, PrevClose: before, Reference: after}}), nil
}

func ParseFlowHistory(body []byte) ([]market.Flow, error) {
	rows, err := decodeFinMind[struct {
		Date string  `json:"date"`
		Name string  `json:"name"`
		Buy  float64 `json:"buy"`
		Sell float64 `json:"sell"`
	}](body)
	if err != nil {
		return nil, err
	}
	var flows []market.Flow
	for _, row := range rows {
		date, err := finmindDate(row.Date)
		if err != nil {
			return nil, err
		}
		if len(flows) == 0 || flows[len(flows)-1].Date != date {
			flows = append(flows, market.Flow{Date: date})
		}
		flow, net := &flows[len(flows)-1], row.Buy-row.Sell
		switch row.Name {
		case "Foreign_Investor":
			flow.Foreign += net
		case "Investment_Trust":
			flow.Trust += net
		case "Dealer", "Dealer_self", "Dealer_Hedging":
			flow.Dealer += net
		case "Foreign_Dealer_Self":
		default:
			return nil, fmt.Errorf("unknown investor %q", row.Name)
		}
	}
	return flows, nil
}

type MonthlyRevenue struct {
	Month  int
	Amount float64
}

func ParseRevenueHistory(body []byte) ([]MonthlyRevenue, error) {
	rows, err := decodeFinMind[struct {
		Amount float64 `json:"revenue"`
		Month  int     `json:"revenue_month"`
		Year   int     `json:"revenue_year"`
	}](body)
	if err != nil {
		return nil, err
	}
	revenues := make([]MonthlyRevenue, 0, len(rows))
	for _, row := range rows {
		if row.Month < 1 || row.Month > 12 || row.Year < 1990 {
			return nil, fmt.Errorf("invalid revenue month %d/%d", row.Year, row.Month)
		}
		revenues = append(revenues, MonthlyRevenue{row.Year*100 + row.Month, row.Amount})
	}
	return revenues, nil
}
