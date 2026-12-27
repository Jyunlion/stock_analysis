package model

import (
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestBreadthFilterFollowsMostStocksInsteadOfTheIndex(t *testing.T) {
	filter := BreadthFilter{Universe: smallConfig().Universe, AverageDays: trendDays, WeakExposure: 0.5}
	for name, test := range map[string]struct {
		stocks, index float64
		want          float64
	}{
		"only the index rises": {-0.001, 0.002, 0.5},
		"only the index falls": {0.001, -0.002, 1},
	} {
		view := market.NewView(trending(test.stocks, test.index), 280)
		if got := filter.Multiplier(view); got != test.want {
			t.Errorf("%s: got %v, want %v", name, got, test.want)
		}
	}
}

func TestBreadthFilterStaysInvestedWithoutHistory(t *testing.T) {
	filter := BreadthFilter{Universe: smallConfig().Universe, AverageDays: trendDays, WeakExposure: 0.5}
	if got := filter.Multiplier(market.NewView(trending(-0.001, -0.001), 100)); got != 1 {
		t.Fatalf("got %v", got)
	}
}
