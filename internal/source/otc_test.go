package source

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestParseFlowHistoryNetsEachInvestorPerDay(t *testing.T) {
	flows, err := ParseFlowHistory(fixture(t, "otc-flow-4180.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(flows, []market.Flow{{Date: 20121107, Foreign: 1000}, {Date: 20160705, Foreign: 7000}}) {
		t.Fatalf("%+v", flows)
	}
	flows, err = ParseFlowHistory([]byte(`{"status":200,"data":[
		{"date":"2020-01-02","name":"Dealer_self","buy":10,"sell":4},
		{"date":"2020-01-02","name":"Dealer_Hedging","buy":1,"sell":5},
		{"date":"2020-01-02","name":"Foreign_Dealer_Self","buy":9,"sell":0},
		{"date":"2020-01-02","name":"Investment_Trust","buy":0,"sell":3}]}`))
	if err != nil || !reflect.DeepEqual(flows, []market.Flow{{Date: 20200102, Trust: -3, Dealer: 2}}) {
		t.Fatalf("%+v %v", flows, err)
	}
	if _, err := ParseFlowHistory([]byte(`{"status":200,"data":[{"date":"2020-01-02","name":"Other"}]}`)); err == nil {
		t.Fatal("unknown investor accepted")
	}
}

func TestParseOTCActions(t *testing.T) {
	dividends, err := ParseDividendHistory(fixture(t, "otc-dividend-5483.json"))
	if err != nil || len(dividends) != 2 || dividends[0] != (CorporateAction{"5483", market.Action{Date: 20080804, PrevClose: 142, Reference: 128.04}}) {
		t.Fatalf("%+v %v", dividends, err)
	}
	par, err := ParseParValueHistory(fixture(t, "otc-parvalue.json"))
	if err != nil {
		t.Fatal(err)
	}
	split, err := ParseSplitHistory(fixture(t, "otc-split.json"))
	if err != nil || par[0] != split[0] || par[0].Reference != 31.2 {
		t.Fatalf("%+v %+v %v", par, split, err)
	}
	reductions, err := ParseReductionHistory([]byte(`{"status":200,"data":[{"date":"2015-03-02","stock_id":"5555","ClosingPriceonTheLastTradingDay":5,"PostReductionReferencePrice":10}]}`))
	if err != nil || reductions[0].Reference != 10 {
		t.Fatalf("%+v %v", reductions, err)
	}
	if _, err := ParseReductionHistory([]byte(`{"status":200,"data":[{"date":"2015-03-02","stock_id":"5555"}]}`)); err == nil {
		t.Fatal("reduction without prices accepted")
	}
}

func TestParseOTCSharesAndRevenues(t *testing.T) {
	shares, err := ParseShareHistory(fixture(t, "otc-shares-4180.json"))
	if err != nil || len(shares) != 2 || shares[0] != (market.ShareCount{Date: 20131203, Issued: 112606223}) {
		t.Fatalf("%+v %v", shares, err)
	}
	revenues, err := ParseRevenueHistory(fixture(t, "otc-revenue-5483.json"))
	if err != nil || !reflect.DeepEqual(revenues, []MonthlyRevenue{{200712, 695794000}, {200801, 703273000}}) {
		t.Fatalf("%+v %v", revenues, err)
	}
}

func TestOTCItemsAcceptEmptyButNotFailedResponses(t *testing.T) {
	items := append(OTCReferenceItems(20080101, 20241231), OTCItems(OTCPrice, []string{"5483"}, 20080101, 20241231)...)
	for kind := range otcSources {
		items = append(items, OTCItems(kind, []string{"5483"}, 20080101, 20241231)...)
	}
	seen := map[string]bool{}
	for _, item := range items {
		if seen[item.Key] || !strings.HasPrefix(item.URL, "https://api.finmindtrade.com/api/v4/data?dataset=TaiwanStock") {
			t.Errorf("%s: %s", item.Key, item.URL)
		}
		seen[item.Key] = true
		if err := item.Validate([]byte(`{"status":200,"data":[]}`)); err != nil {
			t.Errorf("%s rejected empty data: %v", item.Key, err)
		}
		if err := item.Validate([]byte(`{"status":402,"msg":"limit"}`)); err == nil || errors.Is(err, ErrNoData) {
			t.Errorf("%s accepted a quota error", item.Key)
		}
	}
}
