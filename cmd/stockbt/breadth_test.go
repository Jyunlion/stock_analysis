package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestBreadthIsJudgedOnceAfterAYearAndEnoughDifferentDays(t *testing.T) {
	enough := slices.Repeat([]market.Date{20270301}, breadthGapDays)
	late := append(slices.Clone(enough[1:]), 20280103)
	trend := versionOf(0, 100, 90, 110, 110).result
	for name, test := range map[string]struct {
		mine  backtest.Result
		apart []market.Date
		want  string
	}{
		"better":                {versionOf(0, 100, 95, 120).result, enough, "2027-12-28 的判斷：符合全部條件"},
		"later results ignored": {versionOf(0, 100, 95, 120, 10).result, enough, "2027-12-28 的判斷：符合全部條件"},
		"waits for differences": {versionOf(0, 100, 95, 105, 120).result, late, "2028-01-03 的判斷：符合全部條件"},
		"same return":           {versionOf(0, 100, 95, 110).result, enough, "不符合，因為報酬沒有贏過看 0050 均線的做法。"},
		"deeper fall":           {versionOf(0, 100, 85, 120).result, enough, "不符合，因為最大回撤較差。"},
		"too few differences":   {versionOf(0, 100, 95, 120).result, enough[1:], "累計 19 天。滿 20 天而且到 2027-12-28 以後判斷一次"},
		"too early":             {versionOf(0, 100, 95).result, enough, "累計 20 天。滿 20 天而且到 2027-12-28 以後判斷一次"},
	} {
		if got := (breadthTrial{test.mine, trend, test.apart}).judgement(); !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}
