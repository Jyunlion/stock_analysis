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

func TestRecentCodesKeepStocksThatWereLiquidLately(t *testing.T) {
	ds, _ := recentSample()
	halted := append(flatBars(9, 40, 3e7), make([]market.Bar, 21)...)
	ds.Instruments["4444"] = &market.Instrument{Code: "4444", Bars: halted}
	if got := RecentCodes(ds); !reflect.DeepEqual(got, []string{"0050", "1111"}) {
		t.Fatalf("a stock that never reached the full threshold was kept: %v", got)
	}
	ds.Instruments["4444"].Bars = append(flatBars(20, 40, 3e7), make([]market.Bar, 10)...)
	if got := RecentCodes(ds); !reflect.DeepEqual(got, []string{"0050", "1111", "4444"}) {
		t.Fatalf("a holding that was halted lately is missing: %v", got)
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
	page(source.OTCDividend, "1111", `{"date":"`+first.String()+`","stock_id":"1111","before_price":40,"after_price":37,"reference_price":38.5}`)
	page(source.OTCReduction, "1111")

	if month, err := LatestUnpublishedRevenue(ds, files, to); err != nil || month != 202301 {
		t.Fatalf("January revenue should be available by %s: %v %v", to, month, err)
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

func TestRowsAlreadyCoveredByOfficialDataAreNotSuspected(t *testing.T) {
	ds, files := recentSample()
	to := files.days[30]
	row := func(day market.Date, close string) string {
		return `{"date":"` + day.String() + `","stock_id":"1111","open":` + close + `,"max":` + close + `,"min":` + close + `,"close":` + close + `,"spread":0}`
	}
	files.memory[source.RecentKey(source.OTCPrice, "1111", to)] = finmindPage(row(files.days[28], "37"), row(files.days[29], "40"), row(to, "40"))
	if suspects, err := SuspectedActions(ds, files, []string{"1111"}, to); err != nil || len(suspects) > 0 {
		t.Fatalf("got %v %v", suspects, err)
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

func TestOutdatedListsDownloadedFilesWithoutTheLatestRow(t *testing.T) {
	_, files := recentSample()
	day, to := files.days[30], files.days[31]
	put := func(kind source.OTCKind, code string, rows ...string) {
		files.memory[source.RecentKey(kind, code, to)] = finmindPage(rows...)
	}
	price := func(code string, day market.Date) string {
		return `{"date":"` + day.String() + `","stock_id":"` + code + `","open":1,"max":1,"min":1,"close":1}`
	}
	flow := func(day market.Date) string {
		return `{"date":"` + day.String() + `","name":"Investment_Trust","buy":9,"sell":0}`
	}
	put(source.OTCPrice, "1111", price("1111", day), price("1111", to))
	put(source.OTCPrice, "2222", price("2222", day))
	put(source.OTCPrice, "3333")
	put(source.OTCFlow, "1111", flow(day))
	put(source.OTCFlow, "2222", flow(to))
	put(source.OTCRevenue, "1111", `{"revenue":50,"revenue_month":1,"revenue_year":2023}`)
	put(source.OTCRevenue, "2222", `{"revenue":50,"revenue_month":12,"revenue_year":2022}`)
	codes := []string{"1111", "2222", "3333", "4444"}
	for _, test := range []struct {
		kind   source.OTCKind
		latest int
		want   []string
	}{
		{source.OTCPrice, int(to), []string{"2222", "3333"}},
		{source.OTCFlow, int(to), []string{"1111"}},
		{source.OTCRevenue, 202301, []string{"2222"}},
	} {
		if got, err := Outdated(files, test.kind, codes, to, test.latest); err != nil || !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s: got %v %v, want %v", test.kind, got, err, test.want)
		}
	}
}

func TestNewestExpectedRowsFollowTheBenchmarkAndTheRevenueCalendar(t *testing.T) {
	ds, files := recentSample()
	first, to := files.days[30], files.days[31]
	files.memory[source.RecentKey(source.OTCPrice, "0050", to)] = finmindPage(`{"date":"` + first.String() + `","stock_id":"0050","open":1,"max":1,"min":1,"close":1}`)
	if latest, err := LatestRecentDay(ds, files, to); err != nil || latest != first {
		t.Fatalf("got %v %v", latest, err)
	}
	files.memory[source.RecentKey(source.OTCPrice, "0050", to)] = finmindPage()
	if latest, err := LatestRecentDay(ds, files, to); err != nil || latest != ds.Days[len(ds.Days)-1] {
		t.Fatalf("got %v %v", latest, err)
	}
}

func TestRecentCodesIncludeTheListedDollarFund(t *testing.T) {
	ds, _ := recentSample()
	ds.Instruments[market.DollarFund] = &market.Instrument{Code: market.DollarFund, Bars: flatBars(30, 47, 1e6)}
	if got := RecentCodes(ds); !reflect.DeepEqual(got, []string{"0050", market.DollarFund, "1111"}) {
		t.Fatalf("got %v", got)
	}
	ds.Instruments[market.DollarFund].Bars = flatBars(20, 47, 1e6)
	if got := RecentCodes(ds); !reflect.DeepEqual(got, []string{"0050", "1111"}) {
		t.Fatalf("a delisted fund is still downloaded: %v", got)
	}
}
