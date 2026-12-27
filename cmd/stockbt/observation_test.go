package main

import (
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

func observedValues(values ...float64) backtest.Result {
	days := []market.Date{20261228, 20270301, 20270628, 20270705, 20270712}
	var result backtest.Result
	for i, value := range values {
		result.Curve = append(result.Curve, backtest.Point{Date: days[i], Equity: value})
	}
	return result
}

func roundTrips(count int, day market.Date) []backtest.Fill {
	fills := []backtest.Fill{{Date: 20261229, Code: strategy.BenchmarkCode, Units: 100}}
	for range count {
		fills = append(fills, backtest.Fill{Date: day, Code: "1111", Units: 10}, backtest.Fill{Date: day, Code: "1111", Units: -10})
	}
	return fills
}

func TestObservationIsJudgedOnceWhenBothRequirementsAreFirstMet(t *testing.T) {
	enough := roundTrips(observationTrades, 20270301)
	late := append(roundTrips(observationTrades-1, 20270301), roundTrips(1, 20270705)[1:]...)
	index := observedValues(100, 95, 110, 110, 110)
	for name, test := range map[string]struct {
		mine, costly backtest.Result
		fills        []backtest.Fill
		want         string
	}{
		"better":                {observedValues(100, 96, 120), observedValues(100, 96, 115), enough, "2027-06-28 的判斷：符合全部條件"},
		"later results ignored": {observedValues(100, 96, 120, 50, 10), observedValues(100, 96, 115, 50, 10), enough, "2027-06-28 的判斷：符合全部條件"},
		"waits for the trades":  {observedValues(100, 96, 105, 120), observedValues(100, 96, 105, 115), late, "2027-07-05 的判斷：符合全部條件"},
		"lower return":          {observedValues(100, 96, 109), observedValues(100, 96, 115), enough, "不符合，因為報酬沒有贏過 0050。"},
		"deeper fall":           {observedValues(100, 90, 120), observedValues(100, 96, 115), enough, "不符合，因為最大回撤比 0050 差。"},
		"cost sensitive":        {observedValues(100, 96, 120), observedValues(100, 96, 105), enough, "不符合，因為成本加倍後沒有贏過 0050。"},
		"too few trades":        {observedValues(100, 96, 120, 120), observedValues(100, 96, 115, 115), roundTrips(39, 20270301), "已完成 39 次交易。滿 40 次而且到 2027-06-28 以後判斷一次"},
		"too early":             {observedValues(100, 96), observedValues(100, 96), enough, "已完成 40 次交易。滿 40 次而且到 2027-06-28 以後判斷一次"},
	} {
		test.mine.Fills = test.fills
		if got := (observation{test.mine, index, test.costly, index}).judgement(); !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}
