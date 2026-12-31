package model

import (
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func withIndex(ds *market.Dataset, daily float64) *market.Dataset {
	index := &market.Instrument{Code: market.IndexFund, Shares: []market.ShareCount{{Date: ds.Days[0], Issued: 1e9}}}
	for day := range ds.Days {
		price := 50 * math.Pow(1+daily, float64(day))
		index.Bars = append(index.Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1e9})
	}
	ds.Instruments[market.IndexFund] = index
	return ds
}

func trending(stocks, index float64) *market.Dataset {
	ds := withIndex(syntheticMarket(300), index)
	for code, in := range ds.Instruments {
		if code == market.IndexFund {
			continue
		}
		for day := range in.Bars {
			in.Bars[day].Close = 100 * math.Pow(1+stocks, float64(day))
		}
	}
	return ds
}

func stateAt(ds *market.Dataset, day int) MarketState {
	models := &WalkForward{Universe: smallConfig().Universe}
	return models.MarketState(market.NewView(ds, day))
}

func TestMarketStateDescribesTrendBreadthAndLeadership(t *testing.T) {
	for _, test := range []struct {
		name          string
		stocks, index float64
		want          MarketState
	}{
		{"broad rally led by small stocks", 0.004, 0.002, MarketState{High, High, High, Low}},
		{"only the index rises", -0.001, 0.0005, MarketState{Middle, Low, Low, Low}},
		{"everything falls together", -0.001, -0.001, MarketState{Low, Low, Middle, Low}},
	} {
		if got := stateAt(trending(test.stocks, test.index), 280); got != test.want {
			t.Errorf("%s: got %v, want %v", test.name, got, test.want)
		}
	}
}

func TestMarketStateIsNeutralWithoutIndexHistory(t *testing.T) {
	if got := stateAt(syntheticMarket(300), 280); got != (MarketState{Middle, Middle, Middle, Middle}) {
		t.Fatalf("got %v", got)
	}
}

func TestLevelsKeepBothLimitsInTheMiddle(t *testing.T) {
	for value, want := range map[float64]Level{0.99: Low, 1: Middle, 1.1: Middle, 1.11: High} {
		if got := levelOf(value, 1, 1.1); got != want {
			t.Errorf("%v: got %v, want %v", value, got, want)
		}
	}
}

func TestMarketAwareModelIgnoresFutureDataAndLoads(t *testing.T) {
	config := smallConfig()
	config.Features = MarketAwareConfig().Features
	clean, corrupted := withIndex(syntheticMarket(560), 0.001), withIndex(syntheticMarket(560), 0.001)
	for i := range corrupted.Instruments[market.IndexFund].Bars {
		corrupted.Instruments[market.IndexFund].Flows = append(corrupted.Instruments[market.IndexFund].Flows, market.Flow{Date: corrupted.Days[i]})
	}
	corruptFrom(corrupted, clean.IndexOnOrAfter(20220101))
	want, err := Train(clean, config, 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Train(corrupted, config, 2022, 2022)
	if err != nil || !reflect.DeepEqual(want.Members, got.Members) {
		t.Fatalf("models changed with data from the predicted year: %v", err)
	}
	path := filepath.Join(t.TempDir(), "models.gob")
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || !slices.Equal(loaded.Features, config.Features) {
		t.Fatalf("round trip failed: %v", err)
	}
	day := clean.IndexOnOrAfter(20220101)
	section := extract(market.NewView(clean, day), config.Universe, config.Features)
	if len(section.Rows) == 0 || len(section.Rows[0]) != len(config.Features) {
		t.Fatalf("rows do not match %d features", len(config.Features))
	}
}
