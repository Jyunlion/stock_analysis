package archive

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

type longMemory struct {
	memory
	days []market.Date
}

func (m longMemory) TradingDays(_, _ market.Date) ([]market.Date, error) { return m.days, nil }

func finmindPage(rows ...string) string {
	return `{"status":200,"data":[` + strings.Join(rows, ",") + `]}`
}

func otcSample() longMemory {
	var days []market.Date
	for day := time.Date(2023, 1, 2, 0, 0, 0, 0, time.UTC); len(days) < 40; day = day.AddDate(0, 0, 1) {
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday {
			days = append(days, market.DateOf(day))
		}
	}
	files := memory{
		"delisting/all":       `{"status":"ok","fields":["終止上市日期","公司名稱","上市編號"],"data":[["090/01/01","舊公司","9999"]]}`,
		source.ListingKey:     `{"stat":"OK","fields":["公司代號","公司簡稱","股票上市買賣日期","備註"],"data":[["2222","轉上市","112.02.13","櫃轉市"],["4444","直接上市","112.02.13",""]]}`,
		source.OTCListedKey:   finmindPage(`{"stock_id":"6111","stock_name":"上櫃","type":"tpex"}`, `{"stock_id":"7111","stock_name":"興櫃","type":"emerging"}`, `{"stock_id":"1111","stock_name":"上市","type":"tpex"}`),
		source.OTCDelistedKey: finmindPage(`{"date":"2023-02-01","stock_id":"6222","stock_name":"已下櫃"}`, `{"date":"2010-02-01","stock_id":"6333","stock_name":"太早"}`),
		source.OTCSplitKey:    finmindPage(),
		source.OTCParValueKey: finmindPage(),
	}
	for _, kind := range []string{"dividend", "reduction", "parvalue", "etfsplit"} {
		files["action-"+kind+"/2023"] = noData
	}
	for i, day := range days {
		rows := []string{quoteRow("1111", "100")}
		if i >= 30 {
			rows = append(rows, quoteRow("2222", "50"))
		}
		files["quote/"+day.Compact()] = quotePage(rows...)
	}
	stock := func(code string, first, last int, turnover float64) {
		var prices, shares, flows []string
		for i := max(0, first-5); i <= last; i++ {
			prices = append(prices, fmt.Sprintf(`{"date":"%s","stock_id":"%s","Trading_money":%v,"open":40,"max":40,"min":40,"close":40}`, days[i], code, turnover))
			if i >= first {
				shares = append(shares, fmt.Sprintf(`{"date":"%s","NumberOfSharesIssued":%d}`, days[i], 1000+i/20))
			}
			flows = append(flows, fmt.Sprintf(`{"date":"%s","name":"Investment_Trust","buy":5,"sell":0}`, days[i]))
		}
		files[source.OTCPrice.Key(code)] = finmindPage(prices...)
		files[source.OTCShares.Key(code)] = finmindPage(shares...)
		files[source.OTCFlow.Key(code)] = finmindPage(flows...)
		files[source.OTCDividend.Key(code)] = finmindPage(fmt.Sprintf(`{"date":"%s","stock_id":"%s","before_price":40,"after_price":38}`, days[first+3], code))
		files[source.OTCRevenue.Key(code)] = finmindPage(`{"revenue":50,"revenue_month":1,"revenue_year":2022}`, `{"revenue":70,"revenue_month":1,"revenue_year":2023}`)
	}
	stock("6111", 5, 39, 30_000_000)
	stock("6222", 0, 25, 30_000_000)
	stock("2222", 2, 39, 30_000_000)
	return longMemory{files, days}
}

func TestOTCCandidatesSkipDirectExchangeListings(t *testing.T) {
	files := otcSample()
	last := files.days[len(files.days)-1]
	files.memory["quote/"+last.Compact()] = quotePage(quoteRow("1111", "100"), quoteRow("2222", "50"), quoteRow("4444", "50"))
	codes, err := OTCCandidates(files, files.days)
	if err != nil || !reflect.DeepEqual(codes, []string{"2222", "6111", "6222"}) {
		t.Fatalf("%v %v", codes, err)
	}
}

func buildWithOTC(t *testing.T, files longMemory) (*market.Dataset, OTCCoverage) {
	t.Helper()
	ds, _, err := Build(files, files.days[0], files.days[len(files.days)-1])
	if err != nil {
		t.Fatal(err)
	}
	coverage, err := AddOTC(ds, files)
	if err != nil {
		t.Fatal(err)
	}
	return ds, coverage
}

