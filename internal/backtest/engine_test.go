package backtest

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type fixed map[string]float64

func (f fixed) Targets(market.View) map[string]float64 { return f }

type byDate map[market.Date]map[string]float64

func (b byDate) Targets(view market.View) map[string]float64 { return b[view.Date()] }

type followLastClose struct{}

func (followLastClose) Targets(view market.View) map[string]float64 {
	closes, ok := view.AdjustedCloses("1111", 2)
	if ok && closes[1] > closes[0] {
		return map[string]float64{"1111": 1}
	}
	return map[string]float64{}
}

var days = []market.Date{20240104, 20240105, 20240108, 20240109, 20240110, 20240111, 20240112, 20240115, 20240116}

func bars(prices ...[2]float64) []market.Bar {
	result := make([]market.Bar, len(prices))
	for i, p := range prices {
		result[i] = market.Bar{Open: p[0], High: max(p[0], p[1]), Low: min(p[0], p[1]), Close: p[1], Turnover: 1e8}
	}
	return result
}

func flat(price float64, count int) [][2]float64 {
	result := make([][2]float64, count)
	for i := range result {
		result[i] = [2]float64{price, price}
	}
	return result
}

func dataset(items ...*market.Instrument) *market.Dataset {
	ds := &market.Dataset{Days: days, Instruments: map[string]*market.Instrument{}}
	for _, in := range items {
		ds.Instruments[in.Code] = in
	}
	return ds
}

func config(costs Costs) Config {
	return Config{Start: days[0], End: days[len(days)-1], Cash: 1_000_000, Costs: costs, Limits: SingleAssetLimits()}
}

func run(t *testing.T, ds *market.Dataset, s Strategy, c Config) Result {
	t.Helper()
	result, err := Run(ds, s, c)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func finalEquity(r Result) float64 { return r.Curve[len(r.Curve)-1].Equity }

func TestOrdersFillAtNextOpenNotAtSignalClose(t *testing.T) {
	prices := flat(105, 9)
	prices[0] = [2]float64{100, 100}
	prices[1] = [2]float64{105, 108}
	result := run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(prices...)}), byDate{days[0]: {"1111": 1}}, config(Costs{}))
	units := math.Floor(1_000_000.0 / 105)
	want := 1_000_000 + units*(108-105)
	if math.Abs(result.Curve[1].Equity-want) > 1e-6 {
		t.Fatalf("equity = %v want %v", result.Curve[1].Equity, want)
	}
}

func TestDividendAndSplitDoNotChangeTotalReturn(t *testing.T) {
	prices := append(flat(100, 3), flat(25, 6)...)
	in := &market.Instrument{Code: "0050", Bars: bars(prices...), Actions: []market.Action{{Date: days[3], PrevClose: 100, Reference: 25}}}
	result := run(t, dataset(in), byDate{days[0]: {"0050": 1}}, config(Costs{}))
	if math.Abs(finalEquity(result)-1_000_000) > 1e-6 {
		t.Fatalf("equity = %v", finalEquity(result))
	}
	if m := Measure(result); m.MaxDrawdown > 1e-9 {
		t.Fatalf("split created drawdown %v", m.MaxDrawdown)
	}
}

func TestRoundTripChargesCommissionTaxAndSlippage(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(100, 9)...)}
	result := run(t, dataset(in), byDate{days[0]: {"1111": 0.5}, days[1]: {}}, config(DefaultCosts()))
	units := math.Floor(500_000 / 1.001425 / 100.5)
	buy, sell := units*100.5, units*99.5
	want := 1_000_000 - buy*1.001425 + sell*(1-0.001425-0.003)
	if math.Abs(finalEquity(result)-want) > 1e-6 {
		t.Fatalf("equity = %v want %v", finalEquity(result), want)
	}
	if math.Abs(1_000_000-finalEquity(result)-result.Costs) > 1e-6 {
		t.Fatalf("reported costs %v do not explain the loss", result.Costs)
	}
}

func TestEveryCostCanBeDoubled(t *testing.T) {
	doubled := reflect.ValueOf(Costs{1, 1, 1, 1, 1, 1, 1}.Times(2))
	for i := range doubled.NumField() {
		if doubled.Field(i).Float() != 2 {
			t.Errorf("%s was not doubled", doubled.Type().Field(i).Name)
		}
	}
}

