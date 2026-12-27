package archive

import (
	"errors"
	"fmt"
	"runtime"
	"sort"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

type Reader interface {
	Cached(key string) bool
	Read(key string) ([]byte, error)
	TradingDays(from, to market.Date) ([]market.Date, error)
}

type Coverage struct {
	MissingQuotes    []market.Date
	MissingHistories []string
	FilledQuotes     []market.Date
	MissingIssued    []string
	FilledIssued     []string
	MissingFlows     []string
	MissingRevenues  []string
}

func (c Coverage) Complete() bool {
	return len(c.MissingQuotes)+len(c.MissingIssued)+len(c.MissingFlows)+len(c.MissingRevenues) == 0
}

func (c *Coverage) settleFilled(days []market.Date, quotes [][]source.Quote) {
	if len(c.MissingHistories) > 0 {
		return
	}
	var unfilled []market.Date
	for _, date := range c.MissingQuotes {
		if day := sort.Search(len(days), func(i int) bool { return days[i] >= date }); len(quotes[day]) > 0 {
			c.FilledQuotes = append(c.FilledQuotes, date)
		} else {
			unfilled = append(unfilled, date)
		}
	}
	c.MissingQuotes = unfilled
}

func (c *Coverage) fillIssued(ds *market.Dataset, reader Reader) error {
	dates := make([]market.Date, len(c.MissingIssued))
	for i, key := range c.MissingIssued {
		dates[i] = ds.Days[indexOfKey(ds.Days, "issued/", key)]
	}
	absent, err := fillShares(ds, reader, firstDayOfWeek(ds.Days, dates[0]), dates[len(dates)-1])
	if err == nil && len(absent) == 0 {
		c.FilledIssued, c.MissingIssued = c.MissingIssued, nil
	}
	return err
}

func firstDayOfWeek(days []market.Date, date market.Date) market.Date {
	i := indexOnOrAfter(days, date)
	for i > 0 && days[i-1].SameWeek(date) {
		i--
	}
	return days[i]
}

func Build(reader Reader, from, to market.Date) (*market.Dataset, Coverage, error) {
	var coverage Coverage
	days, err := reader.TradingDays(from, to)
	if err != nil {
		return nil, coverage, fmt.Errorf("load calendar: %w", err)
	}
	quotes, missing, err := readItems(reader, source.QuoteItems(days), source.ParseQuotes)
	if err != nil {
		return nil, coverage, err
	}
	for _, key := range missing {
		coverage.MissingQuotes = append(coverage.MissingQuotes, days[indexOfKey(days, "quote/", key)])
	}
	if len(missing) == len(days) {
		return nil, coverage, errors.New("no quotes downloaded")
	}
	if len(missing) > 0 {
		if coverage.MissingHistories, err = fillQuotes(reader, days, quotes, coverage.MissingQuotes); err != nil {
			return nil, coverage, err
		}
		coverage.settleFilled(days, quotes)
	}
	ds := &market.Dataset{Days: days, Instruments: map[string]*market.Instrument{}}
	addQuotes(ds, quotes)
	if err := addActions(ds, reader, from, to); err != nil {
		return nil, coverage, err
	}
	if coverage.MissingIssued, err = addIssued(ds, reader); err != nil {
		return nil, coverage, err
	}
	if len(coverage.MissingIssued) > 0 {
		if err := coverage.fillIssued(ds, reader); err != nil {
			return nil, coverage, err
		}
	}
	inferReductions(ds, source.FirstReductionDay)
	if coverage.MissingFlows, err = addFlows(ds, reader); err != nil {
		return nil, coverage, err
	}
	if coverage.MissingRevenues, err = addRevenues(ds, reader, from, to); err != nil {
		return nil, coverage, err
	}
	if err := addDelistings(ds, reader); err != nil {
		return nil, coverage, err
	}
	if err := addIndustries(ds, reader); err != nil {
		return nil, coverage, err
	}
	if err := addNotices(ds, reader, from, to); err != nil {
		return nil, coverage, err
	}
	return ds, coverage, ds.Validate()
}

func addNotices(ds *market.Dataset, reader Reader, from, to market.Date) error {
	for _, item := range source.DispositionItems(from, to) {
		if !reader.Cached(item.Key) {
			return nil
		}
		body, err := reader.Read(item.Key)
		if err != nil {
			return err
		}
		notices, through, err := source.ParseDispositions(body)
		if err != nil {
			return fmt.Errorf("parse %s: %w", item.Key, err)
		}
		ds.Notices = append(ds.Notices, notices...)
		ds.NoticesThrough = through
	}
	return nil
}

func addIndustries(ds *market.Dataset, reader Reader) error {
	if !reader.Cached(source.IndustryKey) {
		return nil
	}
	body, err := reader.Read(source.IndustryKey)
	if err != nil {
		return err
	}
	industries, err := source.ParseIndustries(body)
	if err != nil {
		return fmt.Errorf("parse %s: %w", source.IndustryKey, err)
	}
	for code, in := range ds.Instruments {
		in.Industry = industries[code]
	}
	return nil
}

func readItems[T any](reader Reader, items []source.Item, parse func([]byte) ([]T, error)) ([][]T, []string, error) {
	parsed := make([][]T, len(items))
	var missing []string
	var group errgroup.Group
	group.SetLimit(runtime.NumCPU())
	for i, item := range items {
		if !reader.Cached(item.Key) {
			missing = append(missing, item.Key)
			continue
		}
		group.Go(func() error {
			body, err := reader.Read(item.Key)
			if err != nil {
				return err
			}
			rows, err := parse(body)
			if err != nil && !errors.Is(err, source.ErrNoData) {
				return fmt.Errorf("parse %s: %w", item.Key, err)
			}
			parsed[i] = rows
			return nil
		})
	}
	return parsed, missing, group.Wait()
}

func indexOfKey(days []market.Date, prefix, key string) int {
	return sort.Search(len(days), func(i int) bool { return prefix+days[i].Compact() >= key })
}

func addQuotes(ds *market.Dataset, quotes [][]source.Quote) {
	for day, rows := range quotes {
		for _, quote := range rows {
			in := ds.Instruments[quote.Code]
			if in == nil {
				in = &market.Instrument{Code: quote.Code, FirstDay: day}
				if !in.IsCommonStock() && !in.IsETF() {
					continue
				}
				ds.Instruments[quote.Code] = in
			}
			if quote.Name != "" {
				in.Name = quote.Name
			}
			for in.FirstDay+len(in.Bars) < day {
				in.Bars = append(in.Bars, market.Bar{})
			}
			in.Bars = append(in.Bars, quote.Bar)
		}
	}
}

func addActions(ds *market.Dataset, reader Reader, from, to market.Date) error {
	var items []source.Item
	for _, item := range source.ReferenceItems(from, to) {
		if strings.HasPrefix(item.Key, "action-") {
			items = append(items, item)
		}
	}
	parsed, missing, err := readItems(reader, items, source.ParseActions)
	if err != nil {
		return err
	}
	if len(missing) > 0 {
		return fmt.Errorf("corporate actions not downloaded: %v", missing)
	}
	for _, rows := range parsed {
		for _, row := range rows {
			in, effective := ds.Instruments[row.Code], ds.IndexOnOrAfter(row.Date)
			if in == nil || effective <= in.FirstDay || effective == len(ds.Days) {
				continue
			}
			row.Date = ds.Days[effective]
			in.Actions = append(in.Actions, row.Action)
		}
	}
	for _, in := range ds.Instruments {
		in.Actions = mergeSameDay(in.Actions)
	}
	return nil
}

func mergeSameDay(actions []market.Action) []market.Action {
	sort.Slice(actions, func(i, j int) bool {
		if actions[i].Date != actions[j].Date {
			return actions[i].Date < actions[j].Date
		}
		return actions[i].Reference < actions[j].Reference
	})
	var merged []market.Action
	for _, action := range actions {
		last := len(merged) - 1
		if last < 0 || merged[last].Date != action.Date {
			merged = append(merged, action)
			continue
		}
		if merged[last] != action {
			merged[last].Reference *= action.Reference / action.PrevClose
		}
	}
	return merged
}

func addIssued(ds *market.Dataset, reader Reader) ([]string, error) {
	items := source.IssuedItems(ds.Days)
	parsed, missing, err := readItems(reader, items, source.ParseIssued)
	if err != nil {
		return nil, err
	}
	for i, rows := range parsed {
		date := ds.Days[indexOfKey(ds.Days, "issued/", items[i].Key)]
		for _, row := range rows {
			if in := ds.Instruments[row.Code]; in != nil && row.Shares > 0 {
				in.Shares = append(in.Shares, market.ShareCount{Date: date, Issued: row.Shares})
			}
		}
	}
	return missing, nil
}

func addFlows(ds *market.Dataset, reader Reader) ([]string, error) {
	items := source.FlowItems(ds.Days)
	skipped := len(ds.Days) - len(items)
	var missing []string
	for i, item := range items {
		if !reader.Cached(item.Key) {
			missing = append(missing, item.Key)
			continue
		}
		body, err := reader.Read(item.Key)
		if err != nil {
			return nil, err
		}
		rows, err := source.ParseFlows(body, ds.Days[skipped+i])
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", item.Key, err)
		}
		for _, row := range rows {
			if in := ds.Instruments[row.Code]; in != nil {
				in.Flows = append(in.Flows, row.Flow)
			}
		}
	}
	return missing, nil
}

