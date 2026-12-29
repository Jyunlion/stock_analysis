package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/text/encoding/traditionalchinese"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type memory map[string]string

func (m memory) Cached(key string) bool { _, ok := m[key]; return ok }

func (m memory) Read(key string) ([]byte, error) {
	body, ok := m[key]
	if !ok {
		return nil, fmt.Errorf("%s: %w", key, os.ErrNotExist)
	}
	return []byte(body), nil
}

func (m memory) TradingDays(_, _ market.Date) ([]market.Date, error) {
	return []market.Date{20240103, 20240104, 20240105, 20240108}, nil
}

const noData = `{"stat":"很抱歉，沒有符合條件的資料!"}`

func quotePage(rows ...string) string {
	return `{"stat":"OK","tables":[{},{"fields":["證券代號","證券名稱","成交金額","開盤價","最高價","最低價","收盤價"],"data":[` + strings.Join(rows, ",") + `]}]}`
}

func quoteRow(code string, price string) string {
	return fmt.Sprintf(`["%s","名稱","1,000","%s","%s","%s","%s"]`, code, price, price, price, price)
}

func sample() memory {
	files := memory{
		"quote/20240103": quotePage(quoteRow("1111", "100"), quoteRow("2222", "50"), quoteRow("030001", "1")),
		"quote/20240104": quotePage(quoteRow("1111", "--"), quoteRow("2222", "50")),
		"quote/20240105": quotePage(quoteRow("1111", "90"), quoteRow("3333", "10")),
		"quote/20240108": quotePage(quoteRow("1111", "120"), quoteRow("3333", "10")),
		"delisting/all":  `{"status":"ok","fields":["終止上市日期","公司名稱","上市編號"],"data":[["113/01/08","名稱","2222"],["090/01/01","舊公司","1111"]]}`,
		"industry/all":   `{"status":200,"data":[{"stock_id":"2222","industry_category":"半導體業","date":"2020-01-01"},{"stock_id":"2222","industry_category":"電子工業","date":"2024-01-01"}]}`,
		"action-dividend/2024": `{"stat":"OK","fields":["資料日期","股票代號","除權息前收盤價","減除股利參考價","開盤競價基準"],
			"data":[["113年01月05日","1111","100.00","90.00","90.00"]]}`,
	}
	for _, kind := range []string{"reduction", "parvalue", "etfsplit"} {
		files["action-"+kind+"/2024"] = noData
	}
	return files
}

