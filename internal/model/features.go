package model

import (
	"math"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	historyDays   = 240
	flowDays      = 60
	neutralRank   = 0.5
	maxRevenueLag = 3
	maxBookLag    = 5
	oneYear       = 10000
	marginWeeks   = 4
	maxMarginLag  = 5
)

var FeatureNames = []string{
	"return_5", "return_20", "return_60", "return_120", "return_240_skip_20",
	"distance_to_high_240", "distance_to_mean_60", "volatility_20", "volatility_120", "max_daily_return_20",
	"turnover_ratio_20_120", "turnover_rate_20", "market_cap",
	"foreign_flow_5", "foreign_flow_20", "foreign_flow_60",
	"trust_flow_5", "trust_flow_20", "trust_flow_60", "dealer_flow_20",
	"revenue_growth_1", "revenue_growth_3", "revenue_growth_12", "revenue_acceleration", "revenue_to_high_12", "revenue_to_price",
	"book_to_price", "equity_return", "equity_return_change", "book_growth",
	"margin_ratio", "margin_change_4w", "margin_usage", "short_to_margin",
	"trade_size_20_120", "closing_imbalance_20", "close_location_20", "daily_range_20", "price_impact_20",
}

type CrossSection struct {
	Date  market.Date
	Codes []string
	Rows  [][]float32
}

func Extract(view market.View, rule market.UniverseRule) CrossSection {
	section := CrossSection{Date: view.Date()}
	var raw [][]float64
	for _, code := range view.Universe(rule) {
		if values, ok := rawFeatures(view, code); ok {
			section.Codes = append(section.Codes, code)
			raw = append(raw, values)
		}
	}
	section.Rows = rankColumns(raw)
	return section
}

func rawFeatures(view market.View, code string) ([]float64, bool) {
	closes, ok := view.AdjustedCloses(code, historyDays+1)
	if !ok {
		return nil, false
	}
	issued, _ := view.IssuedShares(code)
	capital, _ := view.MarketCap(code)
	values := priceFeatures(closes)
	values = append(values, liquidityFeatures(view.Turnovers(code, 120), capital)...)
	values = append(values, flowFeatures(view, code, issued)...)
	values = append(values, revenueFeatures(view.Revenues(code), int(view.Date())/100, capital)...)
	values = append(values, valueFeatures(view.ValuationsBeforeToday(code), view.DateBefore(maxBookLag), capital)...)
	values = append(values, marginFeatures(view, code, issued)...)
	values = append(values, tradingFeatures(view.RecentBars(code, 120), closes[len(closes)-21:])...)
	return values, true
}

func priceFeatures(closes []float64) []float64 {
	last := len(closes) - 1
	since := func(days int) float64 { return closes[last]/closes[last-days] - 1 }
	high, sum := 0.0, 0.0
	for _, price := range closes {
		high = max(high, price)
	}
	for _, price := range closes[last-59:] {
		sum += price
	}
	shortVolatility, largest := dailyChanges(closes[last-20:])
	longVolatility, _ := dailyChanges(closes[last-120:])
	return []float64{
		since(5), since(20), since(60), since(120), closes[last-20]/closes[last-historyDays] - 1,
		closes[last] / high, closes[last] / (sum / 60), shortVolatility, longVolatility, largest,
	}
}

func dailyChanges(closes []float64) (deviation, largest float64) {
	sum, squares := 0.0, 0.0
	for i := 1; i < len(closes); i++ {
		change := closes[i]/closes[i-1] - 1
		sum += change
		squares += change * change
		largest = max(largest, change)
	}
	n := float64(len(closes) - 1)
	return math.Sqrt(max(0, squares/n-sum*sum/n/n)), largest
}

func liquidityFeatures(turnovers []float64, capital float64) []float64 {
	recent, total := 0.0, 0.0
	for i, value := range turnovers {
		total += value
		if i >= len(turnovers)-20 {
			recent += value
		}
	}
	return []float64{ratio(recent/20, total/float64(len(turnovers))), ratio(recent/20, capital), capital}
}

func flowFeatures(view market.View, code string, issued float64) []float64 {
	var foreign, trust [3]float64
	dealer := 0.0
	windows := [3]market.Date{view.DateBefore(4), view.DateBefore(19), view.DateBefore(flowDays - 1)}
	for _, flow := range view.Flows(code, flowDays) {
		for i, start := range windows {
			if flow.Date >= start {
				foreign[i] += flow.Foreign
				trust[i] += flow.Trust
			}
		}
		if flow.Date >= windows[1] {
			dealer += flow.Dealer
		}
	}
	values := append(append(foreign[:], trust[:]...), dealer)
	for i := range values {
		values[i] = ratio(values[i], issued)
	}
	return values
}

