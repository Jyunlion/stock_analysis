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
