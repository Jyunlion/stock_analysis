package model

import (
	"math"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	QuietTurnover   = 5_000_000
	overlappedWeeks = 4
)

type RankingWeek struct {
	Decided            market.Date
	Usual, Quiet       float64
	HasUsual, HasQuiet bool
}

func RankingSkill(ds *market.Dataset, models *WalkForward, from, to market.Date) []RankingWeek {
	var days []int
	for day := ds.IndexOnOrAfter(from); day+1+SelectionDays <= ds.IndexOnOrBefore(to); day++ {
		if !ds.Days[day].SameWeek(ds.Days[day+1]) {
			days = append(days, day)
		}
	}
	usual, wide := *models, *models
	usual.Universe = market.DefaultUniverse()
	wide.Universe = market.DefaultUniverse()
	wide.Universe.MinMedianTurnover = QuietTurnover
	weeks := make([]RankingWeek, len(days))
	each(len(days), func(i int) {
		view := market.NewView(ds, days[i])
		week := RankingWeek{Decided: ds.Days[days[i]]}
		week.Usual, week.HasUsual = rankWeightedReturn(ds, usual.Rank(view), days[i])
		week.Quiet, week.HasQuiet = rankWeightedReturn(ds, quietOnly(view, wide.Rank(view)), days[i])
		weeks[i] = week
	})
	return weeks
}

func quietOnly(view market.View, codes []string) []string {
	usual := market.DefaultUniverse()
	var quiet []string
	for _, code := range codes {
		if view.MedianTurnover(code, usual.TurnoverDays) < usual.MinMedianTurnover {
			quiet = append(quiet, code)
		}
	}
	return quiet
}

func rankWeightedReturn(ds *market.Dataset, ranked []string, day int) (float64, bool) {
	half := len(ranked) / 2
	if half == 0 {
		return 0, false
	}
	total, weights := 0.0, float64(half*(half+1))/2
	for place, code := range ranked[:half] {
		value, _ := forwardReturn(ds, code, day+1, day+1+SelectionDays)
		total += value * float64(half-place) / weights
	}
	return total, true
}

func MeanWithT(values []float64) (mean, t float64) {
	if len(values) == 0 {
		return 0, 0
	}
	count := float64(len(values))
	mean = average(values)
	variance := 0.0
	for lag := 0; lag <= min(overlappedWeeks, len(values)-1); lag++ {
		covariance := 0.0
		for i := lag; i < len(values); i++ {
			covariance += (values[i] - mean) * (values[i-lag] - mean) / count
		}
		if lag > 0 {
			covariance *= 2 * (1 - float64(lag)/(overlappedWeeks+1))
		}
		variance += covariance
	}
	if variance <= 0 {
		return mean, 0
	}
	return mean, mean / math.Sqrt(variance/count)
}
