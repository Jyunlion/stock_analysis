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
	printStandings(&out, []standing{{"現行版", mine}}, nil)
	requireAll(t, out.String(), standingsTitle, standingsNote, "| 做法 | 報酬 | 最大回撤 | 目前投入股票 |", "| 現行版 | +10.00% | 10.00% | 50% |")
}

func TestInsuranceStateIsSpelledOut(t *testing.T) {
	requireAll(t, describeInsurance(0.5), "現在有啟動", "最多投入一半")
	requireAll(t, describeInsurance(1), "現在沒有啟動")
}

func TestLaterStartIsComparedOnlyWithItsOwnPeriod(t *testing.T) {
	early, late := versionOf(0, 100, 105, 110).result, versionOf(0, 105, 110).result
	late.Curve[0].Date, late.Curve[1].Date = 20261231, 20270104
	var out strings.Builder
	printStandings(&out, []standing{{"現行版", early}, {"0050", early}}, []standing{{candidateName, late}, {"0050", late}})
	first, second, found := strings.Cut(out.String(), laterStandingsNote+"（2026-12-31 ～ 2027-01-04）")
	if !found || strings.Contains(first, candidateName) {
		t.Fatalf("the candidate is mixed with an earlier start:\n%s", out.String())
	}
	requireAll(t, first, "| 0050 | +10.00%")
	requireAll(t, second, "| "+candidateName+" | +4.76%", "| 0050 | +4.76%")
}
