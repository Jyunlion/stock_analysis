package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestNextRunIsTheLastTradingDayOfTheWeek(t *testing.T) {
	for latest, want := range map[market.Date]market.Date{
		20261228: 20261231,
		20261231: 20270108,
		20270104: 20270108,
		20270108: 20270115,
		20260928: 20261002,
		20261005: 20261008,
	} {
		if got := market.DateOf(nextRun(latest)); got != want {
			t.Errorf("after %s: got %s want %s", latest, got, want)
		}
	}
}

func TestActionSummaryMatchesTheDayOfTheWeek(t *testing.T) {
	orders := []order{{"1111", -10, 5}, {"2222", 10, 5}, {"3333", 10, 5}}
	at := func(days ...market.Date) backtest.Result {
		var result backtest.Result
		for _, day := range days {
			result.Curve = append(result.Curve, backtest.Point{Date: day, Equity: 1})
		}
		return result
	}
	cases := []struct {
		name   string
		result backtest.Result
		orders []order
		want   string
	}{
		{"first day trades next day", at(20261228), orders, "模擬賣出 1 檔、買進 2 檔"},
		{"midweek waits", at(20261228, 20261229), orders, "先不換股"},
		{"week end trades", at(20261228, 20261231), orders, "模擬賣出 1 檔、買進 2 檔"},
		{"nothing to trade", at(20261228, 20261231), nil, "不用買賣"},
	}
	for _, item := range cases {
		if got := actionSummary(item.result, item.orders); !strings.Contains(got, item.want) {
			t.Errorf("%s: got %q want %q", item.name, got, item.want)
		}
	}
}

func TestCostsShowWhatSellingWouldStillTake(t *testing.T) {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"0050": {Code: "0050"}, "1111": {Code: "1111"}}}
	result := backtest.Result{Costs: 1234, Holdings: []backtest.Holding{{Code: "0050", Units: 1000, Price: 100}, {Code: "1111", Units: 1000, Price: 100}}}
	var out bytes.Buffer
	printCosts(&out, ds, result, backtest.DefaultCosts())
	if text := out.String(); !strings.Contains(text, "共 1234 元") || !strings.Contains(text, "約 685 元") {
		t.Fatal(text)
	}
}
