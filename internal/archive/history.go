package archive

import (
	"sort"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

type listing struct {
	name        string
	first, last market.Date
}

type listings map[string]listing

func (l listings) see(code, name string, date market.Date) {
	in := market.Instrument{Code: code}
	if !in.IsCommonStock() && !in.IsETF() {
		return
	}
	known, ok := l[code]
	if !ok || date < known.first {
		known.first = date
	}
	if name != "" {
		known.name = name
	}
	l[code] = known
}

func (l listings) codes() []string { return sortedKeys(l) }

func HistoryCodes(reader Reader, days []market.Date) ([]string, error) {
	quotes, _, err := readItems(reader, source.QuoteItems(days), source.ParseQuotes)
	if err != nil {
		return nil, err
	}
	listed, err := officialListings(reader, days, quotes)
	if err != nil {
		return nil, err
	}
	delistings, err := readDelistings(reader)
	if err != nil {
		return nil, err
	}
	for _, row := range delistings {
		if row.Date > days[0] && row.Date <= days[len(days)-1] {
			listed.see(row.Code, row.Name, row.Date)
		}
	}
	return listed.codes(), nil
}

func officialListings(reader Reader, days []market.Date, quotes [][]source.Quote) (listings, error) {
	listed := listings{}
	for day, rows := range quotes {
		for _, quote := range rows {
			listed.see(quote.Code, quote.Name, days[day])
		}
	}
	items := source.IssuedItems(days)
	issued, _, err := readItems(reader, items, source.ParseIssued)
	if err != nil {
		return nil, err
	}
	for i, rows := range issued {
		date := days[indexOfKey(days, "issued/", items[i].Key)]
		for _, row := range rows {
			listed.see(row.Code, "", date)
		}
	}
	if reader.Cached(source.ListingKey) {
		rows, err := readRows(reader, source.ListingKey, source.ParseListings)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			if row.Date > days[0] && row.Date <= days[len(days)-1] {
				listed.see(row.Code, row.Name, row.Date)
			}
		}
	}
	delistings, err := readDelistings(reader)
	if err != nil {
		return nil, err
	}
	for _, row := range delistings {
		if known, ok := listed[row.Code]; ok && row.Date > known.first {
			known.last = row.Date
			listed[row.Code] = known
		}
	}
	return listed, nil
}

func fillQuotes(reader Reader, days []market.Date, quotes [][]source.Quote, missing []market.Date) ([]string, error) {
	gaps := make(map[market.Date]int, len(missing))
	for _, date := range missing {
		gaps[date] = sort.Search(len(days), func(i int) bool { return days[i] >= date })
	}
	listed, err := officialListings(reader, days, quotes)
	if err != nil {
		return nil, err
	}
	lastGap := gaps[missing[len(missing)-1]]
	quotedAfterGaps := days[min(lastGap+1, len(days)-1)]
	var absent []string
	for _, code := range listed.codes() {
		if listed[code].first > quotedAfterGaps {
			continue
		}
		if !reader.Cached(source.HistoryKey(code)) {
			absent = append(absent, code)
			continue
		}
		history, err := readHistory(reader, source.HistoryKey(code), code)
		if err != nil {
			return nil, err
		}
		known := listed[code]
		for _, row := range history {
			day, isGap := gaps[row.Date]
			if !isGap || row.Date < known.first || (known.last != 0 && row.Date >= known.last) {
				continue
			}
			quotes[day] = append(quotes[day], source.Quote{Code: code, Name: known.name, Bar: row.Bar})
		}
	}
	return absent, nil
}

func readHistory(reader Reader, key, code string) ([]source.HistoryBar, error) {
	return readRows(reader, key, func(body []byte) ([]source.HistoryBar, error) { return source.ParseHistory(body, code) })
}

func fillShares(ds *market.Dataset, reader Reader, first, last market.Date) ([]string, error) {
	var absent []string
	for _, code := range sortedKeys(ds.Instruments) {
		in := ds.Instruments[code]
		if ds.Days[in.FirstDay] > last || ds.Days[in.FirstDay+len(in.Bars)-1] < first {
			continue
		}
		key := source.HistorySharesKey(code)
		if !reader.Cached(key) {
			absent = append(absent, key)
			continue
		}
		counts, err := readRows(reader, key, source.ParseShareHistory)
		if err != nil {
			return nil, err
		}
		in.Shares = mergeShares(in.Shares, changedShares(counts), first, last)
	}
	return absent, nil
}

func mergeShares(official, history []market.ShareCount, first, last market.Date) []market.ShareCount {
	known := map[market.Date]bool{}
	for _, count := range official {
		known[count.Date] = true
	}
	merged := official
	for _, count := range history {
		if count.Date >= first && count.Date <= last && !known[count.Date] {
			merged = append(merged, count)
		}
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].Date < merged[j].Date })
	return merged
}
