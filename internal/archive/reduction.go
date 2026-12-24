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
)

func inferReductions(ds *market.Dataset, before market.Date) {
	for _, in := range ds.Instruments {
		if !in.IsCommonStock() {
			continue
		}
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
}

func reductionAfterHalt(ds *market.Dataset, in *market.Instrument, last, resumed int) (market.Action, bool) {
	date := ds.Days[in.FirstDay+resumed]
	if _, known := in.ActionOn(date); known {
		return market.Action{}, false
	}
	before := in.IssuedOn(ds.Days[in.FirstDay+last])
	after := in.IssuedOn(ds.Days[min(in.FirstDay+resumed+shareUpdateDelay, len(ds.Days)-1)])
	if before <= 0 || after <= 0 {
		return market.Action{}, false
	}
	cancelled := 1 - after/before
	if cancelled < minSharesCancelled || cancelled > maxSharesCancelled {
		return market.Action{}, false
	}
	price, open := in.Bars[last].Close, in.Bars[resumed].Open
	reference := price / (1 - cancelled)
	refunded := max(reductionPriceFloor, (price-parValue*cancelled)/(1-cancelled))
	if math.Abs(math.Log(refunded/open)) < math.Abs(math.Log(reference/open)) {
		reference = refunded
	}
	return market.Action{Date: date, PrevClose: price, Reference: reference}, true
}
