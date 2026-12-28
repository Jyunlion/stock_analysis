package model

import (
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestRankWeightedReturnFavoursTheFirstPlaces(t *testing.T) {
	ds := steadyMarket(30, map[string]float64{"best": 0.02, "good": 0.01, "flat": 0, "weak": 0})
	grown := func(growth float64) float64 { return math.Pow(1+growth, SelectionDays) - 1 }
	cases := []struct {
		ranked []string
		want   float64
	}{
		{[]string{"best", "good", "flat", "weak"}, grown(0.02)*2/3 + grown(0.01)/3},
		{[]string{"good", "best", "flat", "weak"}, grown(0.01)*2/3 + grown(0.02)/3},
		{[]string{"flat", "weak", "best", "good"}, 0},
	}
	for _, c := range cases {
		if got, ok := rankWeightedReturn(ds, c.ranked, 3); !ok || math.Abs(got-c.want) > 1e-9 {
			t.Errorf("%v: got %f %v want %f", c.ranked, got, ok, c.want)
		}
	}
	if _, ok := rankWeightedReturn(ds, []string{"best"}, 3); ok {
		t.Error("a single candidate cannot show ranking skill")
	}
}

func TestMeanWithTAllowsForOverlappingWeeks(t *testing.T) {
	var independent, repeated []float64
	for i := range 400 {
		value := 0.1 + math.Sin(float64(i*i))
		independent = append(independent, value)
		repeated = append(repeated, 0.1+math.Sin(float64((i/4)*(i/4))))
	}
	mean, plain := MeanWithT(independent)
	if math.Abs(mean-average(independent)) > 1e-12 || plain == 0 {
		t.Fatalf("mean %f t %f", mean, plain)
	}
	repeatedMean, corrected := MeanWithT(repeated)
	variance := 0.0
	for _, value := range repeated {
		variance += (value - repeatedMean) * (value - repeatedMean) / float64(len(repeated))
	}
	if naive := repeatedMean / math.Sqrt(variance/float64(len(repeated))); math.Abs(corrected) > 0.75*math.Abs(naive) {
		t.Errorf("repeated weeks still count as independent: %f vs %f", corrected, naive)
	}
	if _, zero := MeanWithT([]float64{0, 0, 0}); zero != 0 {
		t.Errorf("identical models got t %f", zero)
	}
	if mean, zero := MeanWithT(nil); mean != 0 || zero != 0 {
		t.Errorf("no weeks gave %f %f", mean, zero)
	}
}

func TestRankingSkillStaysInsideThePeriod(t *testing.T) {
	ds := steadyMarket(400, map[string]float64{"1101": 0.001, "1102": 0, "1103": 0.002, "1104": 0})
	for _, in := range ds.Instruments {
		in.Shares = []market.ShareCount{{Date: ds.Days[0], Issued: 1e6}}
		for day := range in.Bars {
			in.Bars[day].Turnover = 10_000_000
		}
	}
	from, to := ds.Days[300], ds.Days[350]
	weeks := RankingSkill(ds, &WalkForward{}, from, to)
	if len(weeks) == 0 {
		t.Fatal("no weeks")
	}
	for _, week := range weeks {
		if day := ds.IndexOnOrAfter(week.Decided); week.Decided < from || ds.Days[day+1+SelectionDays] > to {
			t.Errorf("week %s leaves the period", week.Decided)
		}
	}
	if last := weeks[len(weeks)-1]; ds.IndexOnOrAfter(last.Decided)+1+SelectionDays+5 < 350 {
		t.Errorf("stopped too early at %s", last.Decided)
	}
	if !weeks[0].HasQuiet || weeks[0].HasUsual {
		t.Errorf("stocks trading 10M a day belong to the quiet range only: %+v", weeks[0])
	}
	if market.DefaultUniverse().MinMedianTurnover != 20_000_000 {
		t.Error("the quiet range no longer meets the usual range")
	}
}
