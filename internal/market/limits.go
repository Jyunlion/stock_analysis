package market

import "math"

const tenPercentLimitSince Date = 20150601

const narrowTickSince Date = 20270705

func TickSize(price float64, date Date, etf bool) float64 {
	if etf {
		if price < 50 {
			return 0.01
		}
		return 0.05
	}
	switch {
	case price < 10:
		return 0.01
	case price < 50:
		return 0.05
	case price < 100:
		return 0.1
	case price < 500:
		return 0.5
	case price < 1000 || date >= narrowTickSince:
		return 1
	default:
		return 5
	}
}

func PriceLimitRate(date Date) float64 {
	if date < tenPercentLimitSince {
		return 0.07
	}
	return 0.10
}

func PriceLimits(reference float64, date Date, etf bool) (down, up float64) {
	rate := PriceLimitRate(date)
	const epsilon = 1e-9
	upRaw, downRaw := reference*(1+rate), reference*(1-rate)
	upTick, downTick := TickSize(upRaw, date, etf), TickSize(downRaw, date, etf)
	return math.Ceil(downRaw/downTick-epsilon) * downTick, math.Floor(upRaw/upTick+epsilon) * upTick
}
