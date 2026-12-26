package model

import (
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type fixedRanker []string

func (r fixedRanker) Rank(market.View) []string { return r }

func steadyMarket(days int, dailyGrowth map[string]float64) *market.Dataset {
	ds := syntheticMarket(days)
	ds.Instruments = map[string]*market.Instrument{}
	for code, growth := range dailyGrowth {
		in := &market.Instrument{Code: code}
		for day := range ds.Days {
			price := 100 * math.Pow(1+growth, float64(day))
			in.Bars = append(in.Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1})
		}
		ds.Instruments[code] = in
	}
	return ds
}

func TestSelectionSkillComparesTheTopHalfWithEveryCandidate(t *testing.T) {
	ds := steadyMarket(60, map[string]float64{"up": 0.01, "flat": 0})
	weeks := SelectionSkill(ds, fixedRanker{"up", "flat"}, ds.Days[0])
	want := (math.Pow(1.01, SelectionDays) - 1) / 2
	for _, week := range weeks {
		if math.Abs(week.Excess-want) > 1e-9 {
			t.Errorf("%s: excess %f want %f", week.Decided, week.Excess, want)
		}
	}
	first := weeks[0]
	if first.Decided != 20200103 || first.Known != ds.Days[ds.IndexOnOrAfter(first.Decided)+1+SelectionDays] {
		t.Errorf("first week %+v", first)
	}
	if last := weeks[len(weeks)-1]; last.Known > ds.Days[len(ds.Days)-1] || ds.IndexOnOrAfter(last.Decided)+6+SelectionDays < len(ds.Days)-1 {
		t.Errorf("last week %+v does not use all finished weeks", last)
	}
	if reversed := SelectionSkill(ds, fixedRanker{"flat", "up"}, ds.Days[0]); reversed[0].Excess >= 0 {
		t.Errorf("a wrong ranking looks skilled: %+v", reversed[0])
	}
}

func TestSelectionSkillWaitsForFinishedPeriods(t *testing.T) {
	ds := steadyMarket(10, map[string]float64{"up": 0.01, "flat": 0})
	if weeks := SelectionSkill(ds, fixedRanker{"up", "flat"}, ds.Days[0]); len(weeks) != 0 {
		t.Errorf("unfinished weeks were counted: %+v", weeks)
	}
}
