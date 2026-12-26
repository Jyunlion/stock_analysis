package source

import (
	"errors"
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
	foreign := ForeignRevenueItems(20080101, 20100228)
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
