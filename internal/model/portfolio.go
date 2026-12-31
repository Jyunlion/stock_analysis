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
	section := extract(view, w.Universe, w.Features)
	return rankedCodes(section.Codes, w.scores(section.Rows, year))
}

type Score struct {
	Code  string
	Value float64
}

func (w *WalkForward) ScoresOf(view market.View, year int) []Score {
	section := extract(view, w.Universe, w.Features)
	values := w.scores(section.Rows, year)
	byCode := map[string]float64{}
	for i, code := range section.Codes {
		byCode[code] = values[i]
	}
	var scores []Score
	for _, code := range rankedCodes(section.Codes, values) {
		scores = append(scores, Score{code, byCode[code]})
	}
	return scores
}

func (w *WalkForward) scores(rows [][]float32, year int) []float64 {
	scores := make([]float64, len(rows))
	members := w.Members[year]
	predictions := make([][]float64, len(members))
	each(len(members), func(i int) { predictions[i] = standardize(members[i].Predict(rows)) })
	for _, values := range predictions {
		for i, value := range values {
			scores[i] += value
		}
	}
	return scores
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

type ExposureFilter interface {
	Multiplier(view market.View) float64
}

type TrendFilter struct {
	Code         string
	AverageDays  int
	WeakExposure float64
	FallingDays  int
}

func DefaultTrendFilter() TrendFilter {
	return TrendFilter{Code: market.IndexFund, AverageDays: 200, WeakExposure: 0.5}
}

func ConfirmedTrendFilter() TrendFilter {
	filter := DefaultTrendFilter()
	filter.FallingDays = 20
	return filter
}

func (f TrendFilter) Multiplier(view market.View) float64 {
	if f.AverageDays == 0 {
		return 1
	}
	closes, ok := view.AdjustedCloses(f.Code, f.AverageDays+f.FallingDays)
	if !ok {
		return 1
	}
	latest := average(closes[f.FallingDays:])
	falling := f.FallingDays == 0 || latest < average(closes[:f.AverageDays])
	if closes[len(closes)-1] < latest && falling {
		return f.WeakExposure
	}
	return 1
}

type Core struct {
	Code      string
	MaxWeight float64
}

type Portfolio struct {
	Ranker         Ranker
	Positions      int
	KeepRank       int
	MaxPerIndustry int
	Tranches       int
	Exposure       float64
	Filter         ExposureFilter
	Core           Core
	tranches       []tranche
	next           int
}

type tranche struct {
	held       map[string]bool
	multiplier float64
}

func NewPortfolio(ranker Ranker) *Portfolio {
	return &Portfolio{Ranker: ranker, Positions: 10, KeepRank: 60, Exposure: 0.8, Filter: DefaultTrendFilter(), Core: Core{Code: market.IndexFund, MaxWeight: 0.2}}
}

func (p *Portfolio) Targets(view market.View) map[string]float64 {
	p.refresh(view)
	targets := map[string]float64{}
	add := func(code string, weight float64) {
		if share := weight / float64(len(p.tranches)); share > 1e-9 {
			targets[code] += share
		}
	}
	for _, part := range p.tranches {
		for _, code := range slices.Sorted(maps.Keys(part.held)) {
			add(code, p.Exposure*part.multiplier/float64(p.Positions))
		}
		add(p.Core.Code, min(p.Core.MaxWeight, 1-p.Exposure)*part.multiplier)
	}
	return targets
}

func (p *Portfolio) Held() []string {
	if p.tranches == nil {
		return []string{}
	}
	return codesIn(p.latestTranche().held)
}

func (p *Portfolio) Hold(codes []string) { p.latestTranche().held = setOf(codes) }

func (p *Portfolio) latestTranche() *tranche {
	return &p.tranches[(p.next+len(p.tranches)-1)%len(p.tranches)]
}

func codesIn(held map[string]bool) []string {
	return append([]string{}, slices.Sorted(maps.Keys(held))...)
}

func setOf(codes []string) map[string]bool {
	set := make(map[string]bool, len(codes))
	for _, code := range codes {
		set[code] = true
	}
	return set
}

func (p *Portfolio) DecidesDaily() bool { return p.Tranches > 1 }

func (p *Portfolio) refresh(view market.View) {
	ranked, multiplier := p.Ranker.Rank(view), 1.0
	if p.Filter != nil {
		multiplier = p.Filter.Multiplier(view)
	}
	if p.tranches == nil {
		p.tranches = make([]tranche, max(1, p.Tranches))
		for i := range p.tranches {
			p.tranches[i] = tranche{p.choose(view, ranked, nil), multiplier}
		}
		return
	}
	p.tranches[p.next] = tranche{p.choose(view, ranked, p.tranches[p.next].held), multiplier}
	p.next = (p.next + 1) % len(p.tranches)
}

func (p *Portfolio) choose(view market.View, ranked []string, held map[string]bool) map[string]bool {
	chosen, sameIndustry := map[string]bool{}, map[string]int{}
	for _, code := range ranked[:min(p.KeepRank, len(ranked))] {
		if held[code] {
			chosen[code] = true
			sameIndustry[view.Industry(code)]++
		}
	}
	for _, code := range ranked {
		if len(chosen) >= p.Positions {
			break
		}
		industry := view.Industry(code)
		if chosen[code] || p.MaxPerIndustry > 0 && industry != "" && sameIndustry[industry] >= p.MaxPerIndustry {
			continue
		}
		chosen[code] = true
		sameIndustry[industry]++
	}
	return chosen
}
