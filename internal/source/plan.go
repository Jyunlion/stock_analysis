package source

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	exchangeRoot = "https://www.twse.com.tw"
	exchangeURL  = exchangeRoot + "/rwd/zh"
	revenueRoot  = "https://mopsov.twse.com.tw/nas/t21"
	revenueURL   = revenueRoot + "/sii"
)

const (
	firstFlowDay    market.Date = 20120502
	wholeMarketFrom market.Date = 20190101
)

const (
	fewestQuotes = 1000
	fewestFlows  = 800
)

const FirstReductionDay market.Date = 20110101

const ListingKey = "listing/all"

const revenueDeadline = 10

const firstForeignRevenueMonth = 201001

func HasForeignRevenues(month int) bool { return month >= firstForeignRevenueMonth }

var actionPaths = map[string]string{
	"dividend":  "exRight/TWT49U",
	"reduction": "reducation/TWTAUU",
	"parvalue":  "change/TWTB8U",
	"etfsplit":  "split/TWTCAU",
}

type Item struct {
	Key      string
	URL      string
	Settled  market.Date
	MayLag   bool
	Validate func([]byte) error
}

func CalendarItems(from, to market.Date) []Item {
	var items []Item
	for _, month := range Months(from, to) {
		items = append(items, Item{
			Key:     fmt.Sprintf("calendar/%d", month),
			Settled: market.Date(month*100 + 31),
			URL:     fmt.Sprintf("%s/afterTrading/FMTQIK?date=%d01&response=json", exchangeURL, month),
			Validate: func(body []byte) error {
				_, err := ParseCalendar(body)
				return allowNoData(err, month == int(to)/100)
			},
		})
	}
	return items
}

func ReferenceItems(from, to market.Date) []Item {
	items := []Item{{
		Key:     "delisting/all",
		Settled: to,
		URL:     exchangeURL + "/company/suspendListing?response=json",
		Validate: func(body []byte) error {
			_, err := ParseDelistings(body)
			return err
		},
	}}
	items = append(items, Item{
		Key:     ListingKey,
		Settled: to,
		URL:     exchangeURL + "/company/newlisting?response=json",
		Validate: func(body []byte) error {
			_, err := ParseListings(body)
			return err
		},
	})
	for year := int(from) / 10000; year <= int(to)/10000; year++ {
		for kind, path := range actionPaths {
			if kind == "reduction" && year < int(FirstReductionDay)/10000 {
				continue
			}
			items = append(items, Item{
				Key:     fmt.Sprintf("action-%s/%d", kind, year),
				Settled: endOfYear(year),
				URL:     fmt.Sprintf("%s/%s?startDate=%d0101&endDate=%d1231&response=json", exchangeURL, path, year, year),
				Validate: func(body []byte) error {
					_, err := ParseActions(body)
					return ignoreNoData(err)
				},
			})
		}
	}
	return items
}

func QuoteItems(days []market.Date) []Item {
	var items []Item
	for _, day := range days {
		items = append(items, Item{
			Key: "quote/" + day.Compact(),
			URL: fmt.Sprintf("%s/afterTrading/MI_INDEX?date=%s&type=ALLBUT0999&response=json", exchangeURL, day.Compact()),
			Validate: func(body []byte) error {
				quotes, err := ParseQuotes(body)
				return requireWholeMarket(day, len(quotes), fewestQuotes, err)
			},
		})
	}
	return items
}

func FlowItems(days []market.Date) []Item {
	var items []Item
	for _, day := range days {
		if day < firstFlowDay {
			continue
		}
		items = append(items, Item{
			Key: "flow/" + day.Compact(),
			URL: fmt.Sprintf("%s/fund/T86?date=%s&selectType=ALLBUT0999&response=json", exchangeURL, day.Compact()),
			Validate: func(body []byte) error {
				flows, err := ParseFlows(body, day)
				return requireWholeMarket(day, len(flows), fewestFlows, err)
			},
		})
	}
	return items
}

func IssuedItems(days []market.Date) []Item {
	var items []Item
	for i, day := range days {
		if i > 0 && i+1 < len(days) && day.SameWeek(days[i+1]) {
			continue
		}
		items = append(items, Item{
			Key:    "issued/" + day.Compact(),
			MayLag: i > 0 && i+1 == len(days),
			URL:    fmt.Sprintf("%s/fund/MI_QFIIS?date=%s&selectType=ALLBUT0999&response=json", exchangeURL, day.Compact()),
			Validate: func(body []byte) error {
				_, err := ParseIssued(body)
				return err
			},
		})
	}
	return items
}

func ReportIndexItems(from, to market.Date) []Item {
	var items []Item
	for year := int(from) / 10000; year <= int(to)/10000; year++ {
		items = append(items, Item{
			Key:     fmt.Sprintf("revenue-index/%d", year),
			Settled: endOfYear(year + 1),
			URL:     fmt.Sprintf("%s/statistics/download?type=04&date=%d0101&response=json", exchangeURL, year),
			Validate: func(body []byte) error {
				_, err := ParseReportIndex(body)
				return allowNoData(err, year == int(to)/10000)
			},
		})
	}
	return items
}

func DomesticRevenueKey(month int) string { return fmt.Sprintf("revenue-domestic/%d", month) }

func ForeignRevenueKey(month int) string { return fmt.Sprintf("revenue-foreign/%d", month) }

