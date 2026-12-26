package disposition

import (
	"cmp"
	"math"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const stillRunning = math.MaxInt32

type Event struct {
	Code                   string
	Announced, Start, Last int
}

func Events(ds *market.Dataset, notices []market.Notice) []Event {
	notices = slices.Clone(notices)
	var events []Event
	latest := map[string]int{}
	slices.SortStableFunc(notices, func(a, b market.Notice) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.Code, b.Code))
	})
	for _, item := range notices {
		next := Event{Code: item.Code, Announced: ds.IndexOnOrBefore(item.Announced), Start: ds.IndexOnOrAfter(item.From), Last: ds.IndexOnOrBefore(item.To)}
		if item.To > ds.Days[len(ds.Days)-1] {
			next.Last = stillRunning
		}
		if next.Last < next.Start || next.Start >= len(ds.Days) || item.Announced < ds.Days[0] || ds.Instruments[item.Code] == nil {
			continue
		}
		if i, seen := latest[item.Code]; seen && next.Announced <= events[i].Last {
			events[i].Last = max(events[i].Last, next.Last)
			continue
		}
		latest[item.Code] = len(events)
		events = append(events, next)
	}
	return events
}
