package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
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
	backupNote     = "注意：證交所這次擋下連線，最近幾天改用 FinMind 的資料，數字可能有小差異。之後會用證交所資料重算。\n"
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
	err := fetch(ctx, []string{"-to", target.String(), "-interval", weeklyInterval.String(), "-cooldown", "0"})
	if errors.Is(err, source.ErrBlocked) {
		fmt.Fprintln(os.Stderr, "證交所暫時擋下連線，改用 FinMind 逐檔補最近幾天，約需 3 小時，中斷後可以重新執行同一個指令")
		if err := updateFromBackup(ctx, target); err != nil {
			return err
		}
		return saveReport(*folder, backupNote)
	}
	if err != nil {
		return err
	}
	if err := build([]string{"-to", target.String()}); err != nil {
		return err
	}
	return saveReport(*folder, "")
}

func updateFromBackup(ctx context.Context, target market.Date) error {
	from, err := parseDate(firstDate)
	if err != nil {
		return err
	}
	client := source.NewFinMindClient(rawFolder, 0, os.Getenv("FINMIND_TOKEN"))
	ds, err := archive.BuildLatest(client, from, target)
	if err != nil {
		return fmt.Errorf("找不到官方資料完整的日期，請等證交所恢復後先執行 stockbt fetch：%w", err)
	}
	official := ds.Days[len(ds.Days)-1]
	if official < target {
		if err := extendWithBackup(ctx, client, ds, target); err != nil {
			return err
		}
	}
	latest := ds.Days[len(ds.Days)-1]
	fmt.Printf("證交所資料到 %s，FinMind 補到 %s\n", official, latest)
	return archive.Save(defaultDataset, ds)
}

func extendWithBackup(ctx context.Context, client *source.Client, ds *market.Dataset, target market.Date) error {
	next := market.DateOf(ds.Days[len(ds.Days)-1].Time().AddDate(0, 0, 1))
	download := func(kind source.OTCKind, codes []string, from market.Date) error {
		slog.Info("backup plan", "kind", kind, "codes", len(codes))
		return client.FetchAll(ctx, source.RecentItems(kind, codes, from, target))
	}
	codes := archive.RecentCodes(ds)
	if err := download(source.OTCPrice, codes, next); err != nil {
		return err
	}
	if err := download(source.OTCFlow, codes[1:], next); err != nil {
		return err
	}
	published, err := archive.UnpublishedRevenue(ds, client, target)
	if err != nil {
		return err
	}
	if published {
		if err := download(source.OTCRevenue, codes[1:], market.DateOf(target.Time().AddDate(-1, -4, 0))); err != nil {
			return err
		}
	}
	suspects, err := archive.SuspectedActions(ds, client, codes, target)
	if err != nil {
		return err
	}
	for _, kind := range []source.OTCKind{source.OTCDividend, source.OTCReduction} {
		if err := download(kind, suspects, next); err != nil {
			return err
		}
	}
	return archive.Extend(ds, client, codes, target)
}

func saveReport(folder, note string) error {
	var report bytes.Buffer
	out := io.MultiWriter(os.Stdout, &report)
	if note != "" {
		_, _ = fmt.Fprintln(out, note)
	}
	date, err := paperReport(nil, out)
	if err != nil {
		return err
	}
	path := filepath.Join(folder, date.String()+".txt")
	if err := errors.Join(os.MkdirAll(folder, 0o755), os.WriteFile(path, report.Bytes(), 0o644)); err != nil {
		return fmt.Errorf("報告存檔失敗：%w", err)
	}
	fmt.Printf("\n報告已存到 %s\n", path)
	return nil
}