func (c *Client) DomesticRevenueItems(from, to market.Date) ([]Item, error) {
	reports := map[int]string{}
	for _, item := range ReportIndexItems(from, to) {
		body, err := c.Read(item.Key)
		if err != nil {
			return nil, err
		}
		var year int
		if _, err := fmt.Sscanf(item.Key, "revenue-index/%d", &year); err != nil {
			return nil, err
		}
		paths, err := ParseReportIndex(body)
		if err := allowNoData(err, year == int(to)/10000); err != nil {
			return nil, fmt.Errorf("parse %s: %w", item.Key, err)
		}
		for month, path := range paths {
			reports[year*100+month] = path
		}
	}
	var items []Item
	for _, month := range Months(from, to) {
		path, ok := reports[month]
		if !ok && month == previousMonth(to) && revenueDue(month, to) {
			items = append(items, interimRevenueItem(month, to))
			continue
		}
		if !ok {
			slog.Warn("revenue report not published", "month", month)
			continue
		}
		items = append(items, Item{
			Key: DomesticRevenueKey(month),
			URL: exchangeRoot + path,
			Validate: func(body []byte) error {
				_, err := ParseRevenueReport(body, month)
				return err
			},
		})
	}
	return items, nil
}

func InterimRevenueKey(month int, to market.Date) string {
	return fmt.Sprintf("revenue-interim/%d-%s", month, to.Compact())
}

func interimRevenueItem(month int, to market.Date) Item {
	return Item{
		Key: InterimRevenueKey(month, to),
		URL: fmt.Sprintf("%s/t21sc03_%d_%d_0.html", revenueURL, month/100-1911, month%100),
		Validate: func(body []byte) error {
			_, err := ParseInterimRevenues(body)
			return err
		},
	}
}

const ReleaseWindow = 15

func RevenueReleaseItems(today market.Date) []Item {
	if int(today)%100 > ReleaseWindow {
		return nil
	}
	month := previousMonth(today)
	var items []Item
	for _, board := range []string{"sii", "otc"} {
		items = append(items, Item{
			Key: fmt.Sprintf("revenue-release/%d-%s-%s", month, board, today.Compact()),
			URL: fmt.Sprintf("%s/%s/t21sc03_%d_%d_0.html", revenueRoot, board, month/100-1911, month%100),
			Validate: func(body []byte) error {
				_, err := ParseForeignRevenues(body)
				return err
			},
		})
	}
	return items
}

func revenueDue(month int, to market.Date) bool {
	return month < previousMonth(to) || month == previousMonth(to) && int(to)%100 > revenueDeadline
}

func previousMonth(day market.Date) int {
	return int(market.DateOf(day.Time().AddDate(0, 0, -int(day)%100))) / 100
}

func ForeignRevenueItems(from, to market.Date) []Item {
	var items []Item
	for _, month := range Months(from, to) {
		if !HasForeignRevenues(month) || !revenueDue(month, to) {
			continue
		}
		items = append(items, Item{
			Key:     ForeignRevenueKey(month),
			Settled: endOfNextMonth(month),
			URL:     fmt.Sprintf("%s/t21sc03_%d_%d_1.html", revenueURL, month/100-1911, month%100),
			Validate: func(body []byte) error {
				_, err := ParseForeignRevenues(body)
				return err
			},
		})
	}
	return items
}

func (c *Client) FetchAll(ctx context.Context, items []Item) error {
	var failures []error
	for i, item := range items {
		if c.fresh(item) {
			continue
		}
		if err := c.Fetch(ctx, item.Key, item.URL, item.Validate); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, ErrBlocked) {
				return err
			}
			if item.MayLag && errors.Is(err, ErrNotPublished) {
				slog.Warn("not published yet, using the previous one", "key", item.Key)
				continue
			}
			failures = append(failures, err)
			if len(failures) >= 5 {
				break
			}
			continue
		}
		if (i+1)%50 == 0 {
			slog.Info("fetch progress", "done", i+1, "total", len(items), "key", item.Key)
		}
	}
	return errors.Join(failures...)
}

func (c *Client) Refresh(ctx context.Context, items []Item) error {
	err := c.FetchAll(ctx, items)
	saved := !slices.ContainsFunc(items, func(item Item) bool { return !c.Cached(item.Key) })
	if errors.Is(err, ErrBlocked) && saved {
		slog.Warn("refresh refused, using the saved pages", "error", err)
		return nil
	}
	return err
}

func Months(from, to market.Date) []int {
	var months []int
	last := int(to) / 100
	for month := int(from) / 100; month <= last; {
		months = append(months, month)
		if month%100 == 12 {
			month += 89
		} else {
			month++
		}
	}
	return months
}

func requireWholeMarket(day market.Date, rows, fewest int, err error) error {
	if day < wholeMarketFrom || rows >= fewest || ignoreNoData(err) != nil {
		return err
	}
	return fmt.Errorf("%w：%s 只有 %d 檔，至少要有 %d 檔", ErrIncomplete, day, rows, fewest)
}

func endOfYear(year int) market.Date { return market.Date(year*10000 + 1231) }

func endOfNextMonth(month int) market.Date {
	return market.DateOf(time.Date(month/100, time.Month(month%100+2), 0, 0, 0, 0, 0, time.UTC))
}

func ignoreNoData(err error) error { return allowNoData(err, true) }

func allowNoData(err error, allowed bool) error {
	if allowed && errors.Is(err, ErrNoData) {
		return nil
	}
	return err
}

func (c *Client) TradingDays(from, to market.Date) ([]market.Date, error) {
	var days []market.Date
	for _, item := range CalendarItems(from, to) {
		body, err := c.Read(item.Key)
		if err != nil {
			return nil, err
		}
		month, err := ParseCalendar(body)
		if err := allowNoData(err, item.Settled >= to); err != nil {
			return nil, err
		}
		for _, day := range month {
			if day >= from && day <= to {
				days = append(days, day)
			}
		}
	}
	return days, nil
}
