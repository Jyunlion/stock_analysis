package backtest

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type Strategy interface {
	Targets(view market.View) map[string]float64
}

type DailyStrategy interface {
	Strategy
	DecidesDaily() bool
}

type Costs struct {
	CommissionRate float64
	MinCommission  float64
	StockTaxRate   float64
	ETFTaxRate     float64
	SlippageRate   float64
	SlippageTicks  float64
	OddLotRate     float64
}

const boardLot = 1000

const firstTradingDayOfWeek time.Weekday = 0

func (c Costs) Times(factor float64) Costs {
	return Costs{
		CommissionRate: c.CommissionRate * factor, MinCommission: c.MinCommission * factor,
		StockTaxRate: c.StockTaxRate * factor, ETFTaxRate: c.ETFTaxRate * factor,
		SlippageRate: c.SlippageRate * factor, SlippageTicks: c.SlippageTicks * factor,
		OddLotRate: c.OddLotRate * factor,
	}
}

func (c Costs) slippage(price, units float64, date market.Date, etf bool) float64 {
	oddShare := math.Mod(units, boardLot) / units
	return max(price*c.SlippageRate, c.SlippageTicks*market.TickSize(price, date, etf)) + price*c.OddLotRate*oddShare
}

func (c Costs) commission(value float64) float64 {
	return max(value*c.CommissionRate, c.MinCommission)
}

func (c Costs) taxRate(in *market.Instrument) float64 {
	if in.IsETF() {
		return c.ETFTaxRate
	}
	return c.StockTaxRate
}

func (c Costs) SellingFees(in *market.Instrument, value float64) float64 {
	return c.commission(value) + value*c.taxRate(in)
}

func DefaultCosts() Costs {
	return Costs{CommissionRate: 0.001425, MinCommission: 20, StockTaxRate: 0.003, ETFTaxRate: 0.001, SlippageRate: 0.001, SlippageTicks: 1}
}

const targetDriftShare = 0.25

type Limits struct {
	MaxPositions int
	MaxWeight    float64
	MaxETFWeight float64
}

func (l Limits) weightOf(in *market.Instrument) float64 {
	if in.IsETF() {
		return l.MaxETFWeight
	}
	return l.MaxWeight
}

func StockLimits() Limits { return Limits{MaxPositions: 11, MaxWeight: 0.20, MaxETFWeight: 0.50} }

func (l Limits) Staggered(tranches int) Limits {
	l.MaxPositions *= tranches
	return l
}

func SingleAssetLimits() Limits { return Limits{MaxPositions: 1, MaxWeight: 1, MaxETFWeight: 1} }

type Config struct {
	Start, End   market.Date
	Cash         float64
	Costs        Costs
	Limits       Limits
	MinTradeRate float64
	TrackTargets bool
	PreviewNext  bool
	TradeWeekday time.Weekday
}

type Point struct {
	Date   market.Date
	Equity float64
}

type Settlement struct {
	Date market.Date
	Code string
	Cash float64
}

type Fill struct {
	Date  market.Date
	Code  string
	Units float64
	Price float64
	Fees  float64
}

type Unfilled struct {
	Date    market.Date
	Code    string
	Selling bool
	AtLimit bool
}

type Holding struct {
	Code  string
	Units float64
	Price float64
	Cost  float64
}

type Result struct {
	Curve       []Point
	InitialCash float64
	Costs       float64
	TradedValue float64
	Trades      int
	Unfilled    []Unfilled
	Settlements []Settlement
	Fills       []Fill
	Holdings    []Holding
	Cash        float64
	Next        map[string]float64
}

type position struct {
	units float64
	price float64
	cost  float64
}

type simulation struct {
	dataset   *market.Dataset
	config    Config
	cash      float64
	positions map[string]*position
	exits     map[string]bool
	trims     map[string]float64
	result    Result
}

