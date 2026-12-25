package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	completeHour   = 20
	reportFolder   = "data/paper"
	weeklyInterval = 20 * time.Second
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
	if err := run(ctx, []string{"fetch", "-to", target.String(), "-interval", weeklyInterval.String()}); err != nil {
		return err
	}
	if err := build([]string{"-to", target.String()}); err != nil {
		return err
	}
	return saveReport(*folder)
}

func saveReport(folder string) error {
	var report bytes.Buffer
	date, err := paperReport(nil, io.MultiWriter(os.Stdout, &report))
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
