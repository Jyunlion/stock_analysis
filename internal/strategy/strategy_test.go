package strategy

import (
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func rising(code string, step float64) *market.Instrument {
	in := &market.Instrument{Code: code, Shares: []market.ShareCount{{Date: 20240101, Issued: 1000}}}
	for i := range 6 {
		price := 100 + step*float64(i)
		in.Bars = append(in.Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1e8})
	}
	return in
}

func TestMomentumPicksStrongestWithEqualWeights(t *testing.T) {
	ds := &market.Dataset{
		Days: []market.Date{20240101, 20240102, 20240103, 20240104, 20240105, 20240108},
		Instruments: map[string]*market.Instrument{
			"1111": rising("1111", 1), "2222": rising("2222", 3), "3333": rising("3333", 2), "0050": rising("0050", 9),
		},
	}
	rule := Momentum{Universe: market.UniverseRule{MaxRank: 10, MinMedianTurnover: 1, TurnoverDays: 2, MinHistoryDays: 1}, Positions: 2, Lookback: 4, Skip: 1}
	targets := rule.Targets(market.NewView(ds, 5))
	if len(targets) != 2 || targets["2222"] != 0.5 || targets["3333"] != 0.5 {
		t.Fatalf("%v", targets)
	}
}

func TestBuyAndHoldBuysOnlyOnce(t *testing.T) {
	hold := &BuyAndHold{Code: market.IndexFund}
	if hold.Targets(market.View{})[market.IndexFund] != 1 || hold.Targets(market.View{}) != nil {
		t.Fatal("benchmark must buy once and then hold")
	}
}
