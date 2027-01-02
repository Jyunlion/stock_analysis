package trading

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	boardLot     = 1000
	tolerance    = 1e-9
	minTradeRate = 0.01
)

type Side string

const (
	Buy  Side = "buy"
	Sell Side = "sell"
)

type Lot string

const (
	Board Lot = "board"
	Odd   Lot = "odd"
)

type Order struct {
	Code   string
	Side   Side
	Lot    Lot
	Shares int
	Limit  float64
}

func (o Order) Value() float64 { return float64(o.Shares) * o.Limit }

type Quote struct {
	Price         float64
	PreviousClose float64
	ETF           bool
	Halted        bool
}

type Account struct {
	Cash     float64
	Holdings map[string]int
}

type Policy struct {
	PriceBand      float64
	MaxOrderValue  float64
	MaxDayValue    float64
	CommissionRate float64
	MinBoardFee    float64
	MinOddFee      float64
	AlreadyTraded  float64
	TradingDay     market.Date
	Rebalance      backtest.Config
}

func DefaultPolicy(day market.Date, maxOrderValue, maxDayValue float64) Policy {
	return Policy{
		PriceBand: 0.01, MaxOrderValue: maxOrderValue, MaxDayValue: maxDayValue,
		CommissionRate: 0.001425, MinBoardFee: 20, MinOddFee: 20, TradingDay: day,
		Rebalance: backtest.Config{MinTradeRate: minTradeRate, TrackTargets: true},
	}
}

func PlanSells(targets map[string]float64, account Account, quotes map[string]Quote, policy Policy) ([]Order, error) {
	equity, err := checkedEquity(targets, account, quotes, policy)
	if err != nil {
		return nil, err
	}
	var orders []Order
	for _, code := range slices.Sorted(maps.Keys(account.Holdings)) {
		held, quote := account.Holdings[code], quotes[code]
		if held == 0 || quote.Halted {
			continue
		}
		shares := held
		if targets[code] > 0 {
			current, target := float64(held)*quote.Price, targets[code]*equity
			if current <= target || !policy.Rebalance.WorthTrading(current, target, equity) {
				continue
			}
			shares = int(math.Floor(float64(held)*(1-target/current) + tolerance))
		}
		orders = append(orders, split(code, Sell, shares, policy.limit(Sell, quote))...)
	}
	return policy.withinCaps(orders)
}

func PlanBuys(targets map[string]float64, account Account, quotes map[string]Quote, policy Policy) ([]Order, error) {
	equity, err := checkedEquity(targets, account, quotes, policy)
	if err != nil {
		return nil, err
	}
	gaps := map[string]float64{}
	for code, weight := range targets {
		current, target := float64(account.Holdings[code])*quotes[code].Price, weight*equity
		if !quotes[code].Halted && target > current && policy.Rebalance.WorthTrading(current, target, equity) {
			gaps[code] = target - current
		}
	}
	buysAt := func(scale float64) []Order {
		var orders []Order
		for _, code := range slices.Sorted(maps.Keys(gaps)) {
			shares := int(math.Floor(gaps[code]*scale/quotes[code].Price + tolerance))
			orders = append(orders, split(code, Buy, shares, policy.limit(Buy, quotes[code]))...)
		}
		return orders
	}
	orders := buysAt(1)
	if policy.cost(orders) > account.Cash {
		orders = policy.largestAffordable(buysAt, account.Cash)
	}
	return policy.withinCaps(orders)
}

func (p Policy) largestAffordable(buysAt func(float64) []Order, cash float64) []Order {
	const steps = 40
	low, high := 0.0, 1.0
	for range steps {
		if middle := (low + high) / 2; p.cost(buysAt(middle)) <= cash {
			low = middle
		} else {
			high = middle
		}
	}
	return buysAt(low)
}

func (p Policy) cost(orders []Order) float64 {
	total := 0.0
	for _, order := range orders {
		minimum := p.MinBoardFee
		if order.Lot == Odd {
			minimum = p.MinOddFee
		}
		total += order.Value() + max(order.Value()*p.CommissionRate, minimum)
	}
	return total
}

func (p Policy) limit(side Side, quote Quote) float64 {
	down, up := market.PriceLimits(quote.PreviousClose, p.TradingDay, quote.ETF)
	if side == Buy {
		raw := quote.Price * (1 + p.PriceBand)
		tick := market.TickSize(raw, p.TradingDay, quote.ETF)
		return roundCents(min(math.Floor(raw/tick+tolerance)*tick, up))
	}
	raw := quote.Price * (1 - p.PriceBand)
	tick := market.TickSize(raw, p.TradingDay, quote.ETF)
	return roundCents(max(math.Ceil(raw/tick-tolerance)*tick, down))
}

func roundCents(price float64) float64 { return math.Round(price*100) / 100 }

func (p Policy) withinCaps(orders []Order) ([]Order, error) {
	total := p.AlreadyTraded
	for _, order := range orders {
		if order.Value() > p.MaxOrderValue {
			return nil, fmt.Errorf("%s %s order of %.0f exceeds the single order cap %.0f", order.Side, order.Code, order.Value(), p.MaxOrderValue)
		}
		total += order.Value()
	}
	if total > p.MaxDayValue {
		return nil, fmt.Errorf("orders of %.0f exceed the daily cap %.0f", total, p.MaxDayValue)
	}
	return orders, nil
}

func checkedEquity(targets map[string]float64, account Account, quotes map[string]Quote, policy Policy) (float64, error) {
	if len(targets) == 0 {
		return 0, errors.New("no targets: refusing to sell everything")
	}
	if !finite(account.Cash) || account.Cash < 0 {
		return 0, fmt.Errorf("invalid cash %g", account.Cash)
	}
	if !finite(policy.PriceBand) || policy.PriceBand < 0 || policy.PriceBand >= 0.1 {
		return 0, fmt.Errorf("invalid price band %g", policy.PriceBand)
	}
	total := 0.0
	for _, code := range slices.Sorted(maps.Keys(targets)) {
		weight := targets[code]
		if !finite(weight) || weight <= 0 {
			return 0, fmt.Errorf("invalid target %g of %s", weight, code)
		}
		if err := checkQuote(code, quotes); err != nil {
			return 0, err
		}
		total += weight
	}
	if total > 1+tolerance {
		return 0, fmt.Errorf("targets add up to %g, which needs leverage", total)
	}
	equity := account.Cash
	for _, code := range slices.Sorted(maps.Keys(account.Holdings)) {
		held := account.Holdings[code]
		if held < 0 {
			return 0, fmt.Errorf("negative holding %d of %s", held, code)
		}
		if held == 0 {
			continue
		}
		if err := checkQuote(code, quotes); err != nil {
			return 0, err
		}
		equity += float64(held) * quotes[code].Price
	}
	return equity, nil
}

func checkQuote(code string, quotes map[string]Quote) error {
	quote, ok := quotes[code]
	if !ok {
		return fmt.Errorf("no quote for %s", code)
	}
	if !finite(quote.Price) || !finite(quote.PreviousClose) || quote.Price <= 0 || quote.PreviousClose <= 0 {
		return fmt.Errorf("invalid quote for %s: price %g, previous close %g", code, quote.Price, quote.PreviousClose)
	}
	return nil
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func split(code string, side Side, shares int, limit float64) []Order {
	var orders []Order
	if board := shares / boardLot * boardLot; board > 0 {
		orders = append(orders, Order{code, side, Board, board, limit})
	}
	if odd := shares % boardLot; odd > 0 {
		orders = append(orders, Order{code, side, Odd, odd, limit})
	}
	return orders
}
