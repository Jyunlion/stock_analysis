package archive

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

type OTCCoverage struct {
	Added     int
	Extended  int
	Missing   []string
	Unmatched []string
}

const maxTransferGap = 10

type otcCandidate struct {
	name        string
	exchangedOn market.Date
}

type otcStock struct {
	otcCandidate
	code       string
	start, end int
	bars       []market.Bar
}

func OTCCandidates(reader Reader, days []market.Date) ([]string, error) {
	candidates, err := otcCandidates(reader, days)
	if err != nil {
		return nil, err
	}
	return sortedKeys(candidates), nil
}

func otcCandidates(reader Reader, days []market.Date) (map[string]otcCandidate, error) {
	official, err := officialListingsOf(reader, days)
	if err != nil {
		return nil, err
	}
	candidates := map[string]otcCandidate{}
	add := func(code, name string, exchangedOn market.Date) {
		if in := (&market.Instrument{Code: code}); in.IsCommonStock() {
			candidates[code] = otcCandidate{name, exchangedOn}
		}
	}
	transferred, err := transferredCodes(reader)
	if err != nil {
		return nil, err
	}
	for code, known := range official {
		if known.first > days[0] && transferred[code] {
			add(code, known.name, known.first)
		}
	}
	markets, err := readRows(reader, source.OTCListedKey, source.ParseMarkets)
	if err != nil {
		return nil, err
	}
	for _, row := range markets {
		if _, onExchange := official[row.Code]; row.IsOTC() && !onExchange {
			add(row.Code, row.Name, 0)
		}
	}
	delistings, err := readRows(reader, source.OTCDelistedKey, source.ParseDelistingHistory)
	if err != nil {
		return nil, err
	}
	for _, row := range delistings {
		if _, onExchange := official[row.Code]; !onExchange && row.Date > days[0] {
			add(row.Code, row.Name, 0)
		}
	}
	return candidates, nil
}

func transferredCodes(reader Reader) (map[string]bool, error) {
	rows, err := readRows(reader, source.ListingKey, source.ParseListings)
	if err != nil {
		return nil, err
	}
	transferred := map[string]bool{}
	for _, row := range rows {
		transferred[row.Code] = transferred[row.Code] || row.FromOTC
	}
	return transferred, nil
}

func sortedKeys[T any](items map[string]T) []string { return slices.Sorted(maps.Keys(items)) }

func officialListingsOf(reader Reader, days []market.Date) (listings, error) {
	quotes, _, err := readItems(reader, source.QuoteItems(days), source.ParseQuotes)
	if err != nil {
		return nil, err
	}
	return officialListings(reader, days, quotes)
}

func readRows[T any](reader Reader, key string, parse func([]byte) ([]T, error)) ([]T, error) {
	body, err := reader.Read(key)
	if err != nil {
		return nil, err
	}
	rows, err := parse(body)
	if err != nil && !errors.Is(err, source.ErrNoData) {
		return nil, fmt.Errorf("parse %s: %w", key, err)
	}
	return rows, nil
}

func ListedOTCCodes(reader Reader, days []market.Date) ([]string, error) {
	stocks, _, err := listedOTC(reader, days)
	if err != nil {
		return nil, err
	}
	codes := make([]string, len(stocks))
	for i, stock := range stocks {
		codes[i] = stock.code
	}
	return codes, nil
}

func listedOTC(reader Reader, days []market.Date) ([]otcStock, []string, error) {
	candidates, err := otcCandidates(reader, days)
	if err != nil {
		return nil, nil, err
	}
	var stocks []otcStock
	var missing []string
	for _, code := range sortedKeys(candidates) {
		key := source.OTCShares.Key(code)
		if !reader.Cached(key) {
			missing = append(missing, key)
			continue
		}
		shares, err := readRows(reader, key, source.ParseShareHistory)
		if err != nil {
			return nil, nil, err
		}
		if len(shares) == 0 {
			continue
		}
		stock := otcStock{otcCandidate: candidates[code], code: code}
		stock.start = indexOnOrAfter(days, shares[0].Date)
		stock.end = indexOnOrAfter(days, shares[len(shares)-1].Date+1)
		if stock.exchangedOn != 0 {
			stock.end = min(stock.end, indexOnOrAfter(days, stock.exchangedOn))
		}
		if stock.start < stock.end {
			stocks = append(stocks, stock)
		}
	}
	return stocks, missing, nil
}

