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

func TestParseKeepsCommonStocksAndReadsThePeriod(t *testing.T) {
	notices, err := Parse([]byte(`{"fields":["編號","公布日期","證券代號","證券名稱","累計","處置條件","處置起迄時間"],"data":[[1,"109/01/03","1111","甲",1,"連續三次","109/01/06～109/01/10"],[2,"109/01/03","030001","權證",1,"連續三次","109/01/06～109/01/10"]]}`))
	if err != nil || len(notices) != 1 || notices[0] != (notice{"1111", 20200103, 20200106, 20200110}) {
		t.Fatalf("%+v %v", notices, err)
	}
}

func TestConsecutivePeriodsOfAStockAreOneEvent(t *testing.T) {
	ds := sample()
	events := Events(ds, []notice{{"1111", 20200110, 20200113, 20200117}, {"1111", 20200103, 20200106, 20200110}, {"1111", 20200220, 20200221, 20200225}})
	if len(events) != 2 || ds.Days[events[0].Start] != 20200106 || ds.Days[events[0].Last] != 20200117 || ds.Days[events[1].Start] != 20200221 {
		t.Fatalf("%+v", events)
	}
}

func TestPeriodAnnouncedAfterTheFirstEndsIsASeparateEvent(t *testing.T) {
	ds := sample()
	events := Events(ds, []notice{{"1111", 20200103, 20200106, 20200110}, {"1111", 20200113, 20200114, 20200120}})
	if len(events) != 2 || ds.Days[events[0].Last] != 20200110 || ds.Days[events[1].Start] != 20200114 {
		t.Fatalf("the later period was known in advance: %+v", events)
	}
}

func TestExcessCountsDividendsCostsAndPriceLimits(t *testing.T) {
	ds := sample()
	event := Event{Code: "1111", Start: 10, Last: 14}
	window := Windows()[1]
	got, ok := Excess(ds, "0050", event, window)
	if want := 125.0/115 - 1 - 0.01; !ok || math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v want %v", got, want)
	}
	stock := ds.Instruments["1111"]
	stock.Actions = []market.Action{{Date: ds.Days[20], PrevClose: 119, Reference: 118}}
	if got, _ = Excess(ds, "0050", event, window); math.Abs(got-(119.0/118*125/115-1-0.01)) > 1e-9 {
		t.Fatalf("dividend was not counted: %v", got)
	}
	stock.Bars[25].Open = 0.9 * stock.Bars[24].Close
	stock.Bars[25].Open = math.Ceil(stock.Bars[25].Open*2) / 2
	if got, _ = Excess(ds, "0050", event, window); math.Abs(got-(119.0/118*126/115-1-0.01)) > 1e-9 {
		t.Fatalf("sold at the lower limit: %v", got)
	}
	stock.Bars[15].Open = 1.1 * stock.Bars[14].Close
	if _, ok := Excess(ds, "0050", event, window); ok {
		t.Fatal("bought at the upper limit")
	}
}
