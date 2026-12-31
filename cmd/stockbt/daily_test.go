package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

type fixedRanker []string

func (r fixedRanker) Rank(market.View) []string { return r }

func evening(day market.Date) time.Time {
	date := day.Time()
	return time.Date(date.Year(), date.Month(), date.Day(), 20, 30, 0, 0, taipei)
}

func TestDailyRecordsScoresBeforeTheOutcomeAndNeverChangesThem(t *testing.T) {
	t.Chdir(t.TempDir())
	dataUntil := func(day market.Date) *market.Dataset { return syntheticMarket(20230102, day, 20261225, 20270101) }
	if err := archive.Save(defaultDataset, dataUntil(20261228)); err != nil {
		t.Fatal(err)
	}
	output(t, "train", "-from-year", "2025", "-to-year", "2025")
	output(t, "train", "-market-aware", "-from-year", "2025", "-to-year", "2025")
	record := func(day, now, target market.Date) string {
		t.Helper()
		if err := recordDay(dataUntil(day), "daily", evening(now), target); err != nil {
			t.Fatal(err)
		}
		page, err := os.ReadFile("daily/index.html")
		if err != nil {
			t.Fatal(err)
		}
		return string(page)
	}
	file := func(name string) string {
		t.Helper()
		body, err := os.ReadFile(filepath.Join("daily", name))
		if err != nil {
			t.Fatal(err)
		}
		return string(body)
	}

	requireAll(t, record(20261228, 20261229, 20261228), "還沒有持股", "還沒有評分存檔", "還沒開始買", "2026-12-29 開盤第一次成交", "你不用做任何事")
	if _, err := os.Stat("daily/scores"); err == nil {
		t.Error("a score was saved after the next market open")
	}
	started := record(20261229, 20261229, 20261229)
	if strings.Contains(started, "還沒開始買") {
		t.Error("the page still says nothing was bought after the first trade")
	}
	requireAll(t, started, "算到 2026-12-29（週二）收盤", "週五換股", "2027-01-04", "已存檔 1 天的評分", "第一個結果在 2027-01-07", "測試")
	first := file("scores/2026-12-29.csv")
	models, live, _, err := loadOfficial(defaultModels)
	if err != nil {
		t.Fatal(err)
	}
	saved, err := scorebook{"daily/scores"}.load()
	if err != nil {
		t.Fatal(err)
	}
	ds := dataUntil(20261229)
	if want := live.Rank(market.NewView(ds, len(ds.Days)-1)); models.SeesMarket() || !slices.Equal(saved[0].ranked[currentModel], want) {
		t.Errorf("the saved order %v differs from the official ranking %v", saved[0].ranked[currentModel], want)
	}
	requireAll(t, first, "model,rank,code,name,score\ncurrent,1,", "\nnewer,1,")
	record(20261229, 20261229, 20261229)
	if again := file("scores/2026-12-29.csv"); again != first || strings.Count(file("scores/index.csv"), "\n") != 2 {
		t.Error("running again on the same day changed the saved scores")
	}
	requireAll(t, record(20261229, 20261230, 20261230), "還沒有 2026-12-30（週三）的行情，以下只算到 2026-12-29")
	requireAll(t, record(20270115, 20270115, 20270115), "已存檔 2 天的評分", "1 天，約等於 1 段不重疊的期間", "漏掉的日子不補")
	if header := strings.SplitN(file("pnl.csv"), "\n", 2)[0]; header != "day,official,0050,group_Monday,group_Tuesday,group_Wednesday,group_Thursday,group_Friday" {
		t.Errorf("unexpected columns %s", header)
	}
	for line := range strings.Lines(file("pnl.csv")) {
		if fields := strings.Split(line, ","); fields[0] != "day" && fields[1] != fields[3] {
			t.Errorf("trading on Mondays should match the official record: %s", line)
		}
	}
	if err := os.WriteFile("daily/scores/2026-12-29.csv", []byte(strings.Replace(first, "current,1,", "current,2,", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := recordDay(dataUntil(20270115), "daily", evening(20270115), 20270115); err == nil || !strings.Contains(err.Error(), "2026-12-29 的評分在存檔後被改過") {
		t.Errorf("changed scores were accepted: %v", err)
	}
}

func TestScoresAreAcceptedOnlyBeforeTheNextMarketOpen(t *testing.T) {
	for day, want := range map[market.Date]string{
		20261229: "2026-12-30T09:00:00+08:00",
		20261231: "2027-01-04T09:00:00+08:00",
	} {
		if got := nextOpen(day).Format(time.RFC3339); got != want {
			t.Errorf("%s: %s want %s", day, got, want)
		}
	}
}

func TestGroupsTradeWithTheScoresSavedThatDay(t *testing.T) {
	ds := syntheticMarket(20261201, 20261230)
	saved := []savedDay{{day: 20261229, ranked: map[string][]string{currentModel: {"1105", "1101"}}}}
	ranker := newArchivedRanker(saved, currentModel, fixedRanker{"1101", "1105"})
	last := len(ds.Days) - 1
	if got := ranker.Rank(market.NewView(ds, last-1)); !slices.Equal(got, []string{"1105", "1101"}) {
		t.Errorf("the saved order was not used: %v", got)
	}
	if got := ranker.Rank(market.NewView(ds, last)); !slices.Equal(got, []string{"1101", "1105"}) {
		t.Errorf("a day without saved scores should use the model: %v", got)
	}
}

func TestNextTradeSkipsHolidays(t *testing.T) {
	for weekday, want := range map[time.Weekday]market.Date{
		time.Monday: 20270104, time.Tuesday: 20270105, time.Wednesday: 20261230, time.Thursday: 20261231, time.Friday: 20270104,
	} {
		if got := nextTrade(20261229, weekday); got != want {
			t.Errorf("%s: %s want %s", weekday, got, want)
		}
	}
}

func TestDailyUpdateStopsWhenTheExchangeRefuses(t *testing.T) {
	t.Chdir(t.TempDir())
	refused := func(_ context.Context, args []string) error {
		if !slices.Contains(args, weeklyInterval.String()) {
			t.Errorf("the slow interval is missing from %v", args)
		}
		return fmt.Errorf("fetch quote/20261229: %w", source.ErrBlocked)
	}
	if err := updateOfficial(context.Background(), refused, 20261229); !errors.Is(err, source.ErrBlocked) {
		t.Errorf("the refusal was not reported: %v", err)
	}
	if _, err := os.Stat(defaultDataset); err == nil {
		t.Error("a data file was written without complete official data")
	}
}
