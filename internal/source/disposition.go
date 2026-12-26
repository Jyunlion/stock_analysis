package source

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const firstDispositionYear = 2026

func DispositionItems(from, to market.Date) []Item {
	var items []Item
	for year := max(firstDispositionYear, int(from)/10000); year <= int(to)/10000; year++ {
		last := min(to, endOfYear(year))
		items = append(items, Item{
			Key:     fmt.Sprintf("disposition/%d", year),
			Settled: last,
			URL:     fmt.Sprintf("%s/announcement/punish?startDate=%d0101&endDate=%s&response=json", exchangeURL, year, last.Compact()),
			Validate: func(body []byte) error {
				_, _, err := ParseDispositions(body)
				return err
			},
		})
	}
	return items
}

func ParseDispositions(body []byte) ([]market.Notice, market.Date, error) {
	through, err := queriedUntil(body)
	if err != nil {
		return nil, 0, err
	}
	parsed, err := decodeTable(body, "處置起迄時間")
	if errors.Is(err, ErrNoData) {
		return nil, through, nil
	}
	if err != nil {
		return nil, 0, err
	}
	at, err := parsed.columns("證券代號", "公布日期", "處置起迄時間")
	if err != nil {
		return nil, 0, err
	}
	var notices []market.Notice
	for _, row := range parsed.Data {
		notice := market.Notice{Code: text(row, at[0])}
		if in := (&market.Instrument{Code: notice.Code}); !in.IsCommonStock() {
			continue
		}
		from, to, ok := strings.Cut(text(row, at[2]), "～")
		if !ok {
			return nil, 0, fmt.Errorf("%s has no disposition period: %q", notice.Code, text(row, at[2]))
		}
		for _, field := range []struct {
			target *market.Date
			raw    string
		}{{&notice.Announced, text(row, at[1])}, {&notice.From, from}, {&notice.To, to}} {
			if *field.target, err = rocDate(strings.TrimSpace(field.raw)); err != nil {
				return nil, 0, err
			}
		}
		notices = append(notices, notice)
	}
	return notices, through, nil
}

func queriedUntil(body []byte) (market.Date, error) {
	var page struct{ Title string }
	if err := json.Unmarshal(body, &page); err != nil {
		return 0, fmt.Errorf("decode disposition page: %w", err)
	}
	_, last, ok := strings.Cut(page.Title, "至")
	if !ok {
		return 0, fmt.Errorf("disposition page has no period: %q", page.Title)
	}
	return rocDate(strings.TrimRight(strings.TrimSpace(last), ")"))
}
