package backtest

import (
	"math"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const tradingDaysPerYear = 245

type Metrics struct {
	TotalReturn float64
	CAGR        float64
	MaxDrawdown float64
	Volatility  float64
	Sharpe      float64
	Turnover    float64
	CostRate    float64
}

func Measure(result Result) Metrics {
	curve := result.Curve
	if len(curve) < 2 {
		return Metrics{}
	}
	first, last := curve[0], curve[len(curve)-1]
	years := last.Date.Time().Sub(first.Date.Time()).Hours() / 24 / 365.25
	growth := last.Equity / first.Equity
	peak, drawdown, sum, squares, equitySum := first.Equity, 0.0, 0.0, 0.0, first.Equity
	for i := 1; i < len(curve); i++ {
		equity := curve[i].Equity
		change := equity/curve[i-1].Equity - 1
		sum += change
		squares += change * change
		equitySum += equity
		peak = max(peak, equity)
		drawdown = max(drawdown, 1-equity/peak)
	}
	n := float64(len(curve) - 1)
	mean := sum / n
	deviation := math.Sqrt(max(0, squares/n-mean*mean))
	metrics := Metrics{
		TotalReturn: growth - 1,
		CAGR:        math.Pow(growth, 1/years) - 1,
		MaxDrawdown: drawdown,
		Volatility:  deviation * math.Sqrt(tradingDaysPerYear),
		Turnover:    result.TradedValue / (equitySum / float64(len(curve))) / years,
		CostRate:    result.Costs / (equitySum / float64(len(curve))) / years,
	}
	if deviation > 0 {
		metrics.Sharpe = mean / deviation * math.Sqrt(tradingDaysPerYear)
	}
	return metrics
}

func Passes(strategy, benchmark Metrics) bool {
	return strategy.TotalReturn > benchmark.TotalReturn && strategy.MaxDrawdown <= benchmark.MaxDrawdown
}

func LastYears(result Result, years int) (Result, bool) {
	curve := result.Curve
	if len(curve) == 0 {
		return result, false
	}
	cutoff := market.DateOf(curve[len(curve)-1].Date.Time().AddDate(-years, 0, 0))
	start := sort.Search(len(curve), func(i int) bool { return curve[i].Date > cutoff }) - 1
	if start <= 0 {
		return result, false
	}
	return Result{Curve: curve[start:], InitialCash: curve[start].Equity}, true
}

type YearReturn struct {
	Year   int
	Return float64
}

type PeriodReturn struct {
	End    market.Date
	Return float64
}

func Yearly(result Result) []YearReturn {
	var years []YearReturn
	for _, period := range periods(result, func(a, b market.Date) bool { return int(a)/10000 == int(b)/10000 }) {
		years = append(years, YearReturn{int(period.End) / 10000, period.Return})
	}
	return years
}

func Weekly(result Result) []PeriodReturn { return periods(result, market.Date.SameWeek) }

func periods(result Result, same func(a, b market.Date) bool) []PeriodReturn {
	var found []PeriodReturn
	if len(result.Curve) == 0 {
		return found
	}
	base := result.Curve[0].Equity
	for i, point := range result.Curve {
		if i+1 == len(result.Curve) || !same(point.Date, result.Curve[i+1].Date) {
			found = append(found, PeriodReturn{point.Date, point.Equity/base - 1})
			base = point.Equity
		}
	}
	return found
}
