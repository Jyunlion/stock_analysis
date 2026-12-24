package source

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	exchangeURL = "https://www.twse.com.tw/rwd/zh"
	revenueURL  = "https://mopsov.twse.com.tw/nas/t21/sii"
)

var actionPaths = map[string]string{
	"dividend":  "exRight/TWT49U",
	"reduction": "reducation/TWTAUU",
	"parvalue":  "change/TWTB8U",
	"etfsplit":  "split/TWTCAU",
}

type Item struct {
	Key      string
	URL      string
	Validate func([]byte) error
}

func CalendarItems(from, to market.Date) []Item {
	var items []Item
	for _, month := range Months(from, to) {
		items = append(items, Item{
			Key: fmt.Sprintf("calendar/%d", month),
			URL: fmt.Sprintf("%s/afterTrading/FMTQIK?date=%d01&response=json", exchangeURL, month),
			Validate: func(body []byte) error {
				_, err := ParseCalendar(body)
				return err
			},
		})
	}
	return items
}

func ReferenceItems(from, to market.Date) []Item {
	items := []Item{{
		Key: "delisting/all",
		URL: exchangeURL + "/company/suspendListing?response=json",
		Validate: func(body []byte) error {
			_, err := ParseDelistings(body)
			return err
		},
	}}
	for year := int(from) / 10000; year <= int(to)/10000; year++ {
		for kind, path := range actionPaths {
			items = append(items, Item{
				Key: fmt.Sprintf("action-%s/%d", kind, year),
				URL: fmt.Sprintf("%s/%s?startDate=%d0101&endDate=%d1231&response=json", exchangeURL, path, year, year),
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
				_, err := ParseQuotes(body)
				return err
			},
		})
	}
	return items
}

func FlowItems(days []market.Date) []Item {
	var items []Item
	for _, day := range days {
		items = append(items, Item{
			Key: "flow/" + day.Compact(),
			URL: fmt.Sprintf("%s/fund/T86?date=%s&selectType=ALLBUT0999&response=json", exchangeURL, day.Compact()),
			Validate: func(body []byte) error {
				_, err := ParseFlows(body, day)
				return err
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
			Key: "issued/" + day.Compact(),
			URL: fmt.Sprintf("%s/fund/MI_QFIIS?date=%s&selectType=ALLBUT0999&response=json", exchangeURL, day.Compact()),
			Validate: func(body []byte) error {
				_, err := ParseIssued(body)
				return err
			},
		})
	}
	return items
}

func RevenueItems(from, to market.Date) []Item {
	var items []Item
	for _, month := range Months(from, to) {
		for origin := range 2 {
			items = append(items, Item{
				Key: fmt.Sprintf("revenue/%d-%d", month, origin),
				URL: fmt.Sprintf("%s/t21sc03_%d_%d_%d.html", revenueURL, month/100-1911, month%100, origin),
				Validate: func(body []byte) error {
					_, err := ParseRevenues(body)
					return err
				},
			})
		}
	}
	return items
}

func (c *Client) FetchAll(ctx context.Context, items []Item) error {
	var failures []error
	for i, item := range items {
		if c.Cached(item.Key) {
			continue
		}
		if err := c.Fetch(ctx, item.Key, item.URL, item.Validate); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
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

func ignoreNoData(err error) error {
	if errors.Is(err, ErrNoData) {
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
		if err != nil {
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