func TestBuildKeepsDelistedStocksAndSkipsWarrants(t *testing.T) {
	ds, coverage, err := Build(sample(), 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if ds.Instruments["030001"] != nil {
		t.Fatal("warrant kept")
	}
	if got := ds.Instruments["2222"]; len(got.Bars) != 2 || got.DelistedOn != 20240108 {
		t.Fatalf("%+v", got)
	}
	if got := ds.Instruments["1111"]; got.DelistedOn != 0 || len(got.Actions) != 1 || got.Bars[1].Traded() {
		t.Fatalf("%+v", got)
	}
	if got := ds.Instruments["3333"]; got.FirstDay != 2 {
		t.Fatalf("%+v", got)
	}
	if coverage.Complete() || len(coverage.MissingFlows) != 4 || len(coverage.MissingQuotes) != 0 {
		t.Fatalf("%+v", coverage)
	}
}

func TestBuildAcceptsOnlyTheLatestShareCountBeingLate(t *testing.T) {
	page := `{"stat":"OK","fields":["證券代號","發行股數"],"data":[["1111","700"]]}`
	files := sample()
	files["issued/20240103"], files["issued/20240105"] = page, page
	ds, coverage, err := Build(files, 20240103, 20240108)
	if err != nil || len(coverage.MissingIssued) != 0 || len(ds.Instruments["1111"].Shares) != 2 {
		t.Fatalf("late latest count refused: %+v %v", coverage, err)
	}
	delete(files, "issued/20240105")
	files["issued/20240108"] = page
	if _, coverage, err = Build(files, 20240103, 20240108); err != nil || len(coverage.MissingIssued) != 1 {
		t.Fatalf("missing earlier count accepted: %+v %v", coverage, err)
	}
}

func TestStockMissingFromTheLatestQuotesIsHaltedUntilItIsOnTheDelistingList(t *testing.T) {
	files := sample()
	files["delisting/all"] = strings.ReplaceAll(files["delisting/all"], "113/01/08", "113/01/09")
	files["quote/20240108"] = quotePage(quoteRow("1111", "120"), quoteRow("0051", "10"))
	files["quote/20240103"] = quotePage(quoteRow("1111", "100"), quoteRow("2222", "50"), quoteRow("0052", "1"))
	ds, _, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if got := ds.Instruments["3333"]; len(got.Bars) != 2 || got.Bars[1].Traded() || got.DelistedOn != 0 {
		t.Fatalf("a halted stock was treated as delisted: %+v", got)
	}
	if got := ds.Instruments["2222"]; len(got.Bars) != 4 || got.Bars[3].Traded() || got.DelistedOn != 20240109 {
		t.Fatalf("a stock that leaves the market after the last day is still listed: %+v", got)
	}
	if got := ds.Instruments["0052"]; len(got.Bars) != 1 || got.DelistedOn != 20240104 {
		t.Fatalf("a fund without quotes should be closed: %+v", got)
	}
}

func TestDividendOnClosedMarketDayMovesToNextTradingDay(t *testing.T) {
	files := sample()
	files["action-dividend/2024"] = strings.ReplaceAll(files["action-dividend/2024"], "113年01月05日", "113年01月06日")
	ds, _, err := Build(files, 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	if actions := ds.Instruments["1111"].Actions; len(actions) != 1 || actions[0].Date != 20240108 {
		t.Fatalf("%+v", actions)
	}
}

func TestInspectReportsOnlyUnexplainedJumps(t *testing.T) {
	ds, _, err := Build(sample(), 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	audit := Inspect(ds)
	if len(audit.UnexplainedJumps) != 1 || audit.UnexplainedJumps[0].Date != 20240108 || len(audit.MismatchedActions) != 0 {
		t.Fatalf("%+v", audit)
	}
}

func TestBuildFailsWithoutCorporateActions(t *testing.T) {
	files := sample()
	delete(files, "action-dividend/2024")
	if _, _, err := Build(files, 20240103, 20240108); err == nil {
		t.Fatal("missing dividends must not be ignored")
	}
}

func TestSnapshotRoundTrip(t *testing.T) {
	ds, _, err := Build(sample(), 20240103, 20240108)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "nested", "dataset.gob")
	if err := Save(path, ds); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || !reflect.DeepEqual(ds, loaded) {
		t.Fatalf("snapshot differs: %v", err)
	}
}

func TestMergeSameDayCombinesDifferentEventsOnce(t *testing.T) {
	merged := mergeSameDay([]market.Action{
		{Date: 20240105, PrevClose: 100, Reference: 90},
		{Date: 20240105, PrevClose: 100, Reference: 90},
		{Date: 20240105, PrevClose: 100, Reference: 200},
	})
	if len(merged) != 1 || merged[0].Reference != 180 {
		t.Fatalf("%+v", merged)
	}
}

func TestRevenuePageStandsInUntilTheExchangePublishesItsReport(t *testing.T) {
	files := sample()
	page := func(companies int) string {
		var body strings.Builder
		for i := range companies {
			fmt.Fprintf(&body, "<tr align=right><td align=center>%d</td><td align=left>x</td><td nowrap>7</td><td nowrap>1</td><td nowrap>5</td>", 1111+i)
		}
		encoded, err := traditionalchinese.Big5.NewEncoder().String("<html>營業收入" + body.String() + "</html>")
		if err != nil {
			t.Fatal(err)
		}
		return encoded
	}
	files["revenue-foreign/202311"] = page(0)
	ds := &market.Dataset{Days: []market.Date{20231208, 20231211, 20231212}, Instruments: map[string]*market.Instrument{"1111": {Code: "1111"}}}
	add := func() []string {
		ds.Instruments["1111"].Revenues = nil
		missing, err := addRevenues(ds, files, 20231101, 20231212)
		if err != nil {
			t.Fatal(err)
		}
		return missing
	}
	if missing := add(); !reflect.DeepEqual(missing, []string{"revenue-domestic/202311"}) {
		t.Fatalf("missing %v", missing)
	}
	files["revenue-interim/202311-20231208"] = page(900)
	if missing := add(); len(missing) != 1 {
		t.Fatalf("a page saved before the deadline was used: %v", missing)
	}
	files["revenue-interim/202311-20231212"] = page(900)
	if missing := add(); len(missing) != 0 {
		t.Fatalf("missing %v", missing)
	}
	want := []market.Revenue{{Month: 202311, Amount: 7000, YearAgo: 5000, AvailableOn: 20231212}}
	if got := ds.Instruments["1111"].Revenues; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
}
