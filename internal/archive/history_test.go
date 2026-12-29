package archive

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func historyPage(code string, prices map[string]float64) string {
	var rows []string
	for _, date := range []string{"2024-01-03", "2024-01-04", "2024-01-05", "2024-01-08"} {
		if price, ok := prices[date]; ok {
			rows = append(rows, fmt.Sprintf(`{"date":"%s","stock_id":"%s","Trading_money":1000,"open":%[3]v,"max":%[3]v,"min":%[3]v,"close":%[3]v}`, date, code, price))
		}
	}
	return `{"status":200,"data":[` + strings.Join(rows, ",") + `]}`
}

func sampleWithGap() memory {
	files := sample()
	delete(files, "quote/20240104")
	delete(files, "quote/20240105")
	files["delisting/all"] = strings.ReplaceAll(files["delisting/all"], "113/01/08", "113/01/05")
	files["history/1111"] = historyPage("1111", map[string]float64{"2024-01-03": 1, "2024-01-04": 0, "2024-01-05": 90, "2024-01-08": 1})
	files["history/2222"] = historyPage("2222", map[string]float64{"2024-01-04": 51, "2024-01-05": 52})
	files["history/3333"] = historyPage("3333", map[string]float64{"2024-01-04": 9, "2024-01-05": 9.5})
	return files
}

func closes(in *market.Instrument) []float64 {
	var values []float64
	for _, bar := range in.Bars {
		values = append(values, bar.Close)
	}
	return values
}

func TestBuildFillsMissingQuotesFromHistory(t *testing.T) {
	ds, coverage, err := Build(sampleWithGap(), 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if len(coverage.MissingQuotes) != 0 || len(coverage.MissingHistories) != 0 || !reflect.DeepEqual(coverage.FilledQuotes, []market.Date{20240104, 20240105}) {
		t.Fatalf("%+v", coverage)
	}
	if got := closes(ds.Instruments["1111"]); !reflect.DeepEqual(got, []float64{100, 0, 90, 120}) {
		t.Fatalf("official quotes must win over history: %v", got)
	}
	if got := closes(ds.Instruments["2222"]); !reflect.DeepEqual(got, []float64{50, 51}) || ds.Instruments["2222"].DelistedOn != 20240105 {
		t.Fatalf("quotes after delisting kept: %v", got)
	}
	if got := ds.Instruments["3333"]; got.FirstDay != 3 || got.Name != "名稱" {
		t.Fatalf("quotes before listing kept: %+v", got)
	}
}

func TestBuildStartsHistoryAtFirstOfficialListing(t *testing.T) {
	files := sampleWithGap()
	files["issued/20240105"] = `{"stat":"OK","fields":["證券代號","發行股數"],"data":[["3333","1,000"]]}`
	ds, _, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if got := ds.Instruments["3333"]; got.FirstDay != 2 || got.Bars[0].Close != 9.5 {
		t.Fatalf("%+v", got)
	}
}

func TestBuildReportsMissingHistories(t *testing.T) {
	files := sampleWithGap()
	delete(files, "history/3333")
	_, coverage, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if coverage.Complete() || len(coverage.MissingQuotes) != 2 || !reflect.DeepEqual(coverage.MissingHistories, []string{"3333"}) {
		t.Fatalf("%+v", coverage)
	}
}

func TestStocksListedLongAfterTheGapNeedNoHistory(t *testing.T) {
	files := sampleWithGap()
	files["quote/20240105"] = strings.ReplaceAll(sample()["quote/20240105"], "3333", "1101")
	files["history/1101"] = historyPage("1101", map[string]float64{"2024-01-05": 10})
	delete(files, "history/3333")
	_, coverage, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if len(coverage.MissingHistories) != 0 || !reflect.DeepEqual(coverage.FilledQuotes, []market.Date{20240104}) {
		t.Fatalf("%+v", coverage)
	}
}

func TestHistoryCodesIncludeStocksDelistedInsideTheGap(t *testing.T) {
	files := sampleWithGap()
	files["delisting/all"] = strings.ReplaceAll(files["delisting/all"], `["090/01/01","舊公司","1111"]`, `["113/01/05","只在缺口","4444"],["090/01/01","舊公司","5555"]`)
	days, _ := files.TradingDays(0, 0)
	codes, err := HistoryCodes(files, days)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(codes, []string{"1111", "2222", "3333", "4444"}) {
		t.Fatalf("%v", codes)
	}
}

func TestBuildStartsHistoryOnPublishedListingDay(t *testing.T) {
	files := sampleWithGap()
	files["listing/all"] = `{"stat":"OK","fields":["公司代號","公司簡稱","股票上市買賣日期","備註"],"data":[["3333","新股","113.01.05",""],["6666","更早","099.01.05",""]]}`
	ds, _, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if got := ds.Instruments["3333"]; got.FirstDay != 2 {
		t.Fatalf("%+v", got)
	}
	days, _ := files.TradingDays(0, 0)
	if codes, err := HistoryCodes(files, days); err != nil || !reflect.DeepEqual(codes, []string{"1111", "2222", "3333"}) {
		t.Fatalf("%v %v", codes, err)
	}
}

func TestBuildFillsMissingIssuedShares(t *testing.T) {
	files := sampleWithGap()
	files["issued/20240103"] = `{"stat":"OK","fields":["證券代號","發行股數"],"data":[["1111","700"]]}`
	shares := func(rows ...string) string { return `{"status":200,"data":[` + strings.Join(rows, ",") + `]}` }
	files["history-shares/1111"] = shares(`{"date":"2024-01-03","NumberOfSharesIssued":1}`, `{"date":"2024-01-04","NumberOfSharesIssued":800}`, `{"date":"2024-01-05","NumberOfSharesIssued":800}`, `{"date":"2024-01-08","NumberOfSharesIssued":900}`)
	files["history-shares/2222"] = shares()
	_, coverage, err := Build(files, 20240103, 20240108)
	if err != nil || len(coverage.MissingIssued) == 0 {
		t.Fatalf("incomplete history accepted: %+v %v", coverage, err)
	}
	files["history-shares/3333"] = shares(`{"date":"2024-01-05","NumberOfSharesIssued":50}`)
	ds, coverage, err := Build(files, 20240103, 20240108)
	if err != nil || len(coverage.MissingIssued) != 0 || len(coverage.FilledIssued) == 0 {
		t.Fatalf("%+v %v", coverage, err)
	}
	if got := ds.Instruments["1111"].Shares; !reflect.DeepEqual(got, []market.ShareCount{{Date: 20240103, Issued: 700}, {Date: 20240104, Issued: 800}, {Date: 20240108, Issued: 900}}) {
		t.Fatalf("%+v", got)
	}
}
