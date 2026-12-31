package model

import (
	"maps"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type targeter interface {
	Targets(view market.View) map[string]float64
}

type ExposureMatched struct{ Leader targeter }

func (m ExposureMatched) Targets(view market.View) map[string]float64 {
	leading := m.Leader.Targets(view)
	if leading == nil {
		return nil
	}
	matched, stocks := map[string]float64{}, 0.0
	for _, code := range sortedCodes(leading) {
		if code == market.DollarFund {
			matched[code] = leading[code]
		} else {
			stocks += leading[code]
		}
	}
	if stocks > 0 {
		matched[market.IndexFund] = stocks
	}
	return matched
}

func sortedCodes(targets map[string]float64) []string { return slices.Sorted(maps.Keys(targets)) }
