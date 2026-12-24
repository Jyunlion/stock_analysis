package model

import (
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/jyunlion/stock_analysis/internal/gbdt"
	"github.com/jyunlion/stock_analysis/internal/market"
)

type Config struct {
	Universe market.UniverseRule
	Horizons []int
	Seeds    int
	Tree     gbdt.Params
}

func DefaultConfig() Config {
	return Config{
		Universe: market.DefaultUniverse(),
		Horizons: []int{20, 40, 60},
		Seeds:    5,
		Tree: gbdt.Params{
			Trees: 200, Depth: 4, LearningRate: 0.03, MinLeafSamples: 300, L2: 10,
			RowFraction: 0.7, FeatureFraction: 0.6, Seed: 1,
		},
	}
}

type WalkForward struct {
	Features []string
	Universe market.UniverseRule
	Seeds    int
	Members  map[int][]*gbdt.Model
}

type sample struct {
	rows    [][]float32
	labels  []float64
	knownOn market.Date
}

func Train(ds *market.Dataset, config Config, firstYear, lastYear int) (*WalkForward, error) {
	if firstYear > lastYear || len(config.Horizons) == 0 || config.Seeds < 1 {
		return nil, fmt.Errorf("nothing to train for %d-%d", firstYear, lastYear)
	}
	histories := collect(ds, config, yearStart(lastYear))
	type job struct {
		year, horizon, seed int
	}
	var jobs []job
	for year := firstYear; year <= lastYear; year++ {
		for horizon := range config.Horizons {
			for seed := range config.Seeds {
				jobs = append(jobs, job{year, horizon, seed})
			}
		}
	}
	members := make([]*gbdt.Model, len(jobs))
	failures := make([]error, len(jobs))
	each(len(jobs), func(i int) {
		rows, labels := samplesKnownBefore(histories[jobs[i].horizon], yearStart(jobs[i].year))
		params := config.Tree
		params.Seed += uint64(jobs[i].seed)
		members[i], failures[i] = gbdt.Train(rows, labels, params)
	})
	models := &WalkForward{Features: FeatureNames, Universe: config.Universe, Seeds: config.Seeds, Members: map[int][]*gbdt.Model{}}
	for i, member := range members {
		if failures[i] != nil {
			return nil, fmt.Errorf("train for %d: %w", jobs[i].year, failures[i])
		}
		models.Members[jobs[i].year] = append(models.Members[jobs[i].year], member)
	}
	return models, nil
}

func yearStart(year int) market.Date { return market.Date(year*10000 + 101) }

func collect(ds *market.Dataset, config Config, cutoff market.Date) [][]sample {
	end := ds.IndexOnOrAfter(cutoff)
	var days []int
	for day := config.Universe.MinHistoryDays; day+1 < end; day++ {
		if !ds.Days[day].SameWeek(ds.Days[day+1]) {
			days = append(days, day)
		}
	}
	histories := make([][]sample, len(config.Horizons))
	for i := range histories {
		histories[i] = make([]sample, len(days))
	}
	each(len(days), func(i int) {
		section := Extract(market.NewView(ds, days[i]), config.Universe)
		for h, horizon := range config.Horizons {
			if exit := days[i] + 1 + horizon; exit < end {
				histories[h][i] = label(ds, section, days[i]+1, exit)
			}
		}
	})
	return histories
}

func label(ds *market.Dataset, section CrossSection, entry, exit int) sample {
	labelled := sample{knownOn: ds.Days[exit]}
	var returns []float64
	for i, code := range section.Codes {
		if value, ok := forwardReturn(ds, code, entry, exit); ok {
			returns = append(returns, value)
			labelled.rows = append(labelled.rows, section.Rows[i])
		}
	}
	labelled.labels = excessReturns(returns)
	return labelled
}

func forwardReturn(ds *market.Dataset, code string, entry, exit int) (float64, bool) {
	in := ds.Instruments[code]
	exit = min(exit, in.FirstDay+len(in.Bars)-1)
	if exit <= entry {
		return 0, false
	}
	closes, ok := market.NewView(ds, exit).AdjustedCloses(code, exit-entry+1)
	if !ok {
		return 0, false
	}
	return closes[len(closes)-1]/closes[0] - 1, true
}

func excessReturns(returns []float64) []float64 {
	if len(returns) == 0 {
		return nil
	}
	sorted := append([]float64(nil), returns...)
	sort.Float64s(sorted)
	trim := len(sorted) / 50
	low, high := sorted[trim], sorted[len(sorted)-1-trim]
	excess := make([]float64, len(returns))
	mean := 0.0
	for i, value := range returns {
		excess[i] = min(high, max(low, value))
		mean += excess[i] / float64(len(returns))
	}
	for i := range excess {
		excess[i] -= mean
	}
	return excess
}

func samplesKnownBefore(history []sample, cutoff market.Date) (rows [][]float32, labels []float64) {
	for _, item := range history {
		if item.knownOn < cutoff {
			rows = append(rows, item.rows...)
			labels = append(labels, item.labels...)
		}
	}
	return rows, labels
}

func each(count int, work func(int)) {
	var next atomic.Int64
	var group sync.WaitGroup
	for range min(count, runtime.GOMAXPROCS(0)) {
		group.Go(func() {
			for i := int(next.Add(1)) - 1; i < count; i = int(next.Add(1)) - 1 {
				work(i)
			}
		})
	}
	group.Wait()
}
