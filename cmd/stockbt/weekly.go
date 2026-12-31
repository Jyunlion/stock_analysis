package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const (
	completeHour   = 20
	reportFolder   = "data/paper"
	weeklyInterval = 20 * time.Second
	rawFolder      = "data/raw"

	maxOutdatedShare = 0.05

	partialBlockNote = "注意：證交所這次擋下部分連線，但行情與法人資料已經從證交所拿齊。缺的其他資料下次更新再補。\n"
	backupNote       = "注意：證交所這次擋下連線，最近幾天改用 FinMind 的資料，數字可能有小差異。之後會用證交所資料重算。\n"
)

var taipei = time.FixedZone("Asia/Taipei", 8*60*60)

func latestCompleteDay(now time.Time) market.Date {
	local := now.In(taipei)
	if local.Hour() < completeHour {
		local = local.AddDate(0, 0, -1)
	}
	return market.DateOf(local)
}

func weekly(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("weekly", flag.ContinueOnError)
	folder := flags.String("reports", reportFolder, "報告存檔的資料夾")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	target := latestCompleteDay(time.Now())
	fmt.Fprintf(os.Stderr, "更新資料到 %s（當天的資料要晚上 %d 點後才完整）\n", target, completeHour-12)
	return weeklySteps{fetch: fetch, build: build, backup: updateFromBackup, report: func(folder, note string) error { return saveReport(folder, note, target) }}.run(ctx, target, *folder)
}

type weeklySteps struct {
	fetch  func(context.Context, []string) error
	build  func([]string) error
	backup func(context.Context, market.Date) (bool, error)
	report func(folder, note string) error
}

func (s weeklySteps) run(ctx context.Context, target market.Date, folder string) error {
	period := []string{"-to", target.String(), "-interval", weeklyInterval.String(), "-cooldown", "0"}
	err := s.fetch(ctx, period)
	if errors.Is(err, source.ErrBlocked) {
		fmt.Fprintln(os.Stderr, "證交所暫時擋下連線。行情還沒拿齊的話，會改用 FinMind 逐檔補最近幾天，約需 3 小時，中斷後可以重新執行同一個指令")
		extended, err := s.backup(ctx, target)
		if err != nil {
			return err
		}
		if !extended {
			return s.report(folder, partialBlockNote)
		}
		return s.report(folder, backupNote)
	}
	if err != nil {
		return explainIncomplete(err)
	}
	if err := s.build([]string{"-to", target.String()}); err != nil {
		return err
	}
	return s.report(folder, "")
}

func explainIncomplete(err error) error {
	if errors.Is(err, source.ErrIncomplete) {
		return fmt.Errorf("這次不列買賣清單，請 1 小時後再執行同一個指令，只會重抓缺的部分：%w", err)
	}
	return err
}

func updateFromBackup(ctx context.Context, target market.Date) (bool, error) {
	from, err := parseDate(firstDate)
	if err != nil {
		return false, err
	}
	client := source.NewFinMindClient(rawFolder, 0, os.Getenv("FINMIND_TOKEN"))
	ds, err := archive.BuildLatest(client, from, target)
	if err != nil {
		return false, fmt.Errorf("找不到官方資料完整的日期，請等證交所恢復後先執行 bin/stockbt fetch：%w", err)
	}
	official := ds.Days[len(ds.Days)-1]
	if official < target {
		if err := extendWithBackup(ctx, client, ds, target); err != nil {
			return false, err
		}
	}
	latest := ds.Days[len(ds.Days)-1]
	fmt.Printf("證交所資料到 %s，FinMind 補到 %s\n", official, latest)
	return official < latest, archive.Save(defaultDataset, ds)
}

type backup struct {
	client *source.Client
	target market.Date
}

func (b backup) download(ctx context.Context, kind source.OTCKind, codes []string, from market.Date, latest int) error {
	outdated, err := archive.Outdated(b.client, kind, codes, b.target, latest)
	if err != nil {
		return err
	}
	for _, code := range outdated {
		if err := b.client.Discard(source.RecentKey(kind, code, b.target)); err != nil {
			return err
		}
	}
	slog.Info("backup plan", "kind", kind, "codes", len(codes))
	return b.client.FetchAll(ctx, source.RecentItems(kind, codes, from, b.target))
}

func (b backup) downloadComplete(ctx context.Context, kind source.OTCKind, codes []string, from market.Date, latest int) error {
	if err := b.download(ctx, kind, codes, from, latest); err != nil {
		return err
	}
	outdated, err := archive.Outdated(b.client, kind, codes, b.target, latest)
	if err != nil {
		return err
	}
	return requireComplete(len(outdated), len(codes))
}