func Run(ds *market.Dataset, strategy Strategy, config Config) (Result, error) {
	if config.Cash <= 0 {
		return Result{}, errors.New("cash must be positive")
	}
	first, last := ds.IndexOnOrAfter(config.Start), ds.IndexOnOrBefore(config.End)
	if last < first || (last == first && !config.PreviewNext) {
		return Result{}, fmt.Errorf("no trading days between %s and %s", config.Start, config.End)
	}
	s := &simulation{
		dataset: ds, config: config, cash: config.Cash,
		positions: map[string]*position{}, exits: map[string]bool{}, trims: map[string]float64{},
		result: Result{InitialCash: config.Cash},
	}
	targets, err := s.decide(strategy, first)
	if err != nil {
		return Result{}, err
	}
	daily, ok := strategy.(DailyStrategy)
	everyDay := ok && daily.DecidesDaily()
	s.record(first)
	for day := first + 1; day <= last; day++ {
		s.applyActions(day)
		s.settleDelisted(day)
		s.trade(day, targets)
		targets = nil
		s.markToClose(day)
		s.record(day)
		if everyDay || s.tradesNextDay(day) {
			if targets, err = s.decide(strategy, day); err != nil {
				return Result{}, err
			}
		}
	}
	if s.config.PreviewNext {
		if s.result.Next, err = s.decide(strategy, last); err != nil {
			return Result{}, err
		}
	}
	s.result.Cash = s.cash
	for _, code := range sortedKeys(s.positions) {
		s.result.Holdings = append(s.result.Holdings, Holding{code, s.positions[code].units, s.positions[code].price, s.positions[code].cost})
	}
	return s.result, nil
}

func (s *simulation) tradesNextDay(day int) bool {
	if day+1 >= len(s.dataset.Days) {
		return false
	}
	today, next := s.dataset.Days[day], s.dataset.Days[day+1]
	if s.config.TradeWeekday == firstTradingDayOfWeek {
		return !today.SameWeek(next)
	}
	for date := today.Time().AddDate(0, 0, 1); market.DateOf(date) <= next; date = date.AddDate(0, 0, 1) {
		if date.Weekday() == s.config.TradeWeekday {
			return true
		}
	}
	return false
}

func (s *simulation) decide(strategy Strategy, day int) (map[string]float64, error) {
	targets := strategy.Targets(market.NewView(s.dataset, day))
	if targets == nil {
		return nil, nil
	}
	if len(targets) > s.config.Limits.MaxPositions {
		return nil, fmt.Errorf("%s: %d positions exceed limit %d", s.dataset.Days[day], len(targets), s.config.Limits.MaxPositions)
	}
	total := 0.0
	for code, weight := range targets {
		in, ok := s.dataset.Instruments[code]
		if !ok {
			return nil, fmt.Errorf("unknown instrument %s", code)
		}
		if math.IsNaN(weight) || weight <= 0 || weight > s.config.Limits.weightOf(in)+1e-9 {
			return nil, fmt.Errorf("%s: weight %.4f of %s is outside limit", s.dataset.Days[day], weight, code)
		}
		total += weight
	}
	if total > 1+1e-9 {
		return nil, fmt.Errorf("%s: total weight %.4f needs leverage", s.dataset.Days[day], total)
	}
	return targets, nil
}

func (s *simulation) applyActions(day int) {
	for code, held := range s.positions {
		if action, ok := s.dataset.Instruments[code].ActionOn(s.dataset.Days[day]); ok {
			held.units *= action.UnitMultiplier()
			held.price = action.Reference
		}
	}
}

func (s *simulation) settleDelisted(day int) {
	for _, code := range sortedKeys(s.positions) {
		in := s.dataset.Instruments[code]
		if in.DelistedOn == 0 || in.DelistedOn > s.dataset.Days[day] {
			continue
		}
		held := s.positions[code]
		value := held.units * held.price
		cost := s.config.Costs.SellingFees(in, value)
		s.cash += value - cost
		s.result.Costs += cost
		s.result.Settlements = append(s.result.Settlements, Settlement{s.dataset.Days[day], code, value - cost})
		delete(s.positions, code)
		delete(s.exits, code)
		delete(s.trims, code)
	}
}

func (c Config) WorthTrading(current, target, equity float64) bool {
	gap := math.Abs(target - current)
	return gap > c.MinTradeRate*equity || (c.TrackTargets && gap >= targetDriftShare*max(target, current)-1e-9 && gap > 0)
}

func (s *simulation) trade(day int, targets map[string]float64) {
	equity := s.equity()
	desired := map[string]float64{}
	if targets != nil {
		clear(s.exits)
		clear(s.trims)
		for _, code := range sortedKeys(s.positions) {
			held := s.positions[code]
			current, value := held.units*held.price, targets[code]*equity
			if value == 0 {
				s.exits[code] = true
			} else if current > value && s.config.WorthTrading(current, value, equity) {
				s.trims[code] = 1 - value/current
			}
		}
		for code, weight := range targets {
			desired[code] = weight * equity
		}
	}
	s.trim(day)
	for _, code := range sortedKeys(s.exits) {
		if s.sell(day, code, s.positions[code].units) {
			delete(s.exits, code)
		}
	}
	s.buyAll(day, desired, equity)
}

func (s *simulation) trim(day int) {
	for _, code := range sortedKeys(s.trims) {
		units := s.positions[code].units * s.trims[code]
		if s.config.TrackTargets {
			units = math.Floor(units)
		}
		if units == 0 || s.sell(day, code, units) || !s.config.TrackTargets {
			delete(s.trims, code)
		}
	}
}

