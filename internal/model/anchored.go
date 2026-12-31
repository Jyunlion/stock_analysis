package model

import (
	"cmp"
	"maps"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const cashBuffer = 0.02

type AnchoredPortfolio struct {
	Ranker        Ranker
	IndexSize     int
	GiantShare    float64
	Positions     int
	KeepRank      int
	SwingDays     int
	MaxSwingRatio float64
	Insurance     ExposureFilter
	IdleFund      string
	held          map[string]bool
}

func NewAnchoredPortfolio(ranker Ranker) *AnchoredPortfolio {
	return &AnchoredPortfolio{Ranker: ranker, IndexSize: 50, GiantShare: 0.05, Positions: 30, KeepRank: 100, SwingDays: 240, MaxSwingRatio: 0.9}
}

func NewInsuredPortfolio(ranker Ranker) *AnchoredPortfolio {
	portfolio := NewAnchoredPortfolio(ranker)
	portfolio.Insurance = ConfirmedTrendFilter()
	portfolio.IdleFund = market.DollarFund
	return portfolio
}

func (p *AnchoredPortfolio) DecidesDaily() bool { return false }

func (p *AnchoredPortfolio) Held() []string { return codesIn(p.held) }

func (p *AnchoredPortfolio) Hold(codes []string) { p.held = setOf(codes) }

func (p *AnchoredPortfolio) Targets(view market.View) map[string]float64 {
	ranked := p.Ranker.Rank(view)
	targets := p.Giants(view, ranked)
	rest := 1.0
	for _, code := range slices.Sorted(maps.Keys(targets)) {
		rest -= targets[code]
	}
	p.held = p.choose(slices.DeleteFunc(slices.Clone(ranked), func(code string) bool { return targets[code] > 0 }))
	for code := range p.held {
		targets[code] = rest / float64(p.Positions)
	}
	exposure := p.exposure(view, targets)
	if p.Insurance != nil {
		exposure = min(exposure, p.Insurance.Multiplier(view))
	}
	invested := 0.0
	for _, code := range slices.Sorted(maps.Keys(targets)) {
		targets[code] *= exposure
		invested += targets[code]
	}
	if idle := 1 - invested - cashBuffer; idle > 0 && p.idleFundTrades(view) {
		targets[p.IdleFund] = idle
	}
	return targets
}

func (p *AnchoredPortfolio) idleFundTrades(view market.View) bool {
	_, ok := view.AdjustedCloses(p.IdleFund, 1)
	return ok
}

func (p *AnchoredPortfolio) Giants(view market.View, codes []string) map[string]float64 {
	sizes := map[string]float64{}
	for _, code := range codes {
		if size, ok := view.MarketCap(code); ok {
			sizes[code] = size
		}
	}
	largest := slices.SortedFunc(maps.Keys(sizes), func(a, b string) int {
		return cmp.Or(cmp.Compare(sizes[b], sizes[a]), cmp.Compare(a, b))
	})
	largest = largest[:min(p.IndexSize, len(largest))]
	total := 0.0
	for _, code := range largest {
		total += sizes[code]
	}
	giants := map[string]float64{}
	for _, code := range largest {
		if share := sizes[code] / total; share > p.GiantShare {
			giants[code] = share
		}
	}
	return giants
}

func (p *AnchoredPortfolio) choose(ranked []string) map[string]bool {
	chosen := map[string]bool{}
	for _, code := range ranked[:min(p.KeepRank, len(ranked))] {
		if p.held[code] {
			chosen[code] = true
		}
	}
	for _, code := range ranked {
		if len(chosen) >= p.Positions {
			break
		}
		chosen[code] = true
	}
	return chosen
}

func (p *AnchoredPortfolio) exposure(view market.View, targets map[string]float64) float64 {
	index, ok := view.AdjustedCloses(market.IndexFund, p.SwingDays+1)
	if !ok {
		return 1
	}
	path := make([]float64, p.SwingDays+1)
	path[0] = 1
	changes := make([]float64, p.SwingDays)
	for _, code := range slices.Sorted(maps.Keys(targets)) {
		closes, ok := view.AdjustedCloses(code, p.SwingDays+1)
		if !ok {
			continue
		}
		for day := range changes {
			changes[day] += targets[code] * (closes[day+1]/closes[day] - 1)
		}
	}
	for day, change := range changes {
		path[day+1] = path[day] * (1 + change)
	}
	mine, _ := dailyChanges(path)
	reference, _ := dailyChanges(index)
	if mine == 0 {
		return 1
	}
	return min(1, p.MaxSwingRatio*reference/mine)
}
