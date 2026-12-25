package source

import (
	"errors"
	"strings"
	"testing"
)

func TestParseHistoryReadsDailyBars(t *testing.T) {
	bars, err := ParseHistory(fixture(t, "history-2330.json"), "2330")
	if err != nil {
		t.Fatal(err)
	}
	if len(bars) != 2 || bars[0].Date != 20080102 || bars[0].Open != 62 || bars[0].High != 62 || bars[0].Low != 60.2 || bars[0].Close != 60.5 || bars[0].Turnover != 2372467178 {
		t.Fatalf("%+v", bars)
	}
}

func TestParseHistoryRejectsBadResponses(t *testing.T) {
	for name, body := range map[string]string{
		"quota":      `{"msg":"Requests reach the upper limit.","status":402}`,
		"other code": `{"status":200,"data":[{"date":"2008-01-02","stock_id":"2317"}]}`,
		"bad date":   `{"status":200,"data":[{"date":"","stock_id":"2330"}]}`,
		"no data":    `{"status":200}`,
		"not json":   `<html>`,
	} {
		if _, err := ParseHistory([]byte(body), "2330"); err == nil || errors.Is(err, ErrNoData) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := ParseHistory([]byte(`{"status":200,"data":[]}`), "2330"); !errors.Is(err, ErrNoData) {
		t.Errorf("empty history: %v", err)
	}
}

func TestHistoryItemsAcceptStocksWithoutHistory(t *testing.T) {
	items := HistoryItems([]string{"2330"}, 20080101, 20120502)
	if len(items) != 1 || items[0].Key != "history/2330" || !strings.Contains(items[0].URL, "data_id=2330&start_date=2008-01-01&end_date=2012-05-02") {
		t.Fatalf("%+v", items)
	}
	if err := items[0].Validate([]byte(`{"status":200,"data":[]}`)); err != nil {
		t.Fatal(err)
	}
}
