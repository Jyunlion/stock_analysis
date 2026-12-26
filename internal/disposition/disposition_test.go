package disposition

import (
	"math"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func sample() *market.Dataset {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"0050": {Code: "0050"}, "1111": {Code: "1111"}}}
	for i, date := 0, market.Date(20200101).Time(); i < 60; date = date.AddDate(0, 0, 1) {
		if date.Weekday() == 0 || date.Weekday() == 6 {
			continue
		}
		ds.Days = append(ds.Days, market.DateOf(date))
		price := 100 + float64(i)
		ds.Instruments["1111"].Bars = append(ds.Instruments["1111"].Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1e8})
		ds.Instruments["0050"].Bars = append(ds.Instruments["0050"].Bars, market.Bar{Open: 50, High: 50, Low: 50, Close: 50, Turnover: 1e8})
		i++
	}
	return ds
}

func notice(announced, from, to market.Date) market.Notice {
	return market.Notice{Code: "1111", Announced: announced, From: from, To: to}
}

func TestConsecutivePeriodsOfAStockAreOneEvent(t *testing.T) {
	ds := sample()
	events := Events(ds, []market.Notice{notice(20200110, 20200113, 20200117), notice(20200103, 20200106, 20200110), notice(20200220, 20200221, 20200225)})
	if len(events) != 2 || ds.Days[events[0].Start] != 20200106 || ds.Days[events[0].Last] != 20200117 || ds.Days[events[1].Start] != 20200221 {
		t.Fatalf("%+v", events)
	}
}

func TestPeriodAnnouncedAfterTheFirstEndsIsASeparateEvent(t *testing.T) {
	ds := sample()
	events := Events(ds, []market.Notice{notice(20200103, 20200106, 20200110), notice(20200113, 20200114, 20200120)})
	if len(events) != 2 || ds.Days[events[0].Last] != 20200110 || ds.Days[events[1].Start] != 20200114 {
		t.Fatalf("the later period was known in advance: %+v", events)
	}
}

func TestUnfinishedPeriodIsNotTreatedAsOver(t *testing.T) {
	ds := sample()
	last := len(ds.Days) - 1
	events := Events(ds, []market.Notice{{Code: "1111", Announced: ds.Days[last-3], From: ds.Days[last-2], To: 20991231}})
	rule := &Strategy{Core: "0050", Events: events}
	if targets := rule.Targets(market.NewView(ds, last)); targets["1111"] != 0.1 {
		t.Fatalf("got %v for %+v", targets, events)
	}
}

func TestStrategyFundsEventsFromTheCoreAndReturnsAfterwards(t *testing.T) {
	ds := sample()
	rule := &Strategy{Core: "0050", Events: []Event{{Code: "1111", Announced: 29, Start: 30, Last: 36}}}
	for day, want := range map[int]float64{28: 0, 31: 0, 32: 0.1, 35: 0.1, 36: 0} {
		rule.held, rule.current = nil, nil
		var weights map[string]float64
		for d := 25; d <= day; d++ {
			if targets := rule.Targets(market.NewView(ds, d)); targets != nil {
				weights = targets
			}
		}
		if math.Abs(weights["1111"]-want) > 1e-9 || math.Abs(weights["0050"]-(1-want)) > 1e-9 {
			t.Errorf("after day %d: %v", day, weights)
		}
	}
}
