package model

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"sort"
	"sync"

	"github.com/jyunlion/stock_analysis/internal/gbdt"
	"github.com/jyunlion/stock_analysis/internal/market"
)

type Ranker interface {
	Rank(view market.View) []string
}

func (w *WalkForward) Covers(from, to market.Date) error {
	for year := int(from) / 10000; year <= int(to)/10000; year++ {
		if len(w.Members[year]) == 0 {
			return fmt.Errorf("no model trained for %d", year)
		}
	}
	return nil
}

func (w *WalkForward) SeedRange(first, count int) *WalkForward {
	part := &WalkForward{Features: w.Features, Universe: w.Universe, Seeds: count, Members: map[int][]*gbdt.Model{}}
	for year, members := range w.Members {
		for i, member := range members {
			if seed := i % w.Seeds; seed >= first && seed < first+count {
				part.Members[year] = append(part.Members[year], member)
			}
		}
	}
	return part
}

func (w *WalkForward) FixedYear(year int, from, to market.Date) (*WalkForward, error) {
	members := w.Members[year]
	if len(members) == 0 {
		return nil, fmt.Errorf("no model trained for %d", year)
	}
	fixed := &WalkForward{Features: w.Features, Universe: w.Universe, Seeds: w.Seeds, Members: map[int][]*gbdt.Model{}}
	for tested := int(from) / 10000; tested <= int(to)/10000; tested++ {
		fixed.Members[tested] = members
	}
	return fixed, nil
}

func (w *WalkForward) Frozen() (Ranker, int, error) {
	latest := 0
	for year := range w.Members {
		latest = max(latest, year)
	}
	if len(w.Members[latest]) == 0 {
		return nil, 0, errors.New("no trained model")
	}
	return frozenRanker{models: w, year: latest}, latest, nil
}

type frozenRanker struct {
	models *WalkForward
	year   int
}

func (f frozenRanker) Rank(view market.View) []string { return f.models.rankWith(view, f.year) }

type MemoizedRanker struct {
	ranker Ranker
	ranked sync.Map
}

func Memoize(ranker Ranker) *MemoizedRanker { return &MemoizedRanker{ranker: ranker} }

func (m *MemoizedRanker) Rank(view market.View) []string {
	if known, ok := m.ranked.Load(view.Date()); ok {
		return known.([]string)
	}
	ranked := m.ranker.Rank(view)
	m.ranked.Store(view.Date(), ranked)
	return ranked
}

func (w *WalkForward) Rank(view market.View) []string {
	return w.rankWith(view, int(view.Date())/10000)
}

func (w *WalkForward) rankWith(view market.View, year int) []string {
	section := Extract(view, w.Universe)
	scores := make([]float64, len(section.Codes))
	members := w.Members[year]
	predictions := make([][]float64, len(members))
	each(len(members), func(i int) { predictions[i] = standardize(members[i].Predict(section.Rows)) })
	for _, values := range predictions {
		for i, value := range values {
			scores[i] += value
		}
	}
	return rankedCodes(section.Codes, scores)
}

func standardize(values []float64) []float64 { return standardizeLike(values, values) }

func standardizeLike(values, population []float64) []float64 {
	n, sum, squares := float64(len(population)), 0.0, 0.0
	for _, value := range population {
		sum += value
	}
	mean := sum / n
	for _, value := range population {
		squares += (value - mean) * (value - mean)
	}
	deviation := math.Sqrt(squares / n)
	standardized := make([]float64, len(values))
	if deviation < 1e-12 {
		return standardized
	}
	for i, value := range values {
		standardized[i] = (value - mean) / deviation
	}
	return standardized
}

type RuleRanker struct {
	Universe market.UniverseRule
	Features []string
}

func MomentumAndRevenue() RuleRanker {
	return RuleRanker{
		Universe: market.DefaultUniverse(),
		Features: []string{"return_240_skip_20", "distance_to_high_240", "revenue_growth_3"},
	}
}