func TestSlippageIsAtLeastTheConfiguredTicks(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(20, 9)...)}
	result := run(t, dataset(in), byDate{days[0]: {"1111": 0.5}, days[1]: {}}, config(Costs{SlippageRate: 0.001, SlippageTicks: 1}))
	units := math.Floor(500_000 / 20.05)
	if want := 1_000_000 - units*0.1; math.Abs(finalEquity(result)-want) > 1e-6 {
		t.Fatalf("equity = %v want %v", finalEquity(result), want)
	}
	if math.Abs(1_000_000-finalEquity(result)-result.Costs) > 1e-6 {
		t.Fatalf("reported costs %v do not explain the loss", result.Costs)
	}
}

func TestOddLotsCostExtraOnlyBeyondWholeLots(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(100, 9)...)}
	costs := Costs{OddLotRate: 0.01}
	result := run(t, dataset(in), byDate{days[0]: {"1111": 0.25}, days[1]: {}}, config(costs))
	units := math.Floor(250_000 / 101.0)
	odd := units - 2000
	if want := 2 * odd * 100 * 0.01; math.Abs(result.Costs-want) > 1e-6 || math.Abs(1_000_000-finalEquity(result)-want) > 1e-6 {
		t.Fatalf("costs=%v lost=%v want %v", result.Costs, 1_000_000-finalEquity(result), want)
	}
}

func TestLimitUpBlocksBuying(t *testing.T) {
	prices := flat(110, 9)
	prices[0] = [2]float64{100, 100}
	result := run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(prices...)}), byDate{days[0]: {"1111": 1}}, config(Costs{}))
	if result.Trades != 0 || len(result.Unfilled) != 1 {
		t.Fatalf("trades=%d blocked=%d", result.Trades, len(result.Unfilled))
	}
	if want := (Unfilled{Date: days[1], Code: "1111", AtLimit: true}); result.Unfilled[0] != want {
		t.Fatalf("got %+v want %+v", result.Unfilled[0], want)
	}
}

func TestHaltedStockIsReportedSeparatelyFromPriceLimits(t *testing.T) {
	halted := bars(flat(100, 9)...)
	halted[2], halted[3] = market.Bar{}, market.Bar{}
	strategy := byDate{days[0]: {"1111": 1}, days[1]: {}}
	result := run(t, dataset(&market.Instrument{Code: "1111", Bars: halted}), strategy, config(Costs{}))
	want := []Unfilled{{Date: days[2], Code: "1111", Selling: true}, {Date: days[3], Code: "1111", Selling: true}}
	if !reflect.DeepEqual(result.Unfilled, want) || len(result.Holdings) != 0 {
		t.Fatalf("unfilled = %+v holdings = %+v", result.Unfilled, result.Holdings)
	}
}

func TestLimitDownDelaysExitUntilTradable(t *testing.T) {
	prices := flat(100, 9)
	prices[2] = [2]float64{90, 90}
	for i := 3; i < 9; i++ {
		prices[i] = [2]float64{85, 85}
	}
	strategy := byDate{days[0]: {"1111": 1}, days[1]: {}}
	result := run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(prices...)}), strategy, config(Costs{}))
	if result.Trades != 2 || len(result.Unfilled) != 1 || math.Abs(finalEquity(result)-850_000) > 1e-6 {
		t.Fatalf("trades=%d blocked=%d equity=%v", result.Trades, len(result.Unfilled), finalEquity(result))
	}
}

func TestDelistedHoldingIsSettledAndReported(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(100, 4)...), DelistedOn: days[5]}
	result := run(t, dataset(in), byDate{days[0]: {"1111": 1}}, config(Costs{}))
	if len(result.Settlements) != 1 || result.Settlements[0].Date != days[5] {
		t.Fatalf("settlements = %+v", result.Settlements)
	}
}

func TestChangingTheFutureDoesNotChangeThePast(t *testing.T) {
	prices := [][2]float64{{100, 100}, {101, 102}, {103, 104}, {104, 103}, {103, 105}, {105, 106}, {106, 107}, {107, 108}, {108, 109}}
	original := run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(prices...)}), followLastClose{}, config(DefaultCosts()))
	for i := 7; i < 9; i++ {
		prices[i] = [2]float64{99, 98}
	}
	changed := run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(prices...)}), followLastClose{}, config(DefaultCosts()))
	if !reflect.DeepEqual(original.Curve[:7], changed.Curve[:7]) {
		t.Fatal("past equity depends on future prices")
	}
}

