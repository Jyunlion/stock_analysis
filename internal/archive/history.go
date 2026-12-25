package archive

import (
	"errors"
	"fmt"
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

func (l listings) codes() []string {
	codes := make([]string, 0, len(l))
	for code := range l {
		codes = append(codes, code)
	}
	sort.Strings(codes)
	return codes
}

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
	var absent []string
	for _, code := range listed.codes() {
		if !reader.Cached(source.HistoryKey(code)) {
			absent = append(absent, code)
			continue
		}
		body, err := reader.Read(source.HistoryKey(code))
		if err != nil {
			return nil, err
		}
		history, err := source.ParseHistory(body, code)
		if err != nil && !errors.Is(err, source.ErrNoData) {
			return nil, fmt.Errorf("parse %s: %w", source.HistoryKey(code), err)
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
