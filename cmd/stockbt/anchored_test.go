package main

import (
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestAnchoredPortfolioIsJudgedAfterOneYearAndOnceMoreAfterTwo(t *testing.T) {
	index := versionOf(0, 100, 90, 110, 110).result
	better, worse := versionOf(0, 100, 95, 120).result, versionOf(0, 100, 95, 105).result
	twoYears := func(values ...float64) backtest.Result {
		result := versionOf(0, values[:3]...).result
		result.Curve = append(result.Curve, backtest.Point{Date: 20281228, Equity: values[3]})
		return result
	}
	longIndex, recovered, stillWorse := twoYears(100, 90, 110, 115), twoYears(100, 95, 105, 130), twoYears(100, 95, 105, 112)
	for name, test := range map[string]struct {
		seen observation
		want string
	}{
		"passes":                {observation{better, index, better, index}, "2027-12-28 的判斷：符合全部條件"},
		"later results ignored": {observation{versionOf(0, 100, 95, 120, 10).result, index, better, index}, "2027-12-28 的判斷：符合全部條件"},
		"lower return":          {observation{worse, index, better, index}, "不符合，因為報酬沒有贏過 0050。先不採用，到 2028-12-28 再判斷最後一次"},
		"deeper fall":           {observation{versionOf(0, 100, 85, 120).result, index, better, index}, "不符合，因為最大回撤比 0050 差。先不採用"},
		"costs eat the gain":    {observation{better, index, worse, index}, "不符合，因為成本加倍後沒有贏過 0050。先不採用"},
		"too early":             {observation{versionOf(0, 100, 95).result, index, better, index}, "到 2027-12-28 滿 12 個月後判斷"},
		"passes at last":        {observation{recovered, longIndex, recovered, longIndex}, "2028-12-28 的最後判斷：符合全部條件"},
		"fails twice":           {observation{stillWorse, longIndex, recovered, longIndex}, "2028-12-28 的最後判斷：不符合，因為報酬沒有贏過 0050。不採用，停止觀察"},
	} {
		if got := judgeTwice(test.seen.mine, observationRule, test.seen.failuresOn); !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestAnchoredTargetsSeparateLargeCompaniesFromPicks(t *testing.T) {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"2330": {Name: "台積電"}, "1101": {Name: "台泥"}, "1102": {Name: "亞泥"}, "00865B": {Name: "國泰US短期公債"}}}
	for want, targets := range map[string]map[string]float64{
		"目標：大公司 2330 台積電 40%，其餘 2 檔各約 2.5%，留現金約 55%":               {"2330": 0.4, "1101": 0.025, "1102": 0.025},
		"目標：大公司 沒有，其餘 2 檔各約 50.0%，留現金約 0%":                         {"1101": 0.5, "1102": 0.5},
		"目標：大公司 沒有，其餘 2 檔各約 25.0%，美元短期公債 ETF（00865B）約 48%，留現金約 2%": {"1101": 0.25, "1102": 0.25, "00865B": 0.48},
		"目前沒有可以買的股票": {},
	} {
		if got := describeAnchored(ds, targets); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
}