func TestLeverageAndConcentrationAreRejected(t *testing.T) {
	ds := dataset(&market.Instrument{Code: "1111", Bars: bars(flat(100, 9)...)}, &market.Instrument{Code: "2222", Bars: bars(flat(100, 9)...)})
	c := config(Costs{})
	c.Limits = StockLimits()
	if _, err := Run(ds, fixed{"1111": 0.21}, c); err == nil {
		t.Fatal("overweight position accepted")
	}
	ds.Instruments["0050"] = &market.Instrument{Code: "0050", Bars: bars(flat(100, 9)...)}
	if _, err := Run(ds, fixed{"0050": 0.5}, c); err != nil {
		t.Fatalf("diversified fund rejected: %v", err)
	}
	if _, err := Run(ds, fixed{"0050": 0.51}, c); err == nil {
		t.Fatal("overweight fund accepted")
	}
	c.Limits = Limits{MaxPositions: 5, MaxWeight: 0.6}
	if _, err := Run(ds, fixed{"1111": 0.6, "2222": 0.6}, c); err == nil {
		t.Fatal("leverage accepted")
	}
}

func TestMeasureFindsPeakToTroughDrawdown(t *testing.T) {
	m := Measure(Result{Curve: []Point{{20230101, 100}, {20230601, 120}, {20230901, 90}, {20240101, 110}}})
	if math.Abs(m.MaxDrawdown-0.25) > 1e-9 || math.Abs(m.TotalReturn-0.1) > 1e-9 {
		t.Fatalf("%+v", m)
	}
}

func TestPassRequiresBothConditions(t *testing.T) {
	benchmark := Metrics{TotalReturn: 1, MaxDrawdown: 0.3}
	if !Passes(Metrics{TotalReturn: 1.1, MaxDrawdown: 0.3}, benchmark) ||
		Passes(Metrics{TotalReturn: 1.1, MaxDrawdown: 0.31}, benchmark) ||
		Passes(Metrics{TotalReturn: 1, MaxDrawdown: 0.1}, benchmark) {
		t.Fatal("pass rule is wrong")
	}
}

func TestHoldingCostFollowsPartialSalesAndSplits(t *testing.T) {
	prices := append(flat(100, 3), flat(25, 6)...)
	in := &market.Instrument{Code: "0050", Bars: bars(prices...), Actions: []market.Action{{Date: days[3], PrevClose: 100, Reference: 25}}}
	result := run(t, dataset(in), byDate{days[0]: {"0050": 1}, days[6]: {"0050": 0.5}}, config(Costs{CommissionRate: 0.001}))
	bought, held := result.Fills[0], result.Holdings[0]
	paid := bought.Units*bought.Price + bought.Fees
	left := held.Units / (bought.Units * 4)
	if left > 0.51 || left < 0.49 || math.Abs(held.Cost-paid*left) > 1e-6 {
		t.Fatalf("kept %.3f of the position with cost %v, paid %v", left, held.Cost, paid)
	}
}

func TestFillsAndHoldingsExplainCash(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(100, 9)...)}
	result := run(t, dataset(in), byDate{days[0]: {"1111": 0.5}}, config(DefaultCosts()))
	if len(result.Fills) != 1 || len(result.Holdings) != 1 || result.Next != nil {
		t.Fatalf("fills=%v holdings=%v next=%v", result.Fills, result.Holdings, result.Next)
	}
	fill := result.Fills[0]
	if fill.Date != days[1] || fill.Units != result.Holdings[0].Units || math.Abs(1_000_000-fill.Units*fill.Price-fill.Fees-result.Cash) > 1e-6 {
		t.Fatalf("fill %+v does not explain cash %v", fill, result.Cash)
	}
}

func TestPreviewReturnsTargetsWithoutTradingOnFirstDay(t *testing.T) {
	in := &market.Instrument{Code: "1111", Bars: bars(flat(100, 9)...)}
	options := config(Costs{})
	options.End = days[0]
	if _, err := Run(dataset(in), byDate{}, options); err == nil {
		t.Fatal("a single day is not a backtest")
	}
	options.PreviewNext = true
	result := run(t, dataset(in), byDate{days[0]: {"1111": 1}}, options)
	if result.Next["1111"] != 1 || len(result.Fills) != 0 || result.Cash != 1_000_000 {
		t.Fatalf("%+v", result)
	}
}