func indexOnOrAfter(days []market.Date, date market.Date) int {
	return sort.Search(len(days), func(i int) bool { return days[i] >= date })
}

func LiquidOTCCodes(reader Reader, days []market.Date) (liquid, halted []string, err error) {
	stocks, _, err := liquidOTC(reader, days)
	if err != nil {
		return nil, nil, err
	}
	for _, stock := range stocks {
		liquid = append(liquid, stock.code)
		if longestHalt(stock.bars) >= minReductionHalt {
			halted = append(halted, stock.code)
		}
	}
	return liquid, halted, nil
}

func liquidOTC(reader Reader, days []market.Date) ([]otcStock, []string, error) {
	stocks, missing, err := listedOTC(reader, days)
	if err != nil {
		return nil, nil, err
	}
	var liquid []otcStock
	for _, stock := range stocks {
		key := source.OTCPrice.Key(stock.code)
		if !reader.Cached(key) {
			missing = append(missing, key)
			continue
		}
		history, err := readHistory(reader, key, stock.code)
		if err != nil {
			return nil, nil, err
		}
		stock.placeBars(days, history)
		if everLiquid(stock.bars, market.DefaultUniverse()) {
			liquid = append(liquid, stock)
		}
	}
	return liquid, missing, nil
}

func (s *otcStock) placeBars(days []market.Date, history []source.HistoryBar) {
	s.bars = make([]market.Bar, s.end-s.start)
	last := -1
	for _, row := range history {
		day := indexOnOrAfter(days, row.Date)
		if day >= s.start && day < s.end && days[day] == row.Date {
			s.bars[day-s.start] = row.Bar
			last = max(last, day-s.start)
		}
	}
	s.bars = s.bars[:last+1]
	s.end = s.start + len(s.bars)
}

func everLiquid(bars []market.Bar, rule market.UniverseRule) bool {
	for end := rule.TurnoverDays; end <= len(bars); end++ {
		window := make([]float64, 0, rule.TurnoverDays)
		for _, bar := range bars[end-rule.TurnoverDays : end] {
			window = append(window, bar.Turnover)
		}
		slices.Sort(window)
		if window[len(window)/2] >= rule.MinMedianTurnover {
			return true
		}
	}
	return false
}

func longestHalt(bars []market.Bar) int {
	longest, current := 0, 0
	for _, bar := range bars {
		if bar.Traded() {
			current = 0
			continue
		}
		current++
		longest = max(longest, current)
	}
	return longest
}

func AddOTC(ds *market.Dataset, reader Reader) (OTCCoverage, error) {
	var coverage OTCCoverage
	stocks, missing, err := liquidOTC(reader, ds.Days)
	if err != nil {
		return coverage, err
	}
	coverage.Missing = missing
	shared, err := marketWideActions(reader)
	if err != nil {
		return coverage, err
	}
	for _, stock := range stocks {
		earlier, absent, err := assembleOTC(ds, reader, stock, shared[stock.code])
		if err != nil {
			return coverage, err
		}
		if len(absent) > 0 {
			coverage.Missing = append(coverage.Missing, absent...)
			continue
		}
		official := ds.Instruments[stock.code]
		if official == nil {
			if last := earlier.FirstDay + len(earlier.Bars); last < len(ds.Days) {
				earlier.DelistedOn = ds.Days[last]
			}
			ds.Instruments[stock.code] = earlier
			coverage.Added++
			continue
		}
		if gap := official.FirstDay - stock.end; gap < 0 || gap > maxTransferGap {
			coverage.Unmatched = append(coverage.Unmatched, stock.code)
			continue
		}
		prepend(ds, official, earlier)
		coverage.Extended++
	}
	if err := addIndustries(ds, reader); err != nil {
		return coverage, err
	}
	return coverage, ds.Validate()
}

func marketWideActions(reader Reader) (map[string][]market.Action, error) {
	actions := map[string][]market.Action{}
	for _, reference := range []struct {
		key   string
		parse func([]byte) ([]source.CorporateAction, error)
	}{{source.OTCSplitKey, source.ParseSplitHistory}, {source.OTCParValueKey, source.ParseParValueHistory}} {
		rows, err := readRows(reader, reference.key, reference.parse)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			actions[row.Code] = append(actions[row.Code], row.Action)
		}
	}
	return actions, nil
}

