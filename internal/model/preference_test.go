package model

import (
	"slices"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/gbdt"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func sizeLover(t *testing.T, features []string) *gbdt.Model {
	t.Helper()
	size, trend := slices.Index(features, "market_cap"), slices.Index(features, stateFeatureName)
	var rows [][]float32
	var labels []float64
	for i := range 2000 {
		row := make([]float32, len(features))
		row[size], row[trend] = float32(i%20)/20, float32(i/20%3)/2
		label := float64(row[size]) - 0.5
		if row[trend] == float32(High) {
			label = -label
		}
		rows, labels = append(rows, row), append(labels, label)
	}
	data, err := gbdt.NewData(rows)
	if err != nil {
		t.Fatal(err)
	}
	trained, err := gbdt.Train(data, labels, gbdt.Params{Trees: 60, Depth: 3, LearningRate: 0.3, MinLeafSamples: 5, RowFraction: 1, FeatureFraction: 1, Seed: 1})
	if err != nil {
		t.Fatal(err)
	}
	return trained
}

func shiftOf(effect StateEffect, trait string) float64 {
	at := slices.IndexFunc(effect.Preferences, func(p Preference) bool { return p.Trait == trait })
	return effect.Preferences[at].Shift
}

func TestStateEffectShowsWhatTheMarketChanged(t *testing.T) {
	features := MarketAwareConfig().Features
	models := &WalkForward{Features: features, Universe: smallConfig().Universe, Seeds: 1, Members: map[int][]*gbdt.Model{2022: {sizeLover(t, features)}}}
	strong := models.StateEffect(market.NewView(trending(0.004, 0.002), 280), 2022, 5)
	if strong.Picks != 5 || strong.Changed == 0 {
		t.Fatalf("a strong market should change the picks: %+v", strong)
	}
	ordinary := models.StateEffect(market.NewView(syntheticMarket(300), 280), 2022, 5)
	if ordinary.Changed != 0 || shiftOf(ordinary, "market_cap") != 0 {
		t.Fatalf("an ordinary market should change nothing: %+v", ordinary)
	}
}

func TestStateEffectIsEmptyWhenTheModelIgnoresTheMarket(t *testing.T) {
	models := &WalkForward{Features: FeatureNames, Universe: smallConfig().Universe}
	if got := models.StateEffect(market.NewView(syntheticMarket(300), 280), 2022, 5); got.Picks != 0 || got.Preferences != nil {
		t.Fatalf("got %+v", got)
	}
}
