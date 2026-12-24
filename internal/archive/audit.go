package archive

import (
	"math"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
)

type Anomaly struct {
	Date     market.Date
	Code     string
	Expected float64
	Actual   float64
}

type Audit struct {
	Instruments        int
	Delisted           int
	UnexplainedJumps   []Anomaly
	JumpsAfterHalt     []Anomaly
	MismatchedActions  []Anomaly
	MissingShareCounts []string
}

const unrestrictedListingDays = 6

func Inspect(ds *market.Dataset) Audit {
	var audit Audit
	for _, code := range sortedCodes(ds) {
		in := ds.Instruments[code]
		if !in.IsCommonStock() && code != "0050" {
			continue
		}
		audit.Instruments++
		if in.DelistedOn != 0 {
			audit.Delisted++
		}
		if len(in.Shares) == 0 {
			audit.MissingShareCounts = append(audit.MissingShareCounts, code)
		}
		inspectPrices(ds, in, &audit)
	}
	return audit
}

func inspectPrices(ds *market.Dataset, in *market.Instrument, audit *Audit) {
	last, lastIndex := 0.0, 0
	for i, bar := range in.Bars {
		date := ds.Days[in.FirstDay+i]
		action, adjusted := in.ActionOn(date)
		if adjusted {
			if last > 0 && math.Abs(action.PrevClose/last-1) > 0.005 {
				audit.MismatchedActions = append(audit.MismatchedActions, Anomaly{date, in.Code, last, action.PrevClose})
			}
			last = action.Reference
		}
		if !bar.Traded() {
			continue
		}
		listedDuringData := in.FirstDay > 0 && i < unrestrictedListingDays
		if last > 0 && !listedDuringData {
			down, up := market.PriceLimits(last, date, in.IsETF())
			if bar.Close > up*1.001 || bar.Close < down*0.999 {
				jump := Anomaly{date, in.Code, last, bar.Close}
				if lastIndex == i-1 {
					audit.UnexplainedJumps = append(audit.UnexplainedJumps, jump)
				} else {
					audit.JumpsAfterHalt = append(audit.JumpsAfterHalt, jump)
				}
			}
		}
		last, lastIndex = bar.Close, i
	}
}

func sortedCodes(ds *market.Dataset) []string {
	codes := make([]string, 0, len(ds.Instruments))
	for code := range ds.Instruments {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}
