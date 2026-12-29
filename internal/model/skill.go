package model

import "github.com/jyunlion/stock_analysis/internal/market"

const (
	SelectionDepth = 60
	SelectionDays  = 20
)

type SelectionWeek struct {
	Decided, Known market.Date
	Excess         float64
}

func SelectionSkill(ds *market.Dataset, ranker Ranker, from market.Date) []SelectionWeek {
	var weeks []SelectionWeek
	for day := ds.IndexOnOrAfter(from); day+1+SelectionDays < len(ds.Days); day++ {
		if ds.Days[day].SameWeek(ds.Days[day+1]) {
			continue
		}
		if excess, ok := TopExcess(ds, ranker.Rank(market.NewView(ds, day)), day, SelectionDays); ok {
			weeks = append(weeks, SelectionWeek{Decided: ds.Days[day], Known: ds.Days[day+1+SelectionDays], Excess: excess})
		}
	}
	return weeks
}

func TopExcess(ds *market.Dataset, ranked []string, day, horizon int) (float64, bool) {
	entry, exit := day+1, day+1+horizon
	if exit >= len(ds.Days) {
		return 0, false
	}
	var returns []float64
	for _, code := range ranked {
		if ds.Instruments[code] == nil {
			continue
		}
		if value, ok := forwardReturn(ds, code, entry, exit); ok {
			returns = append(returns, value)
		}
	}
	depth := min(SelectionDepth, len(returns)/2)
	if depth == 0 {
		return 0, false
	}
	return average(returns[:depth]) - average(returns), true
}
