package main

import (
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestStandingsShowReturnFallAndStockShareTogether(t *testing.T) {
	mine := versionOf(0, 100, 90, 110).result
	mine.Holdings = []backtest.Holding{{Code: "2330", Units: 5, Price: 11}, {Code: market.DollarFund, Units: 1, Price: 33}}
	var out strings.Builder
	printStandings(&out, []standing{{"現行版", mine}})
	requireAll(t, out.String(), standingsTitle, standingsNote, "| 做法 | 報酬 | 最大回撤 | 目前投入股票 |", "| 現行版 | +10.00% | 10.00% | 50% |")
}

func TestInsuranceStateIsSpelledOut(t *testing.T) {
	requireAll(t, describeInsurance(0.5), "現在有啟動", "最多投入一半")
	requireAll(t, describeInsurance(1), "現在沒有啟動")
}