type revenuePage struct {
	key   string
	parse func([]byte) ([]source.RevenueRow, error)
}

func domesticRevenuePage(reader Reader, month int, to market.Date) revenuePage {
	report := revenuePage{source.DomesticRevenueKey(month), func(body []byte) ([]source.RevenueRow, error) { return source.ParseRevenueReport(body, month) }}
	interim := revenuePage{source.InterimRevenueKey(month, to), source.ParseInterimRevenues}
	if !reader.Cached(report.key) && reader.Cached(interim.key) {
		return interim
	}
	return report
}

func addRevenues(ds *market.Dataset, reader Reader, from, to market.Date) ([]string, error) {
	var missing []string
	for _, month := range source.Months(from, to) {
		available, ok := market.RevenueAvailableOn(ds.Days, month)
		if !ok {
			continue
		}
		pages := []revenuePage{
			domesticRevenuePage(reader, month, to),
			{source.ForeignRevenueKey(month), source.ParseForeignRevenues},
		}
		if !source.HasForeignRevenues(month) {
			pages = pages[:1]
		}
		for _, page := range pages {
			if !reader.Cached(page.key) {
				missing = append(missing, page.key)
				continue
			}
			body, err := reader.Read(page.key)
			if err != nil {
				return nil, err
			}
			rows, err := page.parse(body)
			if err != nil {
				return nil, fmt.Errorf("parse %s: %w", page.key, err)
			}
			for _, row := range rows {
				if in := ds.Instruments[row.Code]; in != nil {
					in.Revenues = append(in.Revenues, market.Revenue{Month: month, Amount: row.Amount, YearAgo: row.YearAgo, AvailableOn: available})
				}
			}
		}
	}
	return missing, nil
}

func readDelistings(reader Reader) ([]source.Delisting, error) {
	body, err := reader.Read("delisting/all")
	if err != nil {
		return nil, err
	}
	return source.ParseDelistings(body)
}

func addDelistings(ds *market.Dataset, reader Reader) error {
	delistings, err := readDelistings(reader)
	if err != nil {
		return err
	}
	for _, row := range delistings {
		in := ds.Instruments[row.Code]
		if in == nil {
			continue
		}
		if row.Date > ds.Days[in.FirstDay+len(in.Bars)-1] {
			in.DelistedOn = row.Date
		}
	}
	for _, in := range ds.Instruments {
		end := in.FirstDay + len(in.Bars)
		if end == len(ds.Days) || in.DelistedOn != 0 && in.DelistedOn <= ds.Days[len(ds.Days)-1] {
			continue
		}
		if in.IsCommonStock() {
			in.Bars = append(in.Bars, make([]market.Bar, len(ds.Days)-end)...)
		} else if in.DelistedOn == 0 {
			in.DelistedOn = ds.Days[end]
		}
	}
	return nil
}
