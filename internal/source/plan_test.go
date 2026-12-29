package source

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestPlanSkipsDataTheExchangeNeverPublished(t *testing.T) {
	flows := FlowItems([]market.Date{20120430, 20120502, 20120503})
	if len(flows) != 2 || flows[0].Key != "flow/20120502" {
		t.Fatalf("flows = %+v", flows)
	}
	reductions := map[string]bool{}
	for _, item := range ReferenceItems(20100101, 20111231) {
		if strings.HasPrefix(item.Key, "action-reduction/") {
			reductions[item.Key] = true
		}
	}
	foreign := ForeignRevenueItems(20080101, 20100311)
	if len(foreign) != 2 || foreign[0].Key != "revenue-foreign/201001" {
		t.Fatalf("foreign revenues = %+v", foreign)
	}
	if len(reductions) != 1 || !reductions["action-reduction/2011"] {
		t.Fatalf("reductions = %v", reductions)
	}
}

func TestRecentDaysNeedTheWholeMarket(t *testing.T) {
	quotes, flows := fixture(t, "quote-20240205.json"), fixture(t, "flow-20240205.json")
	noData := []byte(`{"stat":"很抱歉，沒有符合條件的資料!"}`)
	today := []market.Date{20240205}
	for name, err := range map[string]error{
		"partial quotes": QuoteItems(today)[0].Validate(quotes),
		"partial flows":  FlowItems(today)[0].Validate(flows),
		"no flows yet":   FlowItems(today)[0].Validate(noData),
	} {
		if !errors.Is(err, ErrIncomplete) {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if err := QuoteItems([]market.Date{20120502})[0].Validate(quotes); err != nil {
		t.Errorf("older days had fewer stocks: %v", err)
	}
	if err := QuoteItems(today)[0].Validate([]byte("<html>")); err == nil || errors.Is(err, ErrIncomplete) {
		t.Errorf("a broken page is not an incomplete day: %v", err)
	}
	if err := requireWholeMarket(20240205, fewestQuotes, fewestQuotes, nil); err != nil {
		t.Errorf("a full day was rejected: %v", err)
	}
}

func TestMonthWithoutTradingDaysYetIsNotAFailure(t *testing.T) {
	nothing := []byte(`{"stat":"很抱歉，沒有符合條件的資料!"}`)
	items := CalendarItems(20261201, 20270102)
	if err := items[1].Validate(nothing); err != nil {
		t.Errorf("January has not traded yet: %v", err)
	}
	if err := items[0].Validate(nothing); !errors.Is(err, ErrNoData) {
		t.Errorf("a finished month without days was accepted: %v", err)
	}
	client := NewClient(t.TempDir(), 0)
	december := `{"stat":"OK","fields":["日期"],"data":[["115/12/30"],["115/12/31"]]}`
	if err := errors.Join(client.save("calendar/202612", []byte(december)), client.save("calendar/202701", nothing)); err != nil {
		t.Fatal(err)
	}
	if days, err := client.TradingDays(20261201, 20270102); err != nil || len(days) != 2 || days[1] != 20261231 {
		t.Errorf("got %v %v", days, err)
	}
	if _, err := client.TradingDays(20261201, 20270228); err == nil {
		t.Error("a missing calendar was accepted")
	}
}

func TestRevenueReportsBeforeTheExchangePublishesThem(t *testing.T) {
	index := func(paths ...string) []byte {
		row := `"國內上市公司營業收入彙總表"`
		for _, path := range paths {
			row += `,"` + path + `"`
		}
		return []byte(`{"stat":"OK","fields":["報表名稱"],"data":[[` + row + `]]}`)
	}
	november := strings.Split(strings.Repeat(",", 10)+"count?url=/staticFiles/11.zip", ",")
	nothing := []byte(`{"stat":"很抱歉，沒有符合條件的資料!"}`)
	client := NewClient(t.TempDir(), 0)
	if err := errors.Join(client.save("revenue-index/2026", index(november...)), client.save("revenue-index/2027", nothing)); err != nil {
		t.Fatal(err)
	}
	for to, want := range map[market.Date][]string{
		20270108: {"revenue-domestic/202611"},
		20270110: {"revenue-domestic/202611"},
		20270115: {"revenue-domestic/202611", "revenue-interim/202612-20270115"},
		20270205: {"revenue-domestic/202611"},
		20270219: {"revenue-domestic/202611", "revenue-interim/202701-20270219"},
	} {
		items, err := client.DomesticRevenueItems(20261101, to)
		var keys []string
		for _, item := range items {
			keys = append(keys, item.Key)
		}
		if err != nil || !slices.Equal(keys, want) {
			t.Errorf("%s: got %v %v, want %v", to, keys, err, want)
		}
	}
	indexes := ReportIndexItems(20260101, 20270115)
	if err := indexes[1].Validate(nothing); err != nil {
		t.Errorf("a new year has no reports yet: %v", err)
	}
	if err := indexes[1].Validate([]byte(`{"stat":"OK","fields":["報表名稱"],"data":[["其他"]]}`)); err != nil {
		t.Errorf("a new year has no revenue report yet: %v", err)
	}
	if err := indexes[0].Validate(nothing); err == nil {
		t.Error("an earlier year without reports was accepted")
	}
}

func TestInterimRevenuePageNeedsMostCompanies(t *testing.T) {
	item := interimRevenueItem(202612, 20270115)
	if !strings.HasSuffix(item.URL, "/t21sc03_115_12_0.html") {
		t.Errorf("got %s", item.URL)
	}
	if err := item.Validate(fixture(t, "revenue-202401.html")); !errors.Is(err, ErrIncomplete) {
		t.Errorf("a page with a few companies was accepted: %v", err)
	}
}

func TestForeignRevenuesAreDownloadedOnlyAfterTheDeadline(t *testing.T) {
	for to, want := range map[market.Date]int{
		20261228: 202611,
		20270108: 202611,
		20270110: 202611,
		20270115: 202612,
		20270305: 202701,
	} {
		items := ForeignRevenueItems(20261001, to)
		if last := items[len(items)-1].Key; last != ForeignRevenueKey(want) {
			t.Errorf("%s: last page is %s, want %d", to, last, want)
		}
	}
}

func TestRevenueReleasesAreSavedPerDayForBothBoards(t *testing.T) {
	items := RevenueReleaseItems(20270104)
	if len(items) != 2 || items[0].Key != "revenue-release/202612-sii-20270104" || items[1].Key != "revenue-release/202612-otc-20270104" {
		t.Fatalf("got %+v", items)
	}
	if !strings.HasSuffix(items[1].URL, "/otc/t21sc03_115_12_0.html") {
		t.Errorf("got %s", items[1].URL)
	}
	if err := items[0].Validate(fixture(t, "revenue-202401.html")); err != nil {
		t.Errorf("a page with only the early companies was refused: %v", err)
	}
	if err := items[0].Validate([]byte("BECAUSE OF SECURITY REASONS")); !errors.Is(err, ErrBlocked) {
		t.Errorf("a refusal was accepted: %v", err)
	}
	if late := RevenueReleaseItems(20270116); late != nil {
		t.Errorf("a day after the window still asks for pages: %+v", late)
	}
}
