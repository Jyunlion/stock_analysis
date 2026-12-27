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
		20270129: 20270201,
		20270201: 20270212,
		20270429: 20270507,
		20271223: 20271230,
		20271230: 20280107,
	} {
		if got := market.DateOf(nextRun(latest)); got != want {
			t.Errorf("after %s: got %s want %s", latest, got, want)
		}
	}
}

func TestFirstTradingDaySkipsWeekendsAndHolidays(t *testing.T) {
	for start, want := range map[market.Date]string{
		20261225: "2026-12-28（週一）",
		20261228: "2026-12-28（週一）",
		20270101: "2027-01-04（週一）",
		20270202: "2027-02-11（週四）",
	} {
		if got := dayWithWeekday(firstTradingDay(start)); got != want {
			t.Errorf("from %s: got %s want %s", start, got, want)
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
		{"last day before lunar new year trades", at(20270129, 20270201), orders, "模擬賣出 1 檔、買進 2 檔"},
		{"nothing to trade", at(20261228, 20261231), nil, "不用買賣"},
	}
	for _, item := range cases {
		if got := actionSummary(item.result, item.orders); !strings.Contains(got, item.want) {
			t.Errorf("%s: got %q want %q", item.name, got, item.want)
		}
	}
}

func TestOrderTimingSaysWhetherTheListWillTrade(t *testing.T) {
	first := backtest.Point{Date: 20261228, Equity: 1}
	for latest, want := range map[market.Date]string{20261229: "這週還沒結束", 20261231: "下一個交易日會照這份清單成交", 20270108: "下一個交易日會照這份清單成交"} {
		if got := orderTiming(backtest.Result{Curve: []backtest.Point{first, {Date: latest, Equity: 1}}}); !strings.Contains(got, want) {
			t.Errorf("%s: got %q want %q", latest, got, want)
		}
	}
	if got := orderTiming(backtest.Result{Curve: []backtest.Point{first}}); !strings.Contains(got, "第一天") {
		t.Errorf("first day: %q", got)
	}
}

func TestGapMatchesTheShownNumbers(t *testing.T) {
	if got := versus(0.00364, 0.01016); got != "模擬 +0.36%，0050 +1.02%，輸 0.66 個百分點" {
		t.Error(got)
	}
	if got := versus(0.0211, 0.0105); got != "模擬 +2.11%，0050 +1.05%，贏 1.06 個百分點" {
		t.Error(got)
	}
}

func TestCostsShowWhatSellingWouldStillTake(t *testing.T) {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"0050": {Code: "0050"}, "1111": {Code: "1111"}}}
	result := backtest.Result{Costs: 1234, Fills: []backtest.Fill{{Code: "1111", Fees: 200}, {Code: "0050", Fees: 34}}, Holdings: []backtest.Holding{{Code: "0050", Units: 1000, Price: 100}, {Code: "1111", Units: 1000, Price: 100}}}
	var out bytes.Buffer
	printCosts(&out, ds, result, backtest.DefaultCosts())
	if text := out.String(); !strings.Contains(text, "共 1234 元") || !strings.Contains(text, "手續費與證交稅 234 元，其餘是滑價") || !strings.Contains(text, "約 685 元") {
		t.Fatal(text)
	}
}

func TestUsualSummaryComparesWithTheSameLengthOfTime(t *testing.T) {
	after := func(days int, equity float64) backtest.Result {
		curve := make([]backtest.Point, days+1)
		for i := range curve {
			curve[i].Equity = 100
		}
		curve[days].Equity = equity
		return backtest.Result{Curve: curve}
	}
	for _, test := range []struct {
		days   int
		equity float64
		want   string
	}{
		{4, 80, "還看不出來"},
		{25, 95, "在常見範圍內，照常模擬就好。2016～2024 年回測中，1 個月左右和 0050 的差距有八成落在 -6～+7 個百分點"},
		{25, 93, "比常見範圍差"},
		{19, 95, "1 個月左右"},
		{61, 93, "在常見範圍內"},
		{25, 108, "多半是運氣"},
	} {
		if got := usualSummary(after(test.days, test.equity), after(test.days, 100)); !strings.Contains(got, test.want) {
			t.Errorf("%d days at %.0f: got %s, want %s", test.days, test.equity, got, test.want)
		}
	}
}

func TestExposureSummaryExplainsTheCash(t *testing.T) {
	targets := map[string]float64{"0050": 0.1, "1111": 0.2, "2222": 0.2}
	if got := exposureSummary(targets, 0.46, true); !strings.Contains(got, "目標約 50%，目前 46%，其餘留現金") || !strings.Contains(got, "自動減半") {
		t.Error(got)
	}
	if got := exposureSummary(map[string]float64{"0050": 0.2, "1111": 0.8}, 0.99, false); !strings.Contains(got, "約 100%") || strings.Contains(got, "留現金") {
		t.Error(got)
	}
}

func TestSmallerFallIsNotCreditedToTheModelWhileHoldingCash(t *testing.T) {
	curve := func(low float64) []backtest.Point {
		return []backtest.Point{{Date: 20261228, Equity: 100}, {Date: 20261229, Equity: low}, {Date: 20261230, Equity: 100}}
	}
	baseline := backtest.Result{Curve: curve(90)}
	const warning = "本來就跌得較少"
	for _, test := range []struct {
		cash, low float64
		want      bool
	}{{50, 95, true}, {5, 95, false}, {50, 85, false}} {
		if got := weekSummary(backtest.Result{Curve: curve(test.low), Cash: test.cash}, baseline); strings.Contains(got, warning) != test.want {
			t.Errorf("cash %.0f, low %.0f: %s", test.cash, test.low, got)
		}
	}
}

func TestOrderTitleSkipsTheTimingWhenNothingTrades(t *testing.T) {
	result := backtest.Result{Curve: []backtest.Point{{Date: 20261228}, {Date: 20261229}}}
	if got := orderTitle(result, nil); strings.Contains(got, "這週還沒結束") {
		t.Error(got)
	}
	if got := orderTitle(result, []order{{"1111", 10, 5}}); !strings.Contains(got, "這週還沒結束") {
		t.Error(got)
	}
}

func TestComparisonRowShowsEachVersionAgainstTheBenchmark(t *testing.T) {
	if got := comparisonRow("開始到現在", 0.0503, 0.0325, 0.036); got != "| 開始到現在 | +3.25% | +3.60% | +5.03% | -1.78 個百分點 | -1.43 個百分點 |\n" {
		t.Error(got)
	}
	if got := comparisonRow("2026-12-31", 0.01, 0.02); got != "| 2026-12-31 | +2.00% | +1.00% | +1.00 個百分點 |\n" {
		t.Error(got)
	}
}
