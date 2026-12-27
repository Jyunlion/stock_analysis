package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func TestWeeklyUpdateChoosesTheRightDataAndNeverReportsOnBadData(t *testing.T) {
	blocked := fmt.Errorf("fetch quote/20261228: %w", source.ErrBlocked)
	incomplete := fmt.Errorf("fetch flow/20261228: %w", source.ErrIncomplete)
	broken := errors.New("broken")
	for _, test := range []struct {
		name                             string
		official, notices, backup, build error
		steps                            []string
		note, failure                    string
	}{
		{name: "everything arrives", steps: []string{"official", "notices", "build", "report"}},
		{name: "blocked", official: blocked, steps: []string{"official", "backup", "report"}, note: backupNote},
		{name: "blocked and the backup is late", official: blocked, backup: broken, steps: []string{"official", "backup"}, failure: "broken"},
		{name: "incomplete", official: incomplete, steps: []string{"official"}, failure: "這次不列買賣清單"},
		{name: "other failure", official: broken, steps: []string{"official"}, failure: "broken"},
		{name: "notices blocked", notices: blocked, steps: []string{"official", "notices", "build", "report"}},
		{name: "build fails", build: broken, steps: []string{"official", "notices", "build"}, failure: "broken"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var done []string
			note := ""
			step := func(name string, err error) error {
				done = append(done, name)
				return err
			}
			err := weeklySteps{
				fetch: func(_ context.Context, args []string) error {
					if !slices.Contains(args, "2026-12-28") {
						t.Errorf("fetch without the target day: %v", args)
					}
					if slices.Contains(args, "disposition") {
						return step("notices", test.notices)
					}
					return step("official", test.official)
				},
				build:  func([]string) error { return step("build", test.build) },
				backup: func(context.Context, market.Date) error { return step("backup", test.backup) },
				report: func(_, shown string) error {
					note = shown
					return step("report", nil)
				},
			}.run(t.Context(), 20261228, "reports")
			if !slices.Equal(done, test.steps) || note != test.note {
				t.Errorf("steps %v note %q, want %v %q", done, note, test.steps, test.note)
			}
			if test.failure == "" && err != nil || test.failure != "" && (err == nil || !strings.Contains(err.Error(), test.failure)) {
				t.Errorf("error %v, want %q", err, test.failure)
			}
		})
	}
}

func TestInterruptedWeeklyUpdateStopsBeforeTheReport(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	err := weeklySteps{
		fetch: func(_ context.Context, args []string) error {
			if slices.Contains(args, "disposition") {
				cancel()
				return ctx.Err()
			}
			return nil
		},
		build:  func([]string) error { t.Error("built after the interruption"); return nil },
		report: func(_, _ string) error { t.Error("reported after the interruption"); return nil },
	}.run(ctx, 20261228, "reports")
	if !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
}

func TestReportSaysWhenTheLatestTradingDayIsMissing(t *testing.T) {
	for _, test := range []struct {
		latest, target market.Date
		want           string
	}{
		{20261230, 20261231, "還沒有 2026-12-31（週四）的行情，這份報告只算到 2026-12-30"},
		{20261231, 20261231, ""},
		{20261224, 20261227, ""},
		{20261231, 20270103, ""},
	} {
		if got := lateDataNote(test.latest, test.target); test.want == "" && got != "" || !strings.Contains(got, test.want) {
			t.Errorf("%s of %s: %q", test.latest, test.target, got)
		}
	}
}

func TestFirstRunWithoutTodaysDataAsksToTryAgainLater(t *testing.T) {
	early := notStarted{20261224, 20261225}
	for target, want := range map[market.Date]string{
		20261227: "請在 2026-12-28（週一）晚上 8 點後執行",
		20261228: "還沒有 2026-12-28（週一）的行情，所以這次沒有買賣清單。請過幾小時再執行一次",
	} {
		if got := explainNotStarted(early, target); !strings.Contains(got.Error(), want) {
			t.Errorf("%s: %v", target, got)
		}
	}
	other := errors.New("other")
	if got := explainNotStarted(other, 20261228); !errors.Is(got, other) {
		t.Errorf("got %v", got)
	}
}
