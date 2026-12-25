package model

import (
	"cmp"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type Reason struct {
	Group string
	Score float64
}

var featureGroups = []struct {
	name     string
	prefixes []string
}{
	{"momentum", []string{"return_", "distance_"}},
	{"volatility", []string{"volatility_", "max_daily_return_"}},
	{"trading", []string{"turnover_", "trade_size_", "closing_imbalance_", "close_location_", "daily_range_", "price_impact_"}},
	{"size", []string{"market_cap"}},
	{"foreign", []string{"foreign_flow_"}},
	{"trust", []string{"trust_flow_"}},
	{"dealer", []string{"dealer_flow_"}},
	{"revenue", []string{"revenue_"}},
	{"value", []string{"book_", "equity_return"}},
	{"margin", []string{"margin_", "short_to_margin"}},
}

func FeatureGroups() []string {
	names := make([]string, len(featureGroups))
	for i, group := range featureGroups {
		names[i] = group.name
	}
	return names
}

func (w *WalkForward) Explain(view market.View, year int, codes []string) map[string][]Reason {
	section := Extract(view, w.Universe)
	reasons := map[string][]Reason{}
	for i, code := range section.Codes {
		if slices.Contains(codes, code) {
			reasons[code] = w.reasonsFor(section.Rows, i, year)
		}
	}
	return reasons
}

func (w *WalkForward) reasonsFor(rows [][]float32, target, year int) []Reason {
	variants := make([][]float32, 0, len(featureGroups)+1)
	variants = append(variants, rows[target])
	for _, group := range featureGroups {
		variants = append(variants, neutralized(rows[target], group.prefixes))
	}
	members := w.Members[year]
	drops := make([][]float64, len(members))
	each(len(members), func(m int) {
		predictions := standardizeLike(members[m].Predict(variants), members[m].Predict(rows))
		for _, without := range predictions[1:] {
			drops[m] = append(drops[m], predictions[0]-without)
		}
	})
	reasons := make([]Reason, len(featureGroups))
	for g, group := range featureGroups {
		reasons[g].Group = group.name
		for _, drop := range drops {
			reasons[g].Score += drop[g] / float64(len(members))
		}
	}
	slices.SortStableFunc(reasons, func(a, b Reason) int { return cmp.Compare(b.Score, a.Score) })
	return reasons
}

func neutralized(row []float32, prefixes []string) []float32 {
	changed := slices.Clone(row)
	for i, name := range FeatureNames {
		if slices.ContainsFunc(prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) }) {
			changed[i] = neutralRank
		}
	}
	return changed
}
