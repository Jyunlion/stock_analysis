package market

import (
	"math"
	"reflect"
	"testing"
)

func sampleDays() []Date {
	return []Date{20240104, 20240105, 20240108, 20240109, 20240110, 20240111, 20240112}
}

func flatBars(closes ...float64) []Bar {
	bars := make([]Bar, len(closes))
	for i, c := range closes {
		if c > 0 {
			bars[i] = Bar{Open: c, High: c, Low: c, Close: c, Turnover: 50_000_000}
		}
	}
	return bars
}

func TestRevenueAvailableOnIsTradingDayAfterDeadline(t *testing.T) {
	got, ok := RevenueAvailableOn(sampleDays(), 202312)
	if !ok || got != 20240111 {
		t.Fatalf("got %v %v", got, ok)
	}
	if _, ok := RevenueAvailableOn(sampleDays(), 202401); ok {
		t.Fatal("revenue past the calendar must be unavailable")
	}
}

func TestRevenueDeadlineOnHolidayMovesToNextTradingDay(t *testing.T) {
	days := []Date{20240205, 20240215, 20240216}
	if got, _ := RevenueAvailableOn(days, 202401); got != 20240216 {
		t.Fatalf("got %v", got)
	}
}

func TestViewHidesRevenueAndFlowsFromTheFuture(t *testing.T) {
	ds := &Dataset{Days: sampleDays(), Instruments: map[string]*Instrument{"2330": {
		Code: "2330", Bars: flatBars(1, 1, 1, 1, 1, 1, 1),
		Revenues: []Revenue{{Month: 202312, Amount: 5, AvailableOn: 20240111}},
		Flows:    []Flow{{Date: 20240104, Foreign: 1}, {Date: 20240109, Foreign: 2}, {Date: 20240110, Foreign: 3}},
	}}}
	view := NewView(ds, 3)
	if len(view.Revenues("2330")) != 0 {
		t.Fatal("revenue leaked before its publication")
	}
	if flows := view.Flows("2330", 5); len(flows) != 2 || flows[1].Foreign != 2 {
		t.Fatalf("flows = %+v", flows)
	}
	if len(NewView(ds, 5).Revenues("2330")) != 1 {
		t.Fatal("revenue missing after its publication")
	}
}

func TestAdjustedClosesRemoveDividendGapAndCarrySuspendedDays(t *testing.T) {
	ds := &Dataset{Days: sampleDays(), Instruments: map[string]*Instrument{"2330": {
		Code: "2330", Bars: flatBars(100, 100, 0, 90, 99, 99, 99),
		Actions: []Action{{Date: 20240109, PrevClose: 100, Reference: 90}},
	}}}
	got, ok := NewView(ds, 4).AdjustedCloses("2330", 5)
	want := []float64{90, 90, 90, 90, 99}
	if !ok {
		t.Fatal("closes unavailable")
	}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	before, _ := NewView(ds, 2).AdjustedCloses("2330", 3)
	if !reflect.DeepEqual(before, []float64{100, 100, 100}) {
		t.Fatalf("future dividend leaked: %v", before)
	}
}

func TestUniverseUsesSharesAndPricesKnownThatDay(t *testing.T) {
	ds := &Dataset{Days: sampleDays(), Instruments: map[string]*Instrument{
		"1111": {Code: "1111", Bars: flatBars(10, 10, 10, 10), Shares: []ShareCount{{20240104, 100}}, DelistedOn: 20240110},
		"2222": {Code: "2222", Bars: flatBars(10, 10, 10, 10, 10, 10, 10), Shares: []ShareCount{{20240104, 50}, {20240111, 900}}},
		"3333": {Code: "3333", Bars: flatBars(10, 10, 10, 10, 10, 10, 10), Shares: []ShareCount{{20240104, 60}}},
		"0050": {Code: "0050", Bars: flatBars(10, 10, 10, 10, 10, 10, 10), Shares: []ShareCount{{20240104, 999}}},
	}}
	rule := UniverseRule{MaxRank: 2, MinMedianTurnover: 1, TurnoverDays: 2, MinHistoryDays: 1}
	if got := NewView(ds, 2).Universe(rule); !reflect.DeepEqual(got, []string{"1111", "3333"}) {
		t.Fatalf("early universe = %v", got)
	}
	if got := NewView(ds, 5).Universe(rule); !reflect.DeepEqual(got, []string{"2222", "3333"}) {
		t.Fatalf("late universe = %v", got)
	}
	rule.MaxRank = 0
	if got := NewView(ds, 2).Universe(rule); !reflect.DeepEqual(got, []string{"1111", "3333", "2222"}) {
		t.Fatalf("universe without a rank limit = %v", got)
	}
}

func TestPriceLimitsFollowTickSizeAndEra(t *testing.T) {
	cases := []struct {
		reference float64
		date      Date
		etf       bool
		down, up  float64
	}{
		{100, 20240105, false, 90, 110},
		{100, 20150529, false, 93, 107},
		{33.35, 20240105, false, 30.05, 36.65},
		{48, 20240105, true, 43.2, 52.8},
		{1234, 20270702, false, 1115, 1355},
		{1234, 20270705, false, 1111, 1357},
	}
	for _, c := range cases {
		down, up := PriceLimits(c.reference, c.date, c.etf)
		if math.Abs(down-c.down) > 1e-6 || math.Abs(up-c.up) > 1e-6 {
			t.Errorf("%v: got %v %v", c, down, up)
		}
	}
}