func assembleOTC(ds *market.Dataset, reader Reader, stock otcStock, actions []market.Action) (*market.Instrument, []string, error) {
	kinds := []source.OTCKind{source.OTCDividend, source.OTCFlow, source.OTCRevenue}
	if longestHalt(stock.bars) >= minReductionHalt {
		kinds = append(kinds, source.OTCReduction)
	}
	var absent []string
	for _, kind := range kinds {
		if key := kind.Key(stock.code); !reader.Cached(key) {
			absent = append(absent, key)
		}
	}
	if len(absent) > 0 {
		return nil, absent, nil
	}
	in := &market.Instrument{Code: stock.code, Name: stock.name, FirstDay: stock.start, Bars: stock.bars}
	for _, kind := range kinds {
		if kind != source.OTCDividend && kind != source.OTCReduction {
			continue
		}
		parse := source.ParseDividendHistory
		if kind == source.OTCReduction {
			parse = source.ParseReductionHistory
		}
		rows, err := readRows(reader, kind.Key(stock.code), parse)
		if err != nil {
			return nil, nil, err
		}
		for _, row := range rows {
			actions = append(actions, row.Action)
		}
	}
	for _, action := range actions {
		if effective := ds.IndexOnOrAfter(action.Date); effective > stock.start && effective <= stock.end && effective < len(ds.Days) {
			action.Date = ds.Days[effective]
			in.Actions = append(in.Actions, action)
		}
	}
	in.Actions = mergeSameDay(in.Actions)
	shares, err := readRows(reader, source.OTCShares.Key(stock.code), source.ParseShareHistory)
	if err != nil {
		return nil, nil, err
	}
	in.Shares = changedShares(shares)
	inferReductionsOf(ds, in, source.FirstOTCReductionDay)
	flows, err := readRows(reader, source.OTCFlow.Key(stock.code), source.ParseFlowHistory)
	if err != nil {
		return nil, nil, err
	}
	for _, flow := range flows {
		if day := ds.IndexOnOrAfter(flow.Date); day >= stock.start && day < stock.end && ds.Days[day] == flow.Date {
			in.Flows = append(in.Flows, flow)
		}
	}
	revenues, err := readRows(reader, source.OTCRevenue.Key(stock.code), source.ParseRevenueHistory)
	if err != nil {
		return nil, nil, err
	}
	in.Revenues = publishedRevenues(ds.Days, revenues)
	return in, nil, nil
}

func changedShares(counts []market.ShareCount) []market.ShareCount {
	var changed []market.ShareCount
	for _, count := range counts {
		if count.Issued > 0 && (len(changed) == 0 || changed[len(changed)-1].Issued != count.Issued) {
			changed = append(changed, count)
		}
	}
	return changed
}

func publishedRevenues(days []market.Date, rows []source.MonthlyRevenue) []market.Revenue {
	amounts := make(map[int]float64, len(rows))
	for _, row := range rows {
		amounts[row.Month] = row.Amount
	}
	var revenues []market.Revenue
	for _, row := range rows {
		if row.Month < int(days[0])/100 {
			continue
		}
		if available, ok := market.RevenueAvailableOn(days, row.Month); ok {
			revenues = append(revenues, market.Revenue{Month: row.Month, Amount: row.Amount, YearAgo: amounts[row.Month-100], AvailableOn: available})
		}
	}
	return revenues
}

func prepend(ds *market.Dataset, official, earlier *market.Instrument) {
	listedOn := ds.Days[official.FirstDay]
	bars := make([]market.Bar, official.FirstDay-earlier.FirstDay, official.FirstDay-earlier.FirstDay+len(official.Bars))
	copy(bars, earlier.Bars)
	official.Bars = append(bars, official.Bars...)
	official.FirstDay = earlier.FirstDay
	official.Actions = append(earlier.Actions, official.Actions...)
	official.Flows = append(earlier.Flows, official.Flows...)
	shares := earlier.Shares
	for len(shares) > 0 && shares[len(shares)-1].Date >= listedOn {
		shares = shares[:len(shares)-1]
	}
	official.Shares = append(shares, official.Shares...)
	revenues := earlier.Revenues
	for len(revenues) > 0 && len(official.Revenues) > 0 && revenues[len(revenues)-1].Month >= official.Revenues[0].Month {
		revenues = revenues[:len(revenues)-1]
	}
	official.Revenues = append(revenues, official.Revenues...)
}
