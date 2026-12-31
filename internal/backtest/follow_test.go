package backtest

import (
	"fmt"
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func manyStocks(count int, change func(code string, bars []market.Bar)) *market.Dataset {
	var items []*market.Instrument
	for n := range count {
		code := fmt.Sprint(1101 + n)
		in := &market.Instrument{Code: code, Bars: bars(flat(10, 9)...)}
		if change != nil {
			change(code, in.Bars)
		}
		items = append(items, in)
	}
	return dataset(items...)
}

func evenly(count int, weight float64) map[string]float64 {
	targets := map[string]float64{}
	for n := range count {
		targets[fmt.Sprint(1101+n)] = weight
	}
	return targets
}

func followed(follow bool) Config {
	c := config(Costs{})
	c.MinTradeRate, c.TrackTargets, c.Limits = 0.01, follow, Limits{MaxPositions: 50, MaxWeight: 1, MaxETFWeight: 1}
	return c
}

func stockValue(result Result) float64 {
	total := 0.0
	for _, held := range result.Holdings {
		total += held.Units * held.Price
	}
	return total / finalEquity(result)
}

func TestHalvingManySmallPositionsActuallySellsThem(t *testing.T) {
	strategy := byDate{days[0]: evenly(30, 0.0107), days[1]: evenly(30, 0.0067)}
	if got := stockValue(run(t, manyStocks(30, nil), strategy, followed(true))); math.Abs(got-30*0.0067) > 0.001 {
		t.Errorf("stocks are %.3f of the account, want about %.3f", got, 30*0.0067)
	}
	if got := stockValue(run(t, manyStocks(30, nil), strategy, followed(false))); math.Abs(got-30*0.0107) > 0.001 {
		t.Errorf("the original rule changed: stocks are %.3f of the account", got)
	}
}

func TestSmallTargetsAreBoughtWhenFollowingTargets(t *testing.T) {
	for _, weight := range []float64{0.0067, 0.0099, 0.01, 0.0101} {
		result := run(t, manyStocks(30, nil), byDate{days[0]: evenly(30, weight)}, followed(true))
		if len(result.Holdings) != 30 {
			t.Errorf("weight %v fills %d of 30 stocks", weight, len(result.Holdings))
		}
	}
}

func TestSmallDriftIsStillLeftAlone(t *testing.T) {
	strategy := byDate{days[0]: evenly(30, 0.0107), days[1]: evenly(30, 0.0090)}
	if result := run(t, manyStocks(30, nil), strategy, followed(true)); result.Trades != 30 {
		t.Errorf("%d trades, want only the first 30 buys", result.Trades)
	}
}

func TestShortCashIsSharedInsteadOfGoingToTheLowestCodes(t *testing.T) {
	c := followed(true)
	c.Costs = DefaultCosts()
	result := run(t, manyStocks(10, nil), byDate{days[0]: evenly(10, 0.1)}, c)
	if len(result.Holdings) != 10 {
		t.Fatalf("holds %d stocks", len(result.Holdings))
	}
	least, most := math.Inf(1), 0.0
	for _, held := range result.Holdings {
		least, most = min(least, held.Units), max(most, held.Units)
	}
	if most-least > most*0.01 {
		t.Errorf("shares between %v and %v", least, most)
	}
}

func TestTrimBlockedByTheLimitIsRetriedTheNextDay(t *testing.T) {
	ds := manyStocks(2, func(code string, bars []market.Bar) {
		if code == "1101" {
			for day := 2; day < len(bars); day++ {
				bars[day] = market.Bar{Open: 9, High: 9, Low: 9, Close: 9, Turnover: 1e8}
			}
		}
	})
	strategy := byDate{days[0]: {"1101": 0.4}, days[1]: {"1101": 0.2}}
	sold := func(follow bool) []Fill {
		var fills []Fill
		for _, fill := range run(t, ds, strategy, followed(follow)).Fills {
			if fill.Units < 0 {
				fills = append(fills, fill)
			}
		}
		return fills
	}
	got := sold(true)
	if len(got) != 1 || got[0].Date != days[3] || got[0].Units != math.Trunc(got[0].Units) {
		t.Errorf("sold %v", got)
	}
	if got := sold(false); len(got) != 0 {
		t.Errorf("the original rule changed: sold %v", got)
	}
}
