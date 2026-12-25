package archive

import (
	"reflect"
	"slices"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func flatBars(days int, price, turnover float64) []market.Bar {
	bars := make([]market.Bar, days)
	for i := range bars {
		bars[i] = market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: turnover}
	}
	return bars
}

func recentSample() (*market.Dataset, longMemory) {
	files := otcSample()
	days := files.days[:30]
	ds := &market.Dataset{Days: days, Instruments: map[string]*market.Instrument{
		"0050": {Code: "0050", Bars: flatBars(30, 100, 1e9)},
		"1111": {Code: "1111", Bars: flatBars(30, 40, 3e7)},
		"2222": {Code: "2222", Bars: flatBars(30, 40, 1e6)},
		"3333": {Code: "3333", Bars: flatBars(20, 40, 3e7), DelistedOn: days[20]},
	}}
	return ds, files
}

func TestRecentCodesSkipIlliquidAndDelistedStocks(t *testing.T) {
	ds, _ := recentSample()
	if got := RecentCodes(ds); !reflect.DeepEqual(got, []string{"0050", "1111"}) {
		t.Fatalf("got %v", got)
	}
}

func TestExtendAddsRecentDaysWithActionsFlowsAndRevenue(t *testing.T) {
	ds, files := recentSample()
	first, second, to := files.days[30], files.days[31], files.days[31]
	page := func(kind source.OTCKind, code string, rows ...string) {
		files.memory[source.RecentKey(kind, code, to)] = finmindPage(rows...)
	}
	price := func(day market.Date, code, close, change string) string {
		return `{"date":"` + day.String() + `","stock_id":"` + code + `","Trading_money":5,"open":` + close + `,"max":` + close + `,"min":` + close + `,"close":` + close + `,"spread":` + change + `}`
	}
	page(source.OTCPrice, "0050", price(files.days[29], "0050", "100", "0"), price(first, "0050", "101", "1"), price(second, "0050", "102", "1"))
	page(source.OTCPrice, "1111", price(first, "1111", "39", "0"), price(second, "1111", "38", "-1"))
	page(source.OTCFlow, "1111", `{"date":"`+files.days[29].String()+`","name":"Investment_Trust","buy":9,"sell":0}`, `{"date":"`+first.String()+`","name":"Investment_Trust","buy":5,"sell":1}`)
	page(source.OTCRevenue, "1111", `{"revenue":50,"revenue_month":1,"revenue_year":2022}`, `{"revenue":70,"revenue_month":1,"revenue_year":2023}`)
	page(source.OTCDividend, "1111", `{"date":"`+first.String()+`","stock_id":"1111","before_price":40,"after_price":38.5}`)
	page(source.OTCReduction, "1111")

	if published, err := UnpublishedRevenue(ds, files, to); err != nil || !published {
		t.Fatalf("January revenue should be available by %s: %v %v", to, published, err)
	}
	codes := RecentCodes(ds)
	if suspects, err := SuspectedActions(ds, files, codes, to); err != nil || !reflect.DeepEqual(suspects, []string{"1111"}) {
		t.Fatalf("got %v %v", suspects, err)
	}
	if err := Extend(ds, files, codes, to); err != nil {
		t.Fatal(err)
	}
	if len(ds.Days) != 32 || ds.Days[31] != to {
		t.Fatalf("days %v", ds.Days[29:])
	}
	stock := ds.Instruments["1111"]
	if len(stock.Bars) != 32 || stock.Bars[30].Close != 39 || stock.Bars[31].Close != 38 {
		t.Fatalf("bars %+v", stock.Bars[29:])
	}
	if want := []market.Action{{Date: first, PrevClose: 40, Reference: 38.5}}; !reflect.DeepEqual(stock.Actions, want) {
		t.Fatalf("actions %+v", stock.Actions)
	}
	if want := []market.Flow{{Date: first, Trust: 4}}; !reflect.DeepEqual(stock.Flows, want) {
		t.Fatalf("flows %+v", stock.Flows)
	}
	if len(stock.Revenues) != 1 || stock.Revenues[0].Month != 202301 || stock.Revenues[0].YearAgo != 50 {
		t.Fatalf("revenues %+v", stock.Revenues)
	}
	if quiet := ds.Instruments["2222"]; len(quiet.Bars) != 32 || quiet.Bars[31].Traded() || quiet.DelistedOn != 0 {
		t.Fatalf("illiquid stock %+v", quiet)
	}
	if gone := ds.Instruments["3333"]; len(gone.Bars) != 20 {
		t.Fatalf("delisted stock has %d bars", len(gone.Bars))
	}
}

func TestExtendWithoutNewDaysChangesNothing(t *testing.T) {
	ds, files := recentSample()
	to := files.days[30]
	files.memory[source.RecentKey(source.OTCPrice, "0050", to)] = finmindPage()
	if err := Extend(ds, files, RecentCodes(ds), to); err != nil || len(ds.Days) != 30 || len(ds.Instruments["1111"].Bars) != 30 {
		t.Fatalf("%v %d", err, len(ds.Days))
	}
}

type dated struct{ memory }

func (d dated) TradingDays(from, to market.Date) ([]market.Date, error) {
	days, err := d.memory.TradingDays(from, to)
	return slices.DeleteFunc(days, func(day market.Date) bool { return day < from || day > to }), err
}

func TestBuildLatestStopsAtTheLastDayWithCompleteOfficialData(t *testing.T) {
	files := dated{sample()}
	files.memory["calendar/202401"] = "cached"
	for _, day := range []string{"20240103", "20240105", "20240108"} {
		files.memory["issued/"+day] = `{"stat":"OK","fields":["證券代號","發行股數"],"data":[["1111","700"]]}`
	}
	for _, day := range []string{"20240103", "20240104", "20240105"} {
		files.memory["flow/"+day] = `{"stat":"OK","fields":["證券代號","外資買賣超股數","投信買賣超股數","自營商買賣超股數"],"data":[["1111","1","2","3"]]}`
	}
	ds, err := BuildLatest(files, 20240103, 20240108)
	if err != nil || ds.Days[len(ds.Days)-1] != 20240105 {
		t.Fatalf("%v %v", ds, err)
	}
	delete(files.memory, "flow/20240103")
	if _, err := BuildLatest(files, 20240103, 20240108); err == nil {
		t.Fatal("incomplete history was accepted")
	}
}