func TestAddOTCIncludesOnlyTheListedPeriod(t *testing.T) {
	files := otcSample()
	ds, coverage := buildWithOTC(t, files)
	if coverage.Added != 2 || coverage.Extended != 1 || len(coverage.Missing)+len(coverage.Unmatched) != 0 {
		t.Fatalf("%+v", coverage)
	}
	added := ds.Instruments["6111"]
	if added.FirstDay != 5 || len(added.Bars) != 35 || added.DelistedOn != 0 || added.Flows[0].Date != files.days[5] {
		t.Fatalf("emerging board data kept: first %d bars %d flows from %s", added.FirstDay, len(added.Bars), added.Flows[0].Date)
	}
	if !reflect.DeepEqual(added.Shares, []market.ShareCount{{Date: files.days[5], Issued: 1000}, {Date: files.days[20], Issued: 1001}}) {
		t.Fatalf("%+v", added.Shares)
	}
	if len(added.Actions) != 1 || added.Actions[0].Date != files.days[8] {
		t.Fatalf("%+v", added.Actions)
	}
	if len(added.Revenues) != 1 || added.Revenues[0].YearAgo != 50 || added.Revenues[0].AvailableOn != 20230213 {
		t.Fatalf("%+v", added.Revenues)
	}
	if delisted := ds.Instruments["6222"]; delisted.DelistedOn != files.days[26] {
		t.Fatalf("%+v", delisted.DelistedOn)
	}
}

func TestAddOTCJoinsHistoryBeforeTransfer(t *testing.T) {
	files := otcSample()
	ds, _ := buildWithOTC(t, files)
	moved := ds.Instruments["2222"]
	if moved.FirstDay != 2 || len(moved.Bars) != 38 || moved.Bars[27].Close != 40 || moved.Bars[28].Close != 50 {
		t.Fatalf("first %d bars %d", moved.FirstDay, len(moved.Bars))
	}
	if last := moved.Flows[len(moved.Flows)-1].Date; last != files.days[29] {
		t.Fatalf("flows after transfer kept: %s", last)
	}
}

func TestAddOTCSkipsIlliquidStocksAndReportsMissingFiles(t *testing.T) {
	files := otcSample()
	files.memory[source.OTCPrice.Key("6111")] = strings.ReplaceAll(files.memory[source.OTCPrice.Key("6111")], "3e+07", "100")
	delete(files.memory, source.OTCRevenue.Key("6222"))
	delete(files.memory, source.OTCShares.Key("2222"))
	ds, coverage := buildWithOTC(t, files)
	if coverage.Added != 0 || ds.Instruments["6111"] != nil {
		t.Fatalf("%+v", coverage)
	}
	if !reflect.DeepEqual(coverage.Missing, []string{"otc-shares/2222", "otc-revenue/6222"}) {
		t.Fatalf("%v", coverage.Missing)
	}
}

func TestOTCReductionsBeforeTheRecordsStartAreInferredFromShares(t *testing.T) {
	var days []market.Date
	for day := time.Date(2012, 9, 3, 0, 0, 0, 0, time.UTC); len(days) < 20; day = day.AddDate(0, 0, 1) {
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday {
			days = append(days, market.DateOf(day))
		}
	}
	bars := flatBars(20, 5)
	for i := 5; i < 12; i++ {
		bars[i] = market.Bar{}
	}
	copy(bars[12:], flatBars(8, 10))
	files := memory{
		source.OTCShares.Key("6111"): finmindPage(
			fmt.Sprintf(`{"date":"%s","NumberOfSharesIssued":1000}`, days[0]), fmt.Sprintf(`{"date":"%s","NumberOfSharesIssued":500}`, days[12])),
		source.OTCFlow.Key("6111"): finmindPage(), source.OTCDividend.Key("6111"): finmindPage(),
		source.OTCRevenue.Key("6111"): finmindPage(), source.OTCReduction.Key("6111"): finmindPage(),
	}
	ds := &market.Dataset{Days: days, Instruments: map[string]*market.Instrument{}}
	stock := otcStock{code: "6111", end: 20, bars: bars}
	in, absent, err := assembleOTC(ds, files, stock, nil)
	if err != nil || len(absent) > 0 {
		t.Fatal(err, absent)
	}
	if want := []market.Action{{Date: days[12], PrevClose: 5, Reference: 10}}; !reflect.DeepEqual(in.Actions, want) {
		t.Fatalf("got %+v", in.Actions)
	}
}

func flatBars(days int, price float64) []market.Bar {
	bars := make([]market.Bar, days)
	for i := range bars {
		bars[i] = market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 3e7}
	}
	return bars
}