func requireComplete(outdated, total int) error {
	if float64(outdated) > maxOutdatedShare*float64(total) {
		return fmt.Errorf("FinMind 還沒更新完（%d 檔裡有 %d 檔缺最新資料），所以這次不列買賣清單。請過幾小時再執行同一個指令，只會重抓缺的部分", total, outdated)
	}
	return nil
}

func extendWithBackup(ctx context.Context, client *source.Client, ds *market.Dataset, target market.Date) error {
	from := backup{client, target}
	official := ds.Days[len(ds.Days)-1]
	next := market.DateOf(official.Time().AddDate(0, 0, 1))
	codes := archive.RecentCodes(ds)
	companies := slices.DeleteFunc(slices.Clone(codes), func(code string) bool { return !ds.Instruments[code].IsCommonStock() })
	if err := from.download(ctx, source.OTCPrice, codes[:1], next, int(target)); err != nil {
		return err
	}
	latest, err := archive.LatestRecentDay(ds, client, target)
	if err != nil || latest == official {
		return err
	}
	if err := from.downloadComplete(ctx, source.OTCPrice, codes, next, int(latest)); err != nil {
		return err
	}
	if err := from.downloadComplete(ctx, source.OTCFlow, companies, next, int(latest)); err != nil {
		return err
	}
	month, err := archive.LatestUnpublishedRevenue(ds, client, target)
	if err != nil {
		return err
	}
	if month > 0 {
		if err := from.downloadComplete(ctx, source.OTCRevenue, companies, market.DateOf(target.Time().AddDate(-1, -4, 0)), month); err != nil {
			return err
		}
	}
	suspects, err := archive.SuspectedActions(ds, client, codes, target)
	if err != nil {
		return err
	}
	for _, kind := range []source.OTCKind{source.OTCDividend, source.OTCReduction} {
		if err := client.FetchAll(ctx, source.RecentItems(kind, suspects, next, target)); err != nil {
			return err
		}
	}
	return archive.Extend(ds, client, codes, target)
}

func missingDay(latest, target market.Date) (string, bool) {
	expected := lastTradingDay(target)
	return dayWithWeekday(expected), latest < market.DateOf(expected)
}

func lateDataNote(latest, target market.Date) string {
	day, missing := missingDay(latest, target)
	if !missing {
		return ""
	}
	return fmt.Sprintf("注意：還沒有 %s的行情，這份報告只算到 %s。請過幾小時再執行一次；如果當天臨時休市，就不用處理。\n", day, latest)
}

func explainNotStarted(err error, target market.Date) error {
	var early notStarted
	if !errors.As(err, &early) {
		return err
	}
	day, missing := missingDay(early.latest, target)
	if !missing || market.DateOf(lastTradingDay(target)) < early.start {
		return err
	}
	return fmt.Errorf("還沒有 %s的行情，所以這次沒有買賣清單。請過幾小時再執行一次；如果當天臨時休市，就改成下一個交易日晚上 %d 點後", day, completeHour-12)
}

func sealBeforeReport(now time.Time) error {
	ds, err := archive.Load(defaultDataset)
	if err != nil {
		return unreadable("資料檔", "bin/stockbt build", err)
	}
	outcome, err := sealDecisions(ds, decisionFolder, now)
	if err == nil && outcome != "" {
		fmt.Fprintln(os.Stderr, outcome)
	}
	return err
}

func saveReport(folder, note string, target market.Date) error {
	if err := sealBeforeReport(time.Now()); err != nil {
		return err
	}
	var body bytes.Buffer
	date, err := paperReport(nil, &body)
	if err != nil {
		return explainNotStarted(err, target)
	}
	var report bytes.Buffer
	for _, heading := range []string{note, lateDataNote(date, target)} {
		if heading != "" {
			_, _ = fmt.Fprintln(&report, heading)
		}
	}
	report.Write(body.Bytes())
	if _, err := os.Stdout.Write(report.Bytes()); err != nil {
		return err
	}
	path := filepath.Join(folder, date.String()+".txt")
	if err := errors.Join(os.MkdirAll(folder, 0o755), os.WriteFile(path, report.Bytes(), 0o644)); err != nil {
		return fmt.Errorf("報告存檔失敗：%w", err)
	}
	fmt.Printf("\n報告已存到 %s\n", path)
	return nil
}
