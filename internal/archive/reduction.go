package archive

import (
	"math"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	parValue            = 10
	minReductionHalt    = 3
	shareUpdateDelay    = 5
	minSharesCancelled  = 0.005
	maxSharesCancelled  = 0.99
	reductionPriceFloor = 0.01
	longHaltDays        = 5
	longHaltHistory     = 60
)

func inferReductions(ds *market.Dataset, before market.Date) {
	for _, in := range ds.Instruments {
		if in.IsCommonStock() {
			inferReductionsOf(ds, in, before)
		}
	}
}

func inferReductionsOf(ds *market.Dataset, in *market.Instrument, before market.Date) {
	var inferred []market.Action
	last := -1
	for i, bar := range in.Bars {
		date := ds.Days[in.FirstDay+i]
		if date >= before {
			break
		}
		if !bar.Traded() {
			continue
		}
		if last >= 0 && i-last > minReductionHalt {
			if action, ok := reductionAfterHalt(ds, in, last, i); ok {
				inferred = append(inferred, action)
			}
		}
		last = i
	}
	if len(inferred) > 0 {
		in.Actions = append(in.Actions, inferred...)
		sort.Slice(in.Actions, func(i, j int) bool { return in.Actions[i].Date < in.Actions[j].Date })
	}
}

func reductionAfterHalt(ds *market.Dataset, in *market.Instrument, last, resumed int) (market.Action, bool) {
	date := ds.Days[in.FirstDay+resumed]
	if _, known := in.ActionOn(date); known {
		return market.Action{}, false
	}
	price, open := in.Bars[last].Close, in.Bars[resumed].Open
	lowest, highest := referenceRange(ds, in, resumed)
	cancelled := cancelledShare(ds, in, last, resumed)
	if cancelled < minSharesCancelled || cancelled > maxSharesCancelled {
		longHalt := resumed-last > longHaltDays && everLiquid(in.Bars[max(0, last-longHaltHistory):last+1], market.DefaultUniverse())
		if !longHalt || price >= lowest {
			return market.Action{}, false
		}
		return market.Action{Date: date, PrevClose: price, Reference: lowest}, true
	}
	reference := price / (1 - cancelled)
	refunded := max(reductionPriceFloor, (price-parValue*cancelled)/(1-cancelled))
	if math.Abs(math.Log(refunded/open)) < math.Abs(math.Log(reference/open)) {
		reference = refunded
	}
	return market.Action{Date: date, PrevClose: price, Reference: min(highest, max(lowest, reference))}, true
}

func cancelledShare(ds *market.Dataset, in *market.Instrument, last, resumed int) float64 {
	before := in.IssuedOn(ds.Days[in.FirstDay+last])
	if before <= 0 {
		return 0
	}
	after := before
	for day := last + 1; day <= resumed+shareUpdateDelay; day++ {
		if issued := in.IssuedOn(ds.Days[min(in.FirstDay+day, len(ds.Days)-1)]); issued > 0 {
			after = min(after, issued)
		}
	}
	return 1 - after/before
}

func referenceRange(ds *market.Dataset, in *market.Instrument, resumed int) (lowest, highest float64) {
	bar := in.Bars[resumed]
	limit := market.PriceLimitRate(ds.Days[in.FirstDay+resumed])
	return bar.High / (1 + limit), bar.Low / (1 - limit)
}