func TestLastYearsKeepsOnlyTheRecentPeriod(t *testing.T) {
	result := Result{Curve: []Point{{20200102, 100}, {20201231, 200}, {20210630, 150}, {20231231, 300}}}
	recent, ok := LastYears(result, 3)
	if !ok || recent.Curve[0].Date != 20201231 || recent.InitialCash != 200 {
		t.Fatalf("recent = %+v %v", recent, ok)
	}
	if _, ok := LastYears(result, 10); ok {
		t.Fatal("a short history has no last ten years")
	}
}

func TestOddsOfBeatingFollowTheHistoricalEdge(t *testing.T) {
	curve := func(gain func(day int) float64) Result {
		points := []Point{{20200101, 100}}
		for day := range 600 {
			points = append(points, Point{20200102, points[day].Equity * (1 + gain(day))})
		}
		return Result{Curve: points}
	}
	flat := curve(func(int) float64 { return 0 })
	better := curve(func(int) float64 { return 0.001 })
	noisy := curve(func(day int) float64 { return 0.02*float64(day/20%2) - 0.0099 })
	if odds, ok := OddsOfBeating(better, flat, 1); !ok || odds != 1 {
		t.Errorf("steady winner = %v %v", odds, ok)
	}
	if odds, ok := OddsOfBeating(flat, better, 1); !ok || odds != 0 {
		t.Errorf("steady loser = %v %v", odds, ok)
	}
	if odds, ok := OddsOfBeating(noisy, flat, 1); !ok || odds < 0.3 || odds > 0.7 {
		t.Errorf("coin flip = %v %v", odds, ok)
	}
	if _, ok := OddsOfBeating(Result{Curve: flat.Curve[:100]}, Result{Curve: flat.Curve[:100]}, 1); ok {
		t.Error("a short history gave an estimate")
	}
}

func TestWeeklyReturnsCompoundToTheTotal(t *testing.T) {
	result := Result{Curve: []Point{
		{Date: 20261228, Equity: 100}, {Date: 20261229, Equity: 110}, {Date: 20261231, Equity: 121},
		{Date: 20270104, Equity: 60.5}, {Date: 20270105, Equity: 121},
	}}
	weeks := Weekly(result)
	if len(weeks) != 2 || weeks[0].End != 20261231 || weeks[1].End != 20270105 {
		t.Fatalf("%+v", weeks)
	}
	if math.Abs(weeks[0].Return-0.21) > 1e-12 || math.Abs(weeks[1].Return) > 1e-12 {
		t.Fatalf("%+v", weeks)
	}
	if len(Weekly(Result{})) != 0 {
		t.Fatal("empty result has weeks")
	}
}

type everyDay struct{ calls int }

func (e *everyDay) Targets(market.View) map[string]float64 {
	e.calls++
	return map[string]float64{"1111": 1}
}

func (e *everyDay) DecidesDaily() bool { return true }

func TestDailyStrategyDecidesAfterEveryClose(t *testing.T) {
	strategy := &everyDay{}
	run(t, dataset(&market.Instrument{Code: "1111", Bars: bars(flat(10, len(days))...)}), strategy, config(Costs{}))
	if strategy.calls != len(days) {
		t.Fatalf("decided %d times in %d days", strategy.calls, len(days))
	}
}

type decisionLog struct{ days *[]market.Date }

func (d decisionLog) Targets(view market.View) map[string]float64 {
	*d.days = append(*d.days, view.Date())
	return map[string]float64{}
}

func TestTradeWeekdayChoosesWhichDayOfTheWeekToTrade(t *testing.T) {
	for weekday, want := range map[time.Weekday][]market.Date{
		firstTradingDayOfWeek: {20240104, 20240105, 20240112},
		time.Monday:           {20240104, 20240105, 20240112},
		time.Tuesday:          {20240104, 20240108, 20240115},
		time.Wednesday:        {20240104, 20240109},
		time.Friday:           {20240104, 20240111},
	} {
		c := config(Costs{})
		c.TradeWeekday = weekday
		var decided []market.Date
		run(t, dataset(), decisionLog{&decided}, c)
		if !reflect.DeepEqual(decided, want) {
			t.Errorf("%s: decided on %v, want %v", weekday, decided, want)
		}
	}
	ds := dataset()
	ds.Days = []market.Date{20240104, 20240105, 20240109, 20240110}
	c := config(Costs{})
	c.TradeWeekday = time.Monday
	var decided []market.Date
	run(t, ds, decisionLog{&decided}, c)
	if want := []market.Date{20240104, 20240105}; !reflect.DeepEqual(decided, want) {
		t.Errorf("a closed Monday should trade on the next open day: decided on %v, want %v", decided, want)
	}
}
