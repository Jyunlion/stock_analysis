package archive

import (
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func haltedStock(before, after, open float64) *market.Dataset {
	in := &market.Instrument{Code: "1111", Shares: []market.ShareCount{{Date: 20090105, Issued: 1000}, {Date: 20090116, Issued: after}}}
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"1111": in}}
	for day := market.Date(20090105); day <= 20090116; day++ {
		ds.Days = append(ds.Days, day)
		bar := market.Bar{}
		if day <= 20090106 {
			bar = market.Bar{Open: before, High: before, Low: before, Close: before}
		} else if day >= 20090114 {
			bar = market.Bar{Open: open, High: open, Low: open, Close: open}
		}
		in.Bars = append(in.Bars, bar)
	}
	return ds
}

func TestReductionsAreInferredFromHaltAndCancelledShares(t *testing.T) {
	cases := []struct {
		name                      string
		before, after, open, want float64
	}{
		{"loss offset", 6, 500, 12.5, 12},
		{"cash refund", 50, 800, 60.5, 60},
		{"shares issued at the same time", 6, 800, 12.84, 12},
		{"reference outside the price limit", 26.8, 400, 27.9, 30},
		{"unchanged shares", 50, 1000, 40, 0},
		{"new shares", 50, 1100, 45, 0},
	}
	for _, c := range cases {
		ds := haltedStock(c.before, c.after, c.open)
		inferReductions(ds, 20110101)
		actions := ds.Instruments["1111"].Actions
		if c.want == 0 {
			if len(actions) != 0 {
				t.Errorf("%s: unexpected %+v", c.name, actions)
			}
			continue
		}
		if len(actions) != 1 || actions[0].Date != 20090114 || actions[0].PrevClose != c.before || math.Abs(actions[0].Reference-c.want) > 1e-9 {
			t.Errorf("%s: %+v", c.name, actions)
		}
	}
}

func TestInferenceLeavesOfficialPeriodAlone(t *testing.T) {
	ds := haltedStock(6, 500, 12.5)
	inferReductions(ds, 20090101)
	if actions := ds.Instruments["1111"].Actions; len(actions) != 0 {
		t.Fatalf("unexpected %+v", actions)
	}
}

func TestReductionUsesTheSmallestShareCountAroundTheHalt(t *testing.T) {
	ds := haltedStock(6, 500, 12.5)
	in := ds.Instruments["1111"]
	in.Shares = []market.ShareCount{{Date: 20090105, Issued: 1000}, {Date: 20090113, Issued: 500}, {Date: 20090116, Issued: 900}}
	inferReductions(ds, 20110101)
	if len(in.Actions) != 1 || math.Abs(in.Actions[0].Reference-12) > 1e-9 {
		t.Fatalf("got %+v", in.Actions)
	}
}

func TestJumpAfterLongHaltNeedsLiquidStock(t *testing.T) {
	for _, c := range []struct {
		turnover float64
		want     int
	}{{1e8, 1}, {1e5, 0}} {
		in := &market.Instrument{Code: "1111", Shares: []market.ShareCount{{Date: 20090101, Issued: 1000}}}
		ds := &market.Dataset{Instruments: map[string]*market.Instrument{"1111": in}}
		for day := market.Date(20090101); day <= 20090131; day++ {
			bar := market.Bar{Open: 10, High: 10, Low: 10, Close: 10, Turnover: c.turnover}
			if day > 20090121 {
				bar = market.Bar{}
			}
			if day == 20090131 {
				bar = market.Bar{Open: 16.05, High: 16.05, Low: 15, Close: 15, Turnover: c.turnover}
			}
			ds.Days, in.Bars = append(ds.Days, day), append(in.Bars, bar)
		}
		inferReductions(ds, 20110101)
		if len(in.Actions) != c.want || c.want == 1 && math.Abs(in.Actions[0].Reference-15) > 1e-9 {
			t.Errorf("turnover %v: %+v", c.turnover, in.Actions)
		}
	}
}
