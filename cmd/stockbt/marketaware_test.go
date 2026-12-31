package main

import (
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

func versionOf(skill float64, values ...float64) version {
	days := []market.Date{20261228, 20270701, 20271228, 20280103}
	var made version
	for i, value := range values {
		made.result.Curve = append(made.result.Curve, backtest.Point{Date: days[i], Equity: value})
		made.skill = append(made.skill, model.SelectionWeek{Known: days[i], Excess: skill})
	}
	return made
}

func TestNewVersionIsJudgedOnceOnTheAnnouncedDay(t *testing.T) {
	official := versionOf(0.01, 100, 90, 110)
	for name, test := range map[string]struct {
		newer version
		want  string
	}{
		"better":        {versionOf(0.02, 100, 95, 120), "符合全部條件"},
		"lower return":  {versionOf(0.02, 100, 95, 108), "不符合，因為報酬沒有贏過現行版。"},
		"lower skill":   {versionOf(0.005, 100, 95, 120), "不符合，因為選股能力沒有高於現行版。"},
		"lost its edge": {versionOf(-0.01, 100, 95, 120), "不符合，因為選股能力沒有大於 0、選股能力沒有高於現行版。"},
	} {
		if got := judgement(test.newer, official); !strings.Contains(got, "2027-12-28") || !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
	before := judgement(versionOf(0.02, 100, 95), versionOf(0.01, 100, 90))
	if !strings.Contains(before, "到 2027-12-28 滿 12 個月後判斷一次") || strings.Contains(before, "符合全部條件") {
		t.Errorf("judged too early: %s", before)
	}
	later, rival := versionOf(0.02, 100, 95, 120, 10), versionOf(0.01, 100, 90, 110, 200)
	later.skill[3].Excess = -9
	if got := judgement(later, rival); !strings.Contains(got, "符合全部條件") {
		t.Errorf("results after the judgement day changed the outcome: %s", got)
	}
}

func TestSkillWarnsOnlyAfterAYearBelowZero(t *testing.T) {
	report := func(weeks int, official, newer float64) string {
		repeat := func(excess float64) version {
			return version{skill: slices.Repeat([]model.SelectionWeek{{Excess: excess}}, weeks)}
		}
		var out strings.Builder
		other := repeat(newer)
		printSkill(&out, repeat(official), &other)
		return out.String()
	}
	if got := report(failingWeeks-1, -0.01, -0.01); strings.Contains(got, failingNotice) || !strings.Contains(got, "累計 49 週平均：現行版 -1.00%　新版 -1.00%") {
		t.Errorf("warned too early: %s", got)
	}
	if early, later := report(earlyWeeks-1, 0.01, 0.02), report(earlyWeeks, 0.01, 0.02); !strings.Contains(early, "多半是運氣") || strings.Contains(later, "多半是運氣") {
		t.Errorf("the early notice is shown at the wrong time: %s / %s", early, later)
	}
	if got := report(failingWeeks, -0.01, 0.01); !strings.Contains(got, "注意：現行版"+failingNotice) || strings.Contains(got, "注意：新版") {
		t.Errorf("the failing version is not named: %s", got)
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

func TestStateEffectNamesOnlyNoticeableShifts(t *testing.T) {
	for _, test := range []struct {
		effect model.StateEffect
		want   string
	}{
		{model.StateEffect{Picks: 10, Changed: 4, Preferences: []model.Preference{{Trait: "return_60", Shift: -0.06}, {Trait: "volatility_20", Shift: 0.2}, {Trait: "market_cap", Shift: 0.04}}},
			"前 10 名會有 4 檔不同。目前市況讓它更常挑這類股票：波動較大、近 3 個月漲較少或下跌"},
		{model.StateEffect{Picks: 10}, "前 10 名還是一樣，挑的股票類型差不多"},
	} {
		if got := describeEffect(test.effect); !strings.HasSuffix(got, test.want) {
			t.Errorf("got %s, want %s", got, test.want)
		}
	}
	for _, trait := range model.PreferenceTraits {
		if names := traitNames[trait]; names[0] == "" || names[1] == "" {
			t.Errorf("%s has no name", trait)
		}
	}
}

func TestSkillUsesTheScoresSavedThatDay(t *testing.T) {
	ds := syntheticMarket(20261201, 20270201, 20261225, 20270101)
	good, bad := fixedRanker{"1101", "1102"}, fixedRanker{"1102", "1101"}
	from := market.Date(20261231)
	saved := []savedDay{{day: from, ranked: map[string][]string{currentModel: bad, newerModel: good}}}
	want := model.SelectionSkill(ds, good, from)[0].Excess
	if want == 0 {
		t.Fatal("both orders earn the same")
	}
	if got := model.SelectionSkill(ds, newArchivedRanker(saved, newerModel, bad), from)[0].Excess; got != want {
		t.Errorf("got %v want %v from the saved scores", got, want)
	}
}
