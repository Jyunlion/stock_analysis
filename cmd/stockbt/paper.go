package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const paperFrom market.Date = 20261225

func paper(args []string) error {
	flags := flag.NewFlagSet("paper", flag.ContinueOnError)
	dataset := flags.String("data", defaultDataset, "資料檔")
	modelFile := flags.String("models", defaultModels, "模型檔")
	startText := flags.String("from", paperFrom.String(), "模擬交易的起始日期")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	start, err := parseDate(*startText)
	if err != nil {
		return err
	}
	if start < paperFrom {
		return fmt.Errorf("模擬交易最早從 %s 開始，不能用過去的日期重跑，想看過去的成績請用 stockbt backtest", paperFrom)
	}
	ds, err := archive.Load(*dataset)
	if err != nil {
		return unreadable("資料檔", "stockbt build", err)
	}
	latest := ds.Days[len(ds.Days)-1]
	if latest < start {
		return fmt.Errorf("資料只到 %s，還沒有 %s 以後的行情。\n請在 %s 之後第一個交易日的晚上執行 stockbt fetch 與 build，再執行一次 paper", latest, start, start)
	}
	models, err := model.Load(*modelFile)
	if err != nil {
		return unreadable("模型檔", "stockbt train", err)
	}
	ranker, year, err := models.Frozen()
	if err != nil {
		return fmt.Errorf("模型檔沒有內容：%w", err)
	}
	config := backtest.Config{
		Start: start, End: latest, Cash: initialCash, Costs: backtest.DefaultCosts(),
		MinTradeRate: minTradeRate, Limits: backtest.StockLimits(), PreviewNext: true,
	}
	result, err := backtest.Run(ds, model.NewPortfolio(ranker), config)
	if err != nil {
		return err
	}
	config.PreviewNext = false
	fmt.Printf("模擬交易 %s ～ %s，模型只用 %d 年以前的資料訓練\n", start, latest, year)
	if len(result.Curve) > 1 {
		baseline, err := runBenchmark(ds, config)
		if err != nil {
			return err
		}
		fmt.Printf("模擬資產：%.0f 元（%+.2f%%）　0050 同期：%+.2f%%\n", result.Curve[len(result.Curve)-1].Equity,
			backtest.Measure(result).TotalReturn*100, backtest.Measure(baseline).TotalReturn*100)
	}
	printAccount(ds, result)
	return nil
}

func orderTiming(result backtest.Result) string {
	if len(result.Curve) == 1 {
		return "今天是模擬交易第一天，下一個交易日就會照這份清單買進"
	}
	return "只有今天是該週最後一個交易日時才會成交，其他日子僅供參考"
}

func printAccount(ds *market.Dataset, result backtest.Result) {
	fmt.Printf("\n現金：%.0f 元\n目前持股：%d 檔\n", result.Cash, len(result.Holdings))
	for _, held := range result.Holdings {
		fmt.Printf("  %s %s　%.0f 股　收盤 %.2f　市值 %.0f 元\n", held.Code, ds.Instruments[held.Code].Name, held.Units, held.Price, held.Units*held.Price)
	}
	fmt.Printf("\n成交紀錄：%d 筆\n", len(result.Fills))
	for _, fill := range result.Fills {
		side := "買進"
		if fill.Units < 0 {
			side = "賣出"
		}
		fmt.Printf("  %s %s %s %s　%.0f 股　成交價 %.2f　費用 %.0f 元\n", fill.Date, side, fill.Code, ds.Instruments[fill.Code].Name, max(fill.Units, -fill.Units), fill.Price, fill.Fees)
	}
	fmt.Println("\n目標持股（以最新收盤計算）：")
	for _, code := range slices.Sorted(maps.Keys(result.Next)) {
		fmt.Printf("  %s %s　%.0f%%\n", code, ds.Instruments[code].Name, result.Next[code]*100)
	}
	fmt.Printf("\n下一個交易日開盤的買賣清單（%s）：\n", orderTiming(result))
	printOrders(os.Stdout, ds, plannedOrders(ds, result))
}
