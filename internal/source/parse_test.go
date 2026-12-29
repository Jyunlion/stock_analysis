package source

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	body, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func TestParseQuotesFindsStockTableAmongIndexTables(t *testing.T) {
	quotes, err := ParseQuotes(fixture(t, "quote-20240205.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(quotes) != 3 || quotes[0].Code != "0050" || quotes[0].Bar.Open != 135.10 || quotes[0].Bar.Close != 135.95 || quotes[0].Bar.Turnover != 2439229519 {
		t.Fatalf("%+v", quotes)
	}
}

func TestParseFlowsSupportsOldAndNewColumns(t *testing.T) {
	old, err := ParseFlows(fixture(t, "flow-20120502.json"), 20120502)
	if err != nil {
		t.Fatal(err)
	}
	if old[0].Code != "2303" || old[0].Foreign != 18411238 || old[0].Trust != 5707000 || old[0].Dealer != 646000 {
		t.Fatalf("%+v", old[0])
	}
	recent, err := ParseFlows(fixture(t, "flow-20240205.json"), 20240205)
	if err != nil || len(recent) != 2 {
		t.Fatalf("%v %v", recent, err)
	}
}

func TestParseIssued(t *testing.T) {
	issued, err := ParseIssued(fixture(t, "issued-20120502.json"))
	if err != nil || issued[0].Code != "0015" || issued[0].Shares != 500000000 {
		t.Fatalf("%v %v", issued, err)
	}
}

func TestParseActionsSupportsEveryKind(t *testing.T) {
	cases := []struct {
		file, code           string
		date                 market.Date
		previous, referenced float64
	}{
		{"dividend-2024.json", "2454", 20240104, 953, 928.4},
		{"dividend-2024.json", "2429", 20240702, 38.9, 38.9},
		{"reduction-2013.json", "6145", 20130130, 12.35, 20.58},
		{"etfsplit-2025.json", "0050", 20250618, 188.65, 47.16},
	}
	for _, c := range cases {
		actions, err := ParseActions(fixture(t, c.file))
		if err != nil {
			t.Fatal(err)
		}
		found := false
		for _, a := range actions {
			found = found || a == CorporateAction{c.code, market.Action{Date: c.date, PrevClose: c.previous, Reference: c.referenced}}
		}
		if !found {
			t.Errorf("%s: %+v", c.file, actions)
		}
	}
}

func TestParseDelistingsAndCalendar(t *testing.T) {
	delistings, err := ParseDelistings(fixture(t, "delisting.json"))
	if err != nil || delistings[0].Code != "2314" || delistings[0].Date != 20261221 {
		t.Fatalf("%v %v", delistings, err)
	}
	days, err := ParseCalendar(fixture(t, "calendar-202402.json"))
	if err != nil || days[0] != 20240201 {
		t.Fatalf("%v %v", days, err)
	}
}

func TestParseForeignRevenuesConvertsThousandsToDollars(t *testing.T) {
	rows, err := ParseForeignRevenues(fixture(t, "revenue-202401.html"))
	if err != nil || len(rows) != 2 || rows[0] != (RevenueRow{"1101", 7237930000, 7325221000}) {
		t.Fatalf("%v %v", rows, err)
	}
}

func TestParseRevenueReportReadsOriginalFigures(t *testing.T) {
	body := fixture(t, "revenue-report-201801.zip")
	rows, err := ParseRevenueReport(body, 201801)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) < 800 || rows[0] != (RevenueRow{"1101", 9617393000, 6131670000}) {
		t.Fatalf("%d rows, first %+v", len(rows), rows[0])
	}
	if _, err := ParseRevenueReport(body, 201802); err == nil {
		t.Fatal("report of another month accepted")
	}
}

func TestReportNumberHandlesParenthesesAndNotApplicable(t *testing.T) {
	for raw, want := range map[string]float64{"(60,563)": -60563, "不適用": 0, " 1,234 ": 1234, "": 0} {
		if got, err := reportNumber(raw); err != nil || got != want {
			t.Errorf("%q: got %v %v", raw, got, err)
		}
	}
}

func TestParseReportIndexKeepsIrregularFileNames(t *testing.T) {
	body := []byte(`{"stat":"OK","fields":["報表名稱","1月","2月","3月"],"data":[["國內上市公司營業收入彙總表","/x?url=/staticFiles/a/20181_C04003.zip","","/x?url=/staticFiles/a/201803_C04003.zip"]]}`)
	paths, err := ParseReportIndex(body)
	if err != nil || len(paths) != 2 || paths[1] != "/staticFiles/a/20181_C04003.zip" || paths[3] != "/staticFiles/a/201803_C04003.zip" {
		t.Fatalf("%v %v", paths, err)
	}
}

func TestEmptyAndBlockedResponsesAreNotAccepted(t *testing.T) {
	if _, err := ParseQuotes([]byte(`{"stat":"很抱歉，沒有符合條件的資料!"}`)); !errors.Is(err, ErrNoData) {
		t.Fatalf("got %v", err)
	}
	blocked := []byte("<html>FOR SECURITY REASONS, THIS PAGE CAN NOT BE ACCESSED.</html>")
	if _, err := ParseQuotes(blocked); err == nil {
		t.Fatal("blocked quote page accepted")
	}
	if _, err := ParseForeignRevenues(blocked); !errors.Is(err, ErrBlocked) {
		t.Fatalf("a refused revenue page should count as blocked: %v", err)
	}
}

func TestIssuedItemsUseFirstDayAndLastDayOfEachWeek(t *testing.T) {
	items := IssuedItems([]market.Date{20240103, 20240104, 20240105, 20240108, 20240109})
	want := []string{"issued/20240103", "issued/20240105", "issued/20240109"}
	if len(items) != len(want) {
		t.Fatalf("%v", items)
	}
	for i := range want {
		if items[i].Key != want[i] {
			t.Fatalf("got %s want %s", items[i].Key, want[i])
		}
	}
}

func TestMonthsCrossYear(t *testing.T) {
	if got := Months(20231115, 20240201); len(got) != 4 || got[2] != 202401 {
		t.Fatalf("%v", got)
	}
}

func TestParseListingsReadsFirstTradingDay(t *testing.T) {
	listings, err := ParseListings(fixture(t, "listing.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(listings) != 2 || listings[0].FromOTC || listings[1] != (Listing{"4426", "利勤", 20111216, true}) {
		t.Fatalf("%+v", listings)
	}
}

func TestParseListingsSkipsCompaniesNotTradingYet(t *testing.T) {
	listings, err := ParseListings([]byte(`{"stat":"OK","fields":["公司代號","公司簡稱","股票上市買賣日期","備註"],"data":[["1111","審議中","",""]]}`))
	if err != nil || len(listings) != 0 {
		t.Fatalf("%+v %v", listings, err)
	}
}
