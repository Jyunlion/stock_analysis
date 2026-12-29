package model

import (
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	indexCode        = "0050"
	trendDays        = 200
	breadthDays      = 60
	marketSwingDays  = 20
	stateFeatureName = "market_trend"
)

var StateFeatureNames = []string{stateFeatureName, "market_breadth", "market_leadership", "market_volatility"}

type Level float32

const (
	Low    Level = 0
	Middle Level = 0.5
	High   Level = 1
)

type MarketState struct {
	Trend, Breadth, Leadership, Volatility Level
}

func (w *WalkForward) MarketState(view market.View) MarketState {
	return stateOf(view, Extract(view, w.Universe).Codes)
}

func stateOf(view market.View, codes []string) MarketState {
	unknown := MarketState{Middle, Middle, Middle, Middle}
	index, ok := view.AdjustedCloses(indexCode, trendDays)
	if !ok {
		return unknown
	}
	above, gains, counted := 0.0, 0.0, 0.0
	for _, code := range codes {
		closes, ok := view.AdjustedCloses(code, breadthDays+1)
		if !ok {
			continue
		}
		if closes[breadthDays] > average(closes[1:]) {
			above++
		}
		gains += closes[breadthDays]/closes[0] - 1
		counted++
	}
	if counted == 0 {
		return unknown
	}
	last := len(index) - 1
	volatility, _ := dailyChanges(index[last-marketSwingDays:])
	return MarketState{
		Trend:      levelOf(index[last]/average(index), 1, 1.1),
		Breadth:    levelOf(above/counted, 0.4, 0.6),
		Leadership: levelOf(gains/counted-(index[last]/index[last-breadthDays]-1), -0.03, 0.03),
		Volatility: levelOf(volatility, 0.008, 0.013),
	}
}

func (s MarketState) row() []float32 {
	return []float32{float32(s.Trend), float32(s.Breadth), float32(s.Leadership), float32(s.Volatility)}
}

func levelOf(value, low, high float64) Level {
	switch {
	case value < low:
		return Low
	case value <= high:
		return Middle
	}
	return High
}

func average(values []float64) float64 {
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func (w *WalkForward) SeesMarket() bool { return seesMarket(w.Features) }

func seesMarket(features []string) bool { return slices.Contains(features, stateFeatureName) }

func extract(view market.View, rule market.UniverseRule, features []string) CrossSection {
	section := Extract(view, rule)
	if seesMarket(features) {
		state := stateOf(view, section.Codes).row()
		for i := range section.Rows {
			section.Rows[i] = append(section.Rows[i], state...)
		}
	}
	return section
}
