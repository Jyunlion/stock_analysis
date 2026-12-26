package main

import (
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func curveOf(values ...float64) backtest.Result {
	days := []market.Date{20261228, 20270701, 20271228, 20280103}
	var result backtest.Result
	for i, value := range values {
		result.Curve = append(result.Curve, backtest.Point{Date: days[i], Equity: value})
	}
	return result
}

func TestNewVersionIsJudgedOnceOnTheAnnouncedDay(t *testing.T) {
	current, benchmark := curveOf(100, 90, 110), curveOf(100, 90, 105)
	for name, test := range map[string]struct {
		mine backtest.Result
		want string
	}{
		"wins":               {curveOf(100, 95, 120), "符合全部條件"},
		"loses to current":   {curveOf(100, 95, 108), "不符合，因為報酬沒有贏過現行版。"},
		"loses to benchmark": {curveOf(100, 95, 104), "不符合，因為報酬沒有贏過現行版、報酬沒有贏過 0050。"},
		"falls too far":      {curveOf(100, 80, 120), "不符合，因為最大回撤比 0050 差。"},
	} {
		if got := judgement(test.mine, current, benchmark); !strings.Contains(got, "2027-12-28") || !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
	before := judgement(curveOf(100, 95), curveOf(100, 90), curveOf(100, 90))
	if !strings.Contains(before, "到 2027-12-28 滿 12 個月後判斷一次") || strings.Contains(before, "符合全部條件") {
		t.Errorf("judged too early: %s", before)
	}
	later := judgement(curveOf(100, 95, 120, 10), curveOf(100, 90, 110, 200), curveOf(100, 90, 105, 200))
	if !strings.Contains(later, "符合全部條件") {
		t.Errorf("results after the judgement day changed the outcome: %s", later)
	}
}

func TestTargetsUniqueToEachVersionAreNamed(t *testing.T) {
	ds := syntheticMarket(20261201, 20261231)
	got := compareTargets(ds, map[string]float64{"0050": 0.2, "1101": 0.08, "1102": 0.08}, map[string]float64{"0050": 0.2, "1102": 0.08, "1103": 0.08})
	for _, want := range []string{"2 檔裡有 1 檔和現行版相同", "只有新版買：1101 ", "只有現行版買：1103 "} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in %s", want, got)
		}
	}
	same := map[string]float64{"1101": 0.08}
	if got := compareTargets(ds, same, same); strings.Contains(got, "只有") {
		t.Errorf("identical targets are reported as different: %s", got)
	}
}
