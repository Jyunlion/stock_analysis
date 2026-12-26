package disposition

import (
	"cmp"
	"maps"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	enterDelay = 3
	slots      = 5
	slotWeight = 0.10

	turnoverDays = 20
)

const extraSlippage = 0.0025

func Costs(base backtest.Costs) backtest.Costs {
	base.StockExtraRate = extraSlippage
	return base
}

func Limits() backtest.Limits {
	return backtest.Limits{MaxPositions: slots + 1, MaxWeight: slotWeight, MaxETFWeight: 1}
}

type Strategy struct {
	Core    string
	Events  []Event
	held    map[int]bool
	current map[string]float64
}

func (s *Strategy) DecidesDaily() bool { return true }

func (s *Strategy) Targets(view market.View) map[string]float64 {
	if s.held == nil {
		s.held = map[int]bool{}
	}
	tomorrow := view.Day() + 1
	var entering []int
	for i, event := range s.Events {
		if tomorrow > event.Last {
			delete(s.held, i)
		}
		if tomorrow == event.Start+enterDelay && tomorrow <= event.Last && s.liquidWhenAnnounced(view, event) {
			entering = append(entering, i)
		}
	}
	slices.SortStableFunc(entering, func(a, b int) int {
		return cmp.Compare(view.MedianTurnover(s.Events[b].Code, turnoverDays), view.MedianTurnover(s.Events[a].Code, turnoverDays))
	})
	for _, i := range entering {
		if len(s.held) < slots {
			s.held[i] = true
		}
	}
	targets := map[string]float64{}
	for i := range s.held {
		targets[s.Events[i].Code] = slotWeight
	}
	targets[s.Core] = 1 - slotWeight*float64(len(targets))
	if maps.Equal(targets, s.current) {
		return nil
	}
	s.current = targets
	return maps.Clone(targets)
}

func (s *Strategy) liquidWhenAnnounced(view market.View, event Event) bool {
	return view.Earlier(event.Announced).MedianTurnover(event.Code, turnoverDays) >= market.DefaultUniverse().MinMedianTurnover
}
