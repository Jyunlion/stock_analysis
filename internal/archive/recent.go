package archive

import (
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const (
	benchmarkCode      = "0050"
	recentTurnoverRate = 0.5
	maxBacktrack       = 15
	priceRounding      = 0.011
	recentRevenueDays  = 66
)

func BuildLatest(reader Reader, from, to market.Date) (*market.Dataset, error) {
	days, err := cachedDays(reader, from, to)
	if err != nil {
		return nil, err
	}
	failure := errors.New("no complete day of official data")
	for end := len(days); end > 0 && end > len(days)-maxBacktrack; end-- {
		latest := days[end-1 : end]
		if !allCached(reader, source.QuoteItems(latest)) || !allCached(reader, source.FlowItems(latest)) {
			continue
		}
		ds, coverage, err := Build(reader, from, latest[0])
		if err != nil {
			failure = err
			continue
		}
		if coverage.Complete() {
			return ds, nil
		}
	}
	return nil, failure
}

func cachedDays(reader Reader, from, to market.Date) ([]market.Date, error) {
	for _, month := range source.Months(from, to) {
		first, last := market.Date(month*100+1), market.Date(month*100+31)
		if !allCached(reader, source.CalendarItems(first, first)) {
			return reader.TradingDays(from, first-1)
		}
		if last >= to {
			break
		}
	}
	return reader.TradingDays(from, to)
}

func allCached(reader Reader, items []source.Item) bool {
	return !slices.ContainsFunc(items, func(item source.Item) bool { return !reader.Cached(item.Key) })
}

func RecentCodes(ds *market.Dataset) []string {
	rule := market.DefaultUniverse()
	rule.MinMedianTurnover *= recentTurnoverRate
	codes := []string{benchmarkCode}
	for _, code := range sortedKeys(ds.Instruments) {
		in := ds.Instruments[code]
		if in.IsCommonStock() && stillListed(ds, in) && everLiquid(in.Bars[max(0, len(in.Bars)-rule.TurnoverDays):], rule) {
			codes = append(codes, code)
		}
	}
	return codes
}

func stillListed(ds *market.Dataset, in *market.Instrument) bool {
	return in.FirstDay+len(in.Bars) == len(ds.Days)
}

func UnpublishedRevenue(ds *market.Dataset, reader Reader, to market.Date) (bool, error) {
	days, err := recentDays(ds, reader, to)
	if err != nil {
		return false, err
	}
	return len(newRevenueMonths(ds.Days, append(slices.Clone(ds.Days), days...))) > 0, nil
}

func newRevenueMonths(known, extended []market.Date) map[int]bool {
	months := map[int]bool{}
	last := extended[len(extended)-1]
	for _, month := range source.Months(known[max(0, len(known)-recentRevenueDays)], last) {
		if available, ok := market.RevenueAvailableOn(extended, month); ok && available > known[len(known)-1] {
			months[month] = true
		}
	}
	return months
}

func recentDays(ds *market.Dataset, reader Reader, to market.Date) ([]market.Date, error) {
	history, err := readHistory(reader, source.RecentKey(source.OTCPrice, benchmarkCode, to), benchmarkCode)
	if err != nil {
		return nil, err
	}
	var days []market.Date
	for _, row := range history {
		if row.Date > ds.Days[len(ds.Days)-1] && row.Date <= to {
			days = append(days, row.Date)
		}
	}
	return days, nil
}

func SuspectedActions(ds *market.Dataset, reader Reader, codes []string, to market.Date) ([]string, error) {
	var suspects []string
	for _, code := range codes {
		in := ds.Instruments[code]
		if in == nil {
			continue
		}
		history, err := readHistory(reader, source.RecentKey(source.OTCPrice, code, to), code)
		if err != nil {
			return nil, err
		}
		if len(unexplainedReferences(in, history)) > 0 {
			suspects = append(suspects, code)
		}
	}
	return suspects, nil
}

func unexplainedReferences(in *market.Instrument, history []source.HistoryBar) []market.Date {
	previous := 0.0
	for _, bar := range in.Bars {
		if bar.Traded() {
			previous = bar.Close
		}
	}
	var dates []market.Date
	for _, row := range history {
		if !row.Traded() {
			continue
		}
		if math.Abs(row.Close-row.Change-previous) > priceRounding {
			dates = append(dates, row.Date)
		}
		previous = row.Close
	}
	return dates
}

func Extend(ds *market.Dataset, reader Reader, codes []string, to market.Date) error {
	days, err := recentDays(ds, reader, to)
	if err != nil || len(days) == 0 {
		return err
	}
	known := ds.Days
	extended := append(slices.Clone(known), days...)
	months := newRevenueMonths(known, extended)
	listed := map[string]bool{}
	for code, in := range ds.Instruments {
		listed[code] = stillListed(ds, in)
	}
	ds.Days = extended
	for code, in := range ds.Instruments {
		if listed[code] {
			in.Bars = append(slices.Clone(in.Bars), make([]market.Bar, len(days))...)
		}
	}
	for _, code := range codes {
		if in := ds.Instruments[code]; in != nil && listed[code] {
			if err := extendInstrument(ds, in, reader, len(known), months, to); err != nil {
				return fmt.Errorf("extend %s: %w", code, err)
			}
		}
	}
	return ds.Validate()
}

func extendInstrument(ds *market.Dataset, in *market.Instrument, reader Reader, firstNew int, months map[int]bool, to market.Date) error {
	history, err := readHistory(reader, source.RecentKey(source.OTCPrice, in.Code, to), in.Code)
	if err != nil {
		return err
	}
	suspected := unexplainedReferences(&market.Instrument{Bars: in.Bars[:firstNew-in.FirstDay]}, history)
	for _, row := range history {
		if day, ok := slices.BinarySearch(ds.Days, row.Date); ok && day >= firstNew {
			in.Bars[day-in.FirstDay] = row.Bar
		}
	}
	if len(suspected) > 0 {
		if err := extendActions(ds, in, reader, firstNew, to); err != nil {
			return err
		}
	}
	if !in.IsCommonStock() {
		return nil
	}
	flows, err := readRows(reader, source.RecentKey(source.OTCFlow, in.Code, to), source.ParseFlowHistory)
	if err != nil {
		return err
	}
	for _, flow := range flows {
		if day, ok := slices.BinarySearch(ds.Days, flow.Date); ok && day >= firstNew {
			in.Flows = append(in.Flows, flow)
		}
	}
	if len(months) == 0 {
		return nil
	}
	revenues, err := readRows(reader, source.RecentKey(source.OTCRevenue, in.Code, to), source.ParseRevenueHistory)
	if err != nil {
		return err
	}
	for _, revenue := range publishedRevenues(ds.Days, revenues) {
		if months[revenue.Month] {
			in.Revenues = append(in.Revenues, revenue)
		}
	}
	return nil
}

func extendActions(ds *market.Dataset, in *market.Instrument, reader Reader, firstNew int, to market.Date) error {
	for _, table := range []struct {
		kind  source.OTCKind
		parse func([]byte) ([]source.CorporateAction, error)
	}{{source.OTCDividend, source.ParseDividendHistory}, {source.OTCReduction, source.ParseReductionHistory}} {
		rows, err := readRows(reader, source.RecentKey(table.kind, in.Code, to), table.parse)
		if err != nil {
			return err
		}
		for _, row := range rows {
			if day := ds.IndexOnOrAfter(row.Date); day >= firstNew && day < len(ds.Days) {
				in.Actions = append(in.Actions, market.Action{Date: ds.Days[day], PrevClose: row.PrevClose, Reference: row.Reference})
			}
		}
	}
	in.Actions = mergeSameDay(in.Actions)
	return nil
}
