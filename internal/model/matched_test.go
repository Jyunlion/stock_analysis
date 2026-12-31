package model

import (
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type steadyTargets map[string]float64

func (s steadyTargets) Targets(market.View) map[string]float64 { return s }

func TestMatchedPortfolioHoldsTheSameAmountOfStockInTheIndex(t *testing.T) {
	got := ExposureMatched{steadyTargets{"2330": 0.3, "1101": 0.2, market.DollarFund: 0.48}}.Targets(market.View{})
	if len(got) != 2 || math.Abs(got[market.IndexFund]-0.5) > 1e-9 || got[market.DollarFund] != 0.48 {
		t.Errorf("matched %v", got)
	}
	if got := (ExposureMatched{steadyTargets(nil)}).Targets(market.View{}); got != nil {
		t.Errorf("trades on a day without a decision: %v", got)
	}
}
