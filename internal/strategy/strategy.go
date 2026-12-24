package strategy

import (
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const BenchmarkCode = "0050"

type BuyAndHold struct {
	Code   string
	bought bool
}

func (b *BuyAndHold) Targets(market.View) map[string]float64 {
	if b.bought {
		return nil
	}
	b.bought = true
	return map[string]float64{b.Code: 1}
}

type Momentum struct {
	Universe  market.UniverseRule
	Positions int
	Lookback  int
	Skip      int
}

func DefaultMomentum() Momentum {
	return Momentum{Universe: market.DefaultUniverse(), Positions: 10, Lookback: 240, Skip: 20}
}

func (m Momentum) Targets(view market.View) map[string]float64 {
	type scored struct {
		code  string
		score float64
	}
	var candidates []scored
	for _, code := range view.Universe(m.Universe) {
		if closes, ok := view.AdjustedCloses(code, m.Lookback+1); ok {
			candidates = append(candidates, scored{code, closes[m.Lookback-m.Skip]/closes[0] - 1})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].code < candidates[j].code
	})
	targets := map[string]float64{}
	for _, item := range candidates[:min(m.Positions, len(candidates))] {
		targets[item.code] = 1 / float64(m.Positions)
	}
	return targets
}
