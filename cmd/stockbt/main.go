package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const firstDate = "2012-05-02"

const usage = `用法：stockbt <指令> [參數]

指令：
  fetch      從證交所與公開資訊觀測站下載歷史資料（可中斷後續傳）
  build      整理原始資料，建立回測用的資料檔並檢查品質
  benchmark  計算 0050 含息報酬與最大回撤
  train      訓練選股模型，每年只用該年以前的資料
  backtest   用歷史資料回測策略，並和 0050 比較
  paper      用虛擬資金從指定日期開始模擬交易，列出持股與下一次的目標
  weekly     每週模擬交易：依序更新資料、整理、模擬，並把報告存檔
  robustness 更換種子、起始日、成本與參數，檢查結果是否穩定

每個指令都可以加 -h 查看參數。`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "執行失敗：", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return nil
	}
	switch args[0] {
	case "fetch":
		err := fetch(ctx, args[1:])
		if errors.Is(err, source.ErrBlocked) {
			return fmt.Errorf("網站暫時擋下連線，已下載的資料都會保留，請過幾小時再執行同一個指令續傳：%w", err)
		}
		return err
	case "build":
		return build(args[1:])
	case "benchmark":
		return benchmark(args[1:])
	case "train":
		return train(args[1:])
	case "backtest":
		return runBacktest(args[1:])
	case "paper":
		return paper(args[1:])
	case "weekly":
		return weekly(ctx, args[1:])
	case "robustness":
		return robustness(args[1:])
	case "-h", "--help", "help":
		fmt.Println(usage)
		return nil
	default:
		return fmt.Errorf("沒有 %q 這個指令\n\n%s", args[0], usage)
	}
}

func fetch(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("fetch", flag.ContinueOnError)
	dir := flags.String("raw", "data/raw", "原始資料資料夾")
	fromText := flags.String("from", firstDate, "起始日期")
	toText := flags.String("to", latestCompleteDay(time.Now()).String(), "結束日期，預設是資料已經完整的最近一天")
	only := flags.String("only", "reference,quote,issued,flow,revenue", "要下載的資料，以逗號分隔；另有 history 與 history-shares：證交所每日行情與發行股數抓不到時，改從 FinMind 逐檔補（每小時最多 300 檔）；industry：從 FinMind 下載產業分類；otc：從 FinMind 下載上櫃股票，約 15 小時；valuation：從 FinMind 下載本益比與股價淨值比；margin：從 FinMind 下載融資融券")
	data := flags.String("data", defaultDataset, "資料檔，只用於 valuation 與 margin，決定要下載哪些股票")
	interval := flags.Duration("interval", 3*time.Second, "每次請求的最短間隔；weekly 固定用 20 秒，比較不會被擋")
	cooldown := flags.Duration("cooldown", 45*time.Minute, "被網站擋下後先等多久再續傳，每次加倍，連續 3 次仍被擋就停止；0 表示直接停止")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *cooldown < 0 || *interval < 0 {
		return errors.New("間隔與等待時間不能是負數")
	}
	from, to, err := parseRange(*fromText, *toText)
	if err != nil {
		return err
	}
	client := source.NewClient(*dir, *interval)
	client.Cooldown = *cooldown
	finmind := source.NewFinMindClient(*dir, *interval, os.Getenv("FINMIND_TOKEN"))
	finmind.Cooldown = *cooldown
	var days []market.Date
	loadDays := func() error {
		if days != nil {
			return nil
		}
		if err := client.FetchAll(ctx, source.CalendarItems(from, to)); err != nil {
			return err
		}
		days, err = client.TradingDays(from, to)
		return err
	}
	for _, kind := range strings.Split(*only, ",") {
		var items []source.Item
		if !slices.Contains([]string{"reference", "revenue", "industry", "valuation"}, kind) {
			if err := loadDays(); err != nil {
				return err
			}
		}
		switch kind {
		case "reference":
			items = source.ReferenceItems(from, to)
		case "quote":
			items = source.QuoteItems(days)
		case "history", "history-shares":
			codes, err := archive.HistoryCodes(client, days)
			if err != nil {
				return err
			}
			slog.Info("history plan", "kind", kind, "codes", len(codes))
			plan := source.HistoryItems
			if kind == "history-shares" {
				plan = source.HistorySharesItems
			}
			if err := finmind.FetchAll(ctx, plan(codes, from, to)); err != nil {
				return err
			}
		case "otc":
			if err := fetchOTC(ctx, finmind, days); err != nil {
				return err
			}
		case "industry":
			if err := finmind.FetchAll(ctx, source.IndustryItems(to)); err != nil {
				return err
			}
		case "valuation":
			ds, err := archive.Load(*data)
			if err != nil {
				return unreadable("資料檔", "stockbt build", err)
			}
			if err := finmind.FetchAll(ctx, source.ValuationItems(archive.LiquidCodes(ds), from, to)); err != nil {
				return err
			}
		case "issued":
			items = source.IssuedItems(days)
		case "margin":
			ds, err := archive.Load(*data)
			if err != nil {
				return err
			}
			if err := finmind.FetchAll(ctx, source.MarginItems(archive.LiquidCodes(ds), from, to)); err != nil {
				return err
			}
		case "flow":
			items = source.FlowItems(days)
		case "revenue":
			if err := client.FetchAll(ctx, source.ReportIndexItems(from, to)); err != nil {
				return err
			}
			reports, err := client.DomesticRevenueItems(from, to)
			if err != nil {
				return err
			}
			items = append(reports, source.ForeignRevenueItems(from, to)...)
		default:
			return fmt.Errorf("沒有 %q 這種資料", kind)
		}
		if err := client.FetchAll(ctx, items); err != nil {
			return err
		}
	}
	return nil
}
