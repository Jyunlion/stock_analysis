package backtest

import (
	"math"
	"math/rand/v2"
)

const (
	blockDays = 20
	draws     = 5000
)

func OddsOfBeating(strategy, benchmark Result, years int) (float64, bool) {
	excess := dailyExcess(strategy, benchmark)
	if len(excess) < 2*tradingDaysPerYear {
		return 0, false
	}
	random := rand.New(rand.NewPCG(1, uint64(years)))
	blocks := (years*tradingDaysPerYear + blockDays - 1) / blockDays
	wins := 0
	for range draws {
		total := 0.0
		for range blocks {
			start := random.IntN(len(excess))
			for day := range blockDays {
				total += excess[(start+day)%len(excess)]
			}
		}
		if total > 0 {
			wins++
		}
	}
	return float64(wins) / draws, true
}

func dailyExcess(strategy, benchmark Result) []float64 {
	mine, reference := strategy.Curve, benchmark.Curve
	if len(mine) != len(reference) || len(mine) < 2 {
		return nil
	}
	excess := make([]float64, len(mine)-1)
	for i := range excess {
		excess[i] = math.Log(mine[i+1].Equity/mine[i].Equity) - math.Log(reference[i+1].Equity/reference[i].Equity)
	}
	return excess
}
