package trading

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func at(price float64) Quote { return Quote{Price: price, PreviousClose: price} }

func policy() Policy { return DefaultPolicy(20270302, 1e6, 2e6) }

func TestBuysSplitIntoBoardAndOddLots(t *testing.T) {
	account := Account{Cash: 200_000}
	got, err := PlanBuys(map[string]float64{"2609": 0.5, "2330": 0.1}, account, map[string]Quote{"2609": at(62.5), "2330": at(1500)}, policy())
	want := []Order{{"2330", Buy, Odd, 13, 1515}, {"2609", Buy, Board, 1000, 63.1}, {"2609", Buy, Odd, 600, 63.1}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
}

func TestSellsExitTrimAndKeep(t *testing.T) {
	account := Account{Cash: 100_000, Holdings: map[string]int{"1111": 1500, "2222": 3000, "3333": 1000, "4444": 50}}
	quotes := map[string]Quote{"1111": at(40), "2222": at(40), "3333": at(40), "4444": {Price: 40, PreviousClose: 40, Halted: true}}
	got, err := PlanSells(map[string]float64{"2222": 0.2, "3333": 0.124}, account, quotes, policy())
	want := []Order{{"1111", Sell, Board, 1000, 39.6}, {"1111", Sell, Odd, 500, 39.6}, {"2222", Sell, Board, 1000, 39.6}, {"2222", Sell, Odd, 390, 39.6}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
}

func TestBuysNeverCostMoreThanCash(t *testing.T) {
	for _, cash := range []float64{0, 15, 5_000, 31_234, 99_999} {
		account := Account{Cash: cash, Holdings: map[string]int{"9999": 5000}}
		quotes := map[string]Quote{"1111": at(33.35), "2222": at(612), "3333": at(98.7), "9999": at(40)}
		rules := policy()
		orders, err := PlanBuys(map[string]float64{"1111": 0.4, "2222": 0.3, "3333": 0.3}, account, quotes, rules)
		if err != nil || rules.cost(orders) > cash {
			t.Fatalf("cash %g: orders cost %g, %v", cash, rules.cost(orders), err)
		}
		if cash > 30_000 && len(orders) < 3 {
			t.Errorf("cash %g should be shared by all three stocks: %v", cash, orders)
		}
	}
}

func TestLimitStaysInsideBandAndDailyLimits(t *testing.T) {
	rules := policy()
	nearUp := Quote{Price: 109.5, PreviousClose: 100}
	if got := rules.limit(Buy, nearUp); got != 110 {
		t.Errorf("buy limit %g, want the daily limit 110", got)
	}
	nearDown := Quote{Price: 90.5, PreviousClose: 100}
	if got := rules.limit(Sell, nearDown); got != 90 {
		t.Errorf("sell limit %g, want the daily limit 90", got)
	}
	for _, price := range []float64{9.87, 49.95, 99.9, 498.5, 995, 1505} {
		buy, sell := rules.limit(Buy, at(price)), rules.limit(Sell, at(price))
		if buy < price || buy > price*1.01+1e-9 || sell > price || sell < price*0.99-1e-9 {
			t.Errorf("price %g: buy %g, sell %g leave the band", price, buy, sell)
		}
	}
}

func TestUnsafeInputStopsTrading(t *testing.T) {
	good, account := map[string]Quote{"1111": at(50)}, Account{Cash: 10_000}
	half := map[string]float64{"1111": 0.5}
	small, used := policy(), policy()
	small.MaxOrderValue = 1_000
	used.AlreadyTraded = used.MaxDayValue
	for name, c := range map[string]struct {
		targets map[string]float64
		account Account
		quotes  map[string]Quote
		policy  Policy
		want    string
	}{
		"no targets":       {nil, account, good, policy(), "no targets"},
		"leverage":         {map[string]float64{"1111": 1.1}, account, good, policy(), "leverage"},
		"bad weight":       {map[string]float64{"1111": math.NaN()}, account, good, policy(), "invalid target"},
		"missing quote":    {map[string]float64{"2222": 0.5}, account, good, policy(), "no quote"},
		"zero price":       {half, account, map[string]Quote{"1111": at(0)}, policy(), "invalid quote"},
		"unknown holding":  {half, Account{Cash: 1, Holdings: map[string]int{"3333": 5}}, good, policy(), "no quote"},
		"short holding":    {half, Account{Cash: 1, Holdings: map[string]int{"1111": -5}}, good, policy(), "negative holding"},
		"negative cash":    {half, Account{Cash: -1}, good, policy(), "invalid cash"},
		"single order cap": {half, account, good, small, "single order cap"},
		"daily cap":        {half, account, good, used, "daily cap"},
	} {
		if _, err := PlanBuys(c.targets, c.account, c.quotes, c.policy); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: got %v, want %q", name, err, c.want)
		}
	}
}