func (r RuleRanker) Rank(view market.View) []string {
	section := Extract(view, r.Universe)
	scores := make([]float64, len(section.Codes))
	for feature, name := range FeatureNames {
		for _, wanted := range r.Features {
			if name != wanted {
				continue
			}
			for i, row := range section.Rows {
				scores[i] += float64(row[feature])
			}
		}
	}
	return rankedCodes(section.Codes, scores)
}

func rankedCodes(codes []string, scores []float64) []string {
	order := make([]int, len(codes))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool {
		if scores[order[a]] != scores[order[b]] {
			return scores[order[a]] > scores[order[b]]
		}
		return codes[order[a]] < codes[order[b]]
	})
	ranked := make([]string, len(codes))
	for i, at := range order {
		ranked[i] = codes[at]
	}
	return ranked
}

type RiskControl interface {
	Multiplier(view market.View, held map[string]bool) float64
}

type VolatilityScale struct {
	RecentDays int
	NormalDays int
}

func DefaultVolatilityScale() VolatilityScale {
	return VolatilityScale{RecentDays: 20, NormalDays: 240}
}

func (s VolatilityScale) Multiplier(view market.View, held map[string]bool) float64 {
	basket := make([]float64, s.NormalDays)
	for _, code := range slices.Sorted(maps.Keys(held)) {
		closes, ok := view.AdjustedCloses(code, s.NormalDays+1)
		if !ok {
			continue
		}
		for i := range basket {
			basket[i] += closes[i+1]/closes[i] - 1
		}
	}
	normal, recent := deviation(basket), deviation(basket[s.NormalDays-s.RecentDays:])
	if recent <= normal {
		return 1
	}
	return normal / recent
}

func deviation(values []float64) float64 {
	sum, squares, n := 0.0, 0.0, float64(len(values))
	for _, value := range values {
		sum += value
	}
	for _, value := range values {
		squares += (value - sum/n) * (value - sum/n)
	}
	return math.Sqrt(squares / n)
}

type TrendFilter struct {
	Code         string
	AverageDays  int
	WeakExposure float64
}

func DefaultTrendFilter() TrendFilter {
	return TrendFilter{Code: "0050", AverageDays: 200, WeakExposure: 0.5}
}

func (f TrendFilter) Multiplier(view market.View, _ map[string]bool) float64 {
	closes, ok := view.AdjustedCloses(f.Code, f.AverageDays)
	if !ok {
		return 1
	}
	sum := 0.0
	for _, price := range closes {
		sum += price
	}
	if closes[len(closes)-1] < sum/float64(len(closes)) {
		return f.WeakExposure
	}
	return 1
}

type Core struct {
	Code      string
	MaxWeight float64
}

type Portfolio struct {
	Ranker    Ranker
	Positions int
	KeepRank  int
	Exposure  float64
	Risk      RiskControl
	Core      Core
	held      map[string]bool
}

func NewPortfolio(ranker Ranker) *Portfolio {
	return &Portfolio{Ranker: ranker, Positions: 10, KeepRank: 60, Exposure: 0.8, Risk: DefaultTrendFilter(), Core: Core{Code: "0050", MaxWeight: 0.2}}
}

func (p *Portfolio) Targets(view market.View) map[string]float64 {
	p.held = p.choose(p.Ranker.Rank(view))
	targets := map[string]float64{}
	multiplier := 1.0
	if p.Risk != nil {
		multiplier = p.Risk.Multiplier(view, p.held)
	}
	if weight := p.Exposure * multiplier / float64(p.Positions); weight > 0 {
		for code := range p.held {
			targets[code] = weight
		}
	}
	if weight := min(p.Core.MaxWeight, 1-p.Exposure) * multiplier; weight > 1e-9 {
		targets[p.Core.Code] = weight
	}
	return targets
}

func (p *Portfolio) choose(ranked []string) map[string]bool {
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
