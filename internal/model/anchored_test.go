package model

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func anchoredSample(ratio float64) (*market.Dataset, *AnchoredPortfolio) {
	ds := withIndex(syntheticMarket(300), 0)
	for day := range ds.Instruments[market.IndexFund].Bars {
		ds.Instruments[market.IndexFund].Bars[day].Close = 50 * (1 + 0.01*float64(day%2))
	}
	ds.Instruments["1101"].Shares[0].Issued = 1e9
	portfolio := NewAnchoredPortfolio(fixedRanker{"1111", "1101", "1121", "1131", "1141"})
	portfolio.Positions, portfolio.KeepRank, portfolio.GiantShare, portfolio.MaxSwingRatio = 2, 3, 0.5, ratio
	return ds, portfolio
}

func TestAnchoredPortfolioHoldsGiantsAtTheirMarketShare(t *testing.T) {
	ds, portfolio := anchoredSample(100)
	view := market.NewView(ds, 280)
	targets := portfolio.Targets(view)
	total := 0.0
	for _, code := range portfolio.Ranker.Rank(view) {
		size, _ := view.MarketCap(code)
		total += size
	}
	giant, _ := view.MarketCap("1101")
	if got := targets["1101"]; math.Abs(got-giant/total) > 1e-9 {
		t.Errorf("giant weight %v, want %v", got, giant/total)
	}
	if got := slices.Sorted(maps.Keys(targets)); !slices.Equal(got, []string{"1101", "1111", "1121"}) {
		t.Errorf("held %v", got)
	}
	if got, want := targets["1111"], (1-giant/total)/2; math.Abs(got-want) > 1e-9 {
		t.Errorf("pick weight %v, want %v", got, want)
	}
}

func TestAnchoredPortfolioKeepsPicksUntilTheyFallFar(t *testing.T) {
	ds, portfolio := anchoredSample(100)
	view := market.NewView(ds, 280)
	portfolio.Targets(view)
	portfolio.Ranker = fixedRanker{"1131", "1101", "1111", "1141", "1121"}
	if got := slices.Sorted(maps.Keys(portfolio.Targets(view))); !slices.Equal(got, []string{"1101", "1111", "1131"}) {
		t.Errorf("held %v", got)
	}
}

func TestAnchoredPortfolioSellsDownWhenItSwingsMoreThanTheIndex(t *testing.T) {
	invested := func(ratio float64, day int) float64 {
		ds, portfolio := anchoredSample(ratio)
		sum := 0.0
		for _, weight := range portfolio.Targets(market.NewView(ds, day)) {
			sum += weight
		}
		return sum
	}
	if got := invested(100, 280); math.Abs(got-1) > 1e-9 {
		t.Errorf("a calm portfolio invests %v", got)
	}
	low, lower := invested(0.4, 280), invested(0.2, 280)
	if low >= 1 || math.Abs(low/lower-2) > 1e-9 {
		t.Errorf("exposure does not follow the allowed swing: %v and %v", low, lower)
	}
	if got := invested(0.2, 200); math.Abs(got-1) > 1e-9 {
		t.Errorf("without enough history it invests %v", got)
	}
}

type steadyFilter float64

func (f steadyFilter) Multiplier(market.View) float64 { return float64(f) }

func TestInsuranceOnlyAppliesWhenItIsStricterThanTheSwingLimit(t *testing.T) {
	invested := func(ratio float64, insurance ExposureFilter) float64 {
		ds, portfolio := anchoredSample(ratio)
		portfolio.Insurance = insurance
		sum := 0.0
		for _, weight := range portfolio.Targets(market.NewView(ds, 280)) {
			sum += weight
		}
		return sum
	}
	if got := invested(100, steadyFilter(0.5)); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("a calm portfolio in a weak market invests %v", got)
	}
	limited := invested(0.2, nil)
	if got := invested(0.2, steadyFilter(0.5)); limited >= 0.5 || math.Abs(got-limited) > 1e-9 {
		t.Errorf("the same risk is cut twice: %v instead of %v", got, limited)
	}
}

func TestConfirmedFilterWaitsUntilTheAverageFalls(t *testing.T) {
	at := func(price func(day int) float64) float64 {
		ds := withIndex(syntheticMarket(300), 0)
		for day := range ds.Instruments[market.IndexFund].Bars {
			ds.Instruments[market.IndexFund].Bars[day].Close = price(day)
		}
		return ConfirmedTrendFilter().Multiplier(market.NewView(ds, 280))
	}
	rising := func(day int) float64 { return 100 + float64(day) }
	for name, test := range map[string]struct {
		price func(day int) float64
		want  float64
	}{
		"rising":                      {rising, 1},
		"sudden drop in a rising one": {func(day int) float64 { return rising(day) - 200*float64(day/279) }, 1},
		"long decline":                {func(day int) float64 { return 500 - float64(day) }, 0.5},
		"recovery in a long decline":  {func(day int) float64 { return 500 - float64(day) + 300*float64(day/279) }, 1},
	} {
		if got := at(test.price); got != test.want {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestInsuredPortfolioParksIdleMoneyInTheDollarFund(t *testing.T) {
	parked := func(insurance ExposureFilter, listed bool) map[string]float64 {
		ds, portfolio := anchoredSample(100)
		portfolio.Insurance, portfolio.IdleFund = insurance, market.DollarFund
		if listed {
			index := ds.Instruments[market.IndexFund]
			ds.Instruments[market.DollarFund] = &market.Instrument{Code: market.DollarFund, FirstDay: index.FirstDay, Bars: slices.Clone(index.Bars)}
		}
		return portfolio.Targets(market.NewView(ds, 280))
	}
	if got := parked(steadyFilter(0.5), true)[market.DollarFund]; math.Abs(got-0.48) > 1e-9 {
		t.Errorf("half invested, %v in the fund", got)
	}
	if _, held := parked(nil, true)[market.DollarFund]; held {
		t.Error("a fully invested portfolio still buys the fund")
	}
	if _, held := parked(steadyFilter(0.5), false)[market.DollarFund]; held {
		t.Error("buys the fund before it is listed")
	}
}
