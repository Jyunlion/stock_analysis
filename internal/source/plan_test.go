package source

import (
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

func TestMarginDaysPrecedeEachWeeksLastTradingDay(t *testing.T) {
	days := []market.Date{20260622, 20260623, 20260624, 20260625, 20260626, 20260629, 20260630}
	if got := MarginDays(days); len(got) != 1 || got[0] != 20260625 {
		t.Fatalf("got %v", got)
	}
}
