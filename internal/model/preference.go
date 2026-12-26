package model

import (
	"cmp"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type Preference struct {
	Trait string
	Shift float64
}

type StateEffect struct {
	Picks, Changed int
	Preferences    []Preference
}

var PreferenceTraits = []string{
	"return_60", "volatility_20", "market_cap", "turnover_rate_20", "revenue_growth_3", "revenue_to_price", "foreign_flow_20", "trust_flow_20",
}

func (w *WalkForward) StateEffect(view market.View, year, picks int) StateEffect {
	section := extract(view, w.Universe, w.Features)
	picks = min(picks, len(section.Rows))
	if !seesMarket(w.Features) || picks == 0 {
		return StateEffect{}
	}
	ordinary := make([][]float32, len(section.Rows))
	for i, row := range section.Rows {
		ordinary[i] = append(slices.Clone(row[:len(FeatureNames)]), MarketState{Middle, Middle, Middle, Middle}.row()...)
	}
	now, usual := descending(w.scores(section.Rows, year)), descending(w.scores(ordinary, year))
	effect := StateEffect{Picks: picks}
	for _, i := range now[:picks] {
		if !slices.Contains(usual[:picks], i) {
			effect.Changed++
		}
	}
	depth := min(SelectionDepth, len(section.Rows))
	for _, trait := range PreferenceTraits {
		at := slices.Index(FeatureNames, trait)
		shift := averageRank(section.Rows, now[:depth], at) - averageRank(section.Rows, usual[:depth], at)
		effect.Preferences = append(effect.Preferences, Preference{trait, shift})
	}
	return effect
}

func descending(scores []float64) []int {
	order := make([]int, len(scores))
	for i := range order {
		order[i] = i
	}
	slices.SortStableFunc(order, func(a, b int) int { return cmp.Compare(scores[b], scores[a]) })
	return order
}

func averageRank(rows [][]float32, chosen []int, feature int) float64 {
	sum := 0.0
	for _, i := range chosen {
		sum += float64(rows[i][feature])
	}
	return sum / float64(len(chosen))
}
