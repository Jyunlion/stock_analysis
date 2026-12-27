package model

import "github.com/jyunlion/stock_analysis/internal/market"

type BreadthFilter struct {
	Universe     market.UniverseRule
	AverageDays  int
	WeakExposure float64
}

func DefaultBreadthFilter() BreadthFilter {
	return BreadthFilter{Universe: market.DefaultUniverse(), AverageDays: trendDays, WeakExposure: 0.5}
}

func (f BreadthFilter) Strong(view market.View) (strong, counted int) {
	for _, code := range view.Universe(f.Universe) {
		closes, ok := view.AdjustedCloses(code, f.AverageDays)
		if !ok {
			continue
		}
		counted++
		if closes[len(closes)-1] >= average(closes) {
			strong++
		}
	}
	return strong, counted
}

func (f BreadthFilter) Multiplier(view market.View) float64 {
	if strong, counted := f.Strong(view); 2*strong < counted {
		return f.WeakExposure
	}
	return 1
}