func (s *simulation) buyAll(day int, desired map[string]float64, equity float64) {
	budgets := map[string]float64{}
	needed := 0.0
	for _, code := range sortedKeys(desired) {
		current := 0.0
		if held := s.positions[code]; held != nil {
			current = held.units * held.price
		}
		if gap := desired[code] - current; gap > 0 && s.config.WorthTrading(current, desired[code], equity) {
			budgets[code] = gap
			needed += gap
		}
	}
	affordable := 1.0
	if s.config.TrackTargets && needed > s.cash {
		affordable = s.cash / needed
	}
	for _, code := range sortedKeys(budgets) {
		s.buy(day, code, budgets[code]*affordable)
	}
}

func (s *simulation) quote(day int, code string) (open, down, up float64, ok bool) {
	in := s.dataset.Instruments[code]
	bar, exists := in.BarAt(day)
	if !exists || !bar.Traded() {
		return 0, 0, 0, false
	}
	reference := 0.0
	if action, found := in.ActionOn(s.dataset.Days[day]); found {
		reference = action.Reference
	} else {
		for d := day - 1; d >= in.FirstDay && reference == 0; d-- {
			if previous, _ := in.BarAt(d); previous.Traded() {
				reference = previous.Close
			}
		}
	}
	if reference == 0 {
		return bar.Open, 0, math.Inf(1), true
	}
	down, up = market.PriceLimits(reference, s.dataset.Days[day], in.IsETF())
	return bar.Open, down, up, true
}

func (s *simulation) sell(day int, code string, units float64) bool {
	open, down, _, ok := s.quote(day, code)
	if !ok || open <= down+1e-6 {
		s.result.Unfilled = append(s.result.Unfilled, Unfilled{s.dataset.Days[day], code, true, ok})
		return false
	}
	held := s.positions[code]
	units = min(units, held.units)
	slippage := s.config.Costs.slippage(open, units, s.dataset.Days[day], s.dataset.Instruments[code].IsETF())
	value := units * (open - slippage)
	fees := s.config.Costs.SellingFees(s.dataset.Instruments[code], value)
	s.cash += value - fees
	s.addTrade(value, fees+units*slippage)
	s.result.Fills = append(s.result.Fills, Fill{s.dataset.Days[day], code, -units, value / units, fees})
	held.cost *= 1 - units/held.units
	held.units -= units
	held.price = open
	if held.units < 1e-6 {
		delete(s.positions, code)
	}
	return true
}

func (s *simulation) buy(day int, code string, budget float64) {
	open, _, up, ok := s.quote(day, code)
	if !ok || open >= up-1e-6 {
		s.result.Unfilled = append(s.result.Unfilled, Unfilled{s.dataset.Days[day], code, false, ok})
		return
	}
	date, etf := s.dataset.Days[day], s.dataset.Instruments[code].IsETF()
	budget = min(budget, s.cash)
	spendable := min(budget/(1+s.config.Costs.CommissionRate), budget-s.config.Costs.MinCommission)
	units := math.Floor(spendable / (open + s.config.Costs.slippage(open, 1, date, etf)))
	if units < 1 {
		return
	}
	slippage := s.config.Costs.slippage(open, units, date, etf)
	price := open + slippage
	value := units * price
	fees := s.config.Costs.commission(value)
	s.cash -= value + fees
	s.addTrade(value, fees+units*slippage)
	s.result.Fills = append(s.result.Fills, Fill{s.dataset.Days[day], code, units, price, fees})
	held := s.positions[code]
	if held == nil {
		held = &position{}
		s.positions[code] = held
	}
	held.cost += value + fees
	held.units += units
	held.price = open
}

func (s *simulation) addTrade(value, cost float64) {
	s.result.Trades++
	s.result.TradedValue += value
	s.result.Costs += cost
}

func (s *simulation) markToClose(day int) {
	for code, held := range s.positions {
		if bar, ok := s.dataset.Instruments[code].BarAt(day); ok && bar.Traded() {
			held.price = bar.Close
		}
	}
}

func (s *simulation) equity() float64 {
	total := s.cash
	for _, code := range sortedKeys(s.positions) {
		held := s.positions[code]
		total += held.units * held.price
	}
	return total
}

func (s *simulation) record(day int) {
	s.result.Curve = append(s.result.Curve, Point{s.dataset.Days[day], s.equity()})
}

func sortedKeys[V any](items map[string]V) []string {
	keys := make([]string, 0, len(items))
	for key := range items {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