func revenueFeatures(revenues []market.Revenue, currentMonth int, capital float64) []float64 {
	missing := []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN(), math.NaN()}
	if len(revenues) < 12 || monthsBetween(revenues[len(revenues)-1].Month, currentMonth) > maxRevenueLag {
		return missing
	}
	recent := revenues[len(revenues)-12:]
	if monthsBetween(recent[0].Month, recent[11].Month) != 11 {
		return missing
	}
	growth := func(months int) float64 {
		amount, yearAgo := 0.0, 0.0
		for _, revenue := range recent[12-months:] {
			amount += revenue.Amount
			yearAgo += revenue.YearAgo
		}
		return ratio(amount, yearAgo)
	}
	high, year := 0.0, 0.0
	for _, revenue := range recent {
		high = max(high, revenue.Amount)
		year += revenue.Amount
	}
	return []float64{growth(1), growth(3), growth(12), growth(3) - growth(12), ratio(recent[11].Amount, high), ratio(year, capital)}
}

func valueFeatures(valuations []market.Valuation, oldest market.Date, capital float64) []float64 {
	missing := math.NaN()
	if len(valuations) == 0 || valuations[len(valuations)-1].Date < oldest {
		return []float64{missing, missing, missing, missing}
	}
	latest := valuations[len(valuations)-1]
	profitability := latest.Earnings / latest.Book
	values := []float64{ratio(latest.Book, capital), profitability, missing, missing}
	later := sort.Search(len(valuations), func(i int) bool { return valuations[i].Date > latest.Date-oneYear })
	if later > 0 {
		past := valuations[later-1]
		values[2] = profitability - past.Earnings/past.Book
		values[3] = latest.Book / past.Book
	}
	return values
}

func marginFeatures(view market.View, code string, issued float64) []float64 {
	missing := []float64{math.NaN(), math.NaN(), math.NaN(), math.NaN()}
	margins := view.MarginsBeforeToday(code, marginWeeks+1)
	if len(margins) == 0 || margins[len(margins)-1].Date < view.DateBefore(maxMarginLag) {
		return missing
	}
	latest, change := margins[len(margins)-1], math.NaN()
	if len(margins) == marginWeeks+1 {
		change = ratio(latest.Long-margins[0].Long, issued)
	}
	return []float64{ratio(latest.Long, issued), change, ratio(latest.Long, latest.Limit), ratio(latest.Short, latest.Long)}
}

func tradingFeatures(bars []market.Bar, closes []float64) []float64 {
	var size, longSize, imbalance, location, dayRange, impact average
	recent := len(bars) - 20
	for i, bar := range bars {
		if !bar.Traded() || bar.Trades <= 0 {
			continue
		}
		longSize.add(bar.Turnover / bar.Trades)
		if i < recent {
			continue
		}
		size.add(bar.Turnover / bar.Trades)
		if quoted := bar.BidVolume + bar.AskVolume; quoted > 0 {
			imbalance.add((bar.BidVolume - bar.AskVolume) / quoted)
		}
		if bar.High > bar.Low {
			location.add((bar.Close - bar.Low) / (bar.High - bar.Low))
		}
		dayRange.add(math.Log(bar.High / bar.Low))
		impact.add(math.Abs(closes[i-recent+1]/closes[i-recent]-1) / bar.Turnover)
	}
	return []float64{size.over(10) / longSize.over(60), imbalance.over(10), location.over(10), dayRange.over(10), impact.over(10)}
}

type average struct{ sum, count float64 }

func (a *average) add(value float64) { a.sum, a.count = a.sum+value, a.count+1 }

func (a *average) over(minimum float64) float64 {
	if a.count < minimum {
		return math.NaN()
	}
	return a.sum / a.count
}

func monthsBetween(from, to int) int { return (to/100-from/100)*12 + to%100 - from%100 }

func ratio(a, b float64) float64 {
	if b <= 0 {
		return math.NaN()
	}
	return a / b
}

func rankColumns(raw [][]float64) [][]float32 {
	ranked := make([][]float32, len(raw))
	for i := range ranked {
		ranked[i] = make([]float32, len(FeatureNames))
	}
	column := make([]float64, len(raw))
	for feature := range FeatureNames {
		for i, row := range raw {
			column[i] = row[feature]
		}
		for i, rank := range Ranks(column) {
			ranked[i][feature] = float32(rank)
		}
	}
	return ranked
}

func Ranks(values []float64) []float64 {
	ranks := make([]float64, len(values))
	order := make([]int, 0, len(values))
	for i, value := range values {
		ranks[i] = neutralRank
		if !math.IsNaN(value) {
			order = append(order, i)
		}
	}
	sort.Slice(order, func(a, b int) bool { return values[order[a]] < values[order[b]] })
	for start := 0; start < len(order); {
		end := start + 1
		for end < len(order) && values[order[end]] == values[order[start]] {
			end++
		}
		for _, i := range order[start:end] {
			ranks[i] = float64(start+end) / 2 / float64(len(order))
		}
		start = end
	}
	return ranks
}
