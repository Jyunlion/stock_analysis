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
		entry, exit := day+1, day+1+SelectionDays
		var returns []float64
		for _, code := range ranker.Rank(market.NewView(ds, day)) {
			if value, ok := forwardReturn(ds, code, entry, exit); ok {
				returns = append(returns, value)
			}
		}
		if depth := min(SelectionDepth, len(returns)/2); depth > 0 {
			weeks = append(weeks, SelectionWeek{Decided: ds.Days[day], Known: ds.Days[exit], Excess: average(returns[:depth]) - average(returns)})
		}
	}
	return weeks
}
