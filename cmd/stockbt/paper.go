package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const paperFrom market.Date = 20261225

const shownReasons = 2

func paper(args []string) error {
	_, err := paperReport(args, os.Stdout)
	return err
}

func paperReport(args []string, out io.Writer) (market.Date, error) {
	flags := flag.NewFlagSet("paper", flag.ContinueOnError)
	dataset := flags.String("data", defaultDataset, "資料檔")
	modelFile := flags.String("models", defaultModels, "模型檔")
	startText := flags.String("from", paperFrom.String(), "模擬交易的起始日期")
	if err := parseFlags(flags, args); err != nil {
		return 0, err
	}
	start, err := parseDate(*startText)
	if err != nil {
		return 0, err
	}
	if start < paperFrom {
		return 0, fmt.Errorf("模擬交易最早從 %s 開始，不能用過去的日期重跑，想看過去的成績請用 stockbt backtest", paperFrom)
	}
	ds, err := archive.Load(*dataset)
	if err != nil {
		return 0, unreadable("資料檔", "stockbt build", err)
	}
	latest := ds.Days[len(ds.Days)-1]
	if latest < start {
		return 0, fmt.Errorf("資料只到 %s，還沒有 %s 以後的行情。\n請在 %s 之後第一個交易日的晚上執行 stockbt fetch 與 build，再執行一次 paper", latest, start, start)
	}
	models, err := model.Load(*modelFile)
	if err != nil {
		return 0, unreadable("模型檔", "stockbt train", err)
	}
	ranker, year, err := models.Frozen()
	if err != nil {
		return 0, fmt.Errorf("模型檔沒有內容：%w", err)
	}
	config := backtest.Config{
		Start: start, End: latest, Cash: initialCash, Costs: backtest.DefaultCosts(),
		MinTradeRate: minTradeRate, Limits: backtest.StockLimits(), PreviewNext: true,
	}
	result, err := backtest.Run(ds, model.NewPortfolio(ranker), config)
	if err != nil {
		return 0, err
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	config.PreviewNext = false
	write("模擬交易 %s ～ %s，模型只用 %d 年以前的資料訓練\n", start, latest, year)
	if len(result.Curve) > 1 {
		baseline, err := runBenchmark(ds, config)
		if err != nil {
			return 0, err
		}
		write("模擬資產：%.0f 元（%+.2f%%）　0050 同期：%+.2f%%\n", result.Curve[len(result.Curve)-1].Equity,
			backtest.Measure(result).TotalReturn*100, backtest.Measure(baseline).TotalReturn*100)
	}
	printAccount(out, ds, result, models.Explain(market.NewView(ds, len(ds.Days)-1), year, slices.Collect(maps.Keys(result.Next))))
	return latest, nil
}

func orderTiming(result backtest.Result) string {
	if len(result.Curve) == 1 {
		return "今天是模擬交易第一天，下一個交易日就會照這份清單買進"
	}
	return "只有今天是該週最後一個交易日時才會成交，其他日子僅供參考"
}

var groupLabels = map[string]string{
	"momentum": "股價走勢", "volatility": "波動程度", "trading": "成交熱度", "size": "公司規模",
	"foreign": "外資買賣", "trust": "投信買賣", "dealer": "自營商買賣", "revenue": "月營收", "margin": "融資融券",
}

func describeReasons(reasons []model.Reason) string {
	var labels []string
	for _, reason := range reasons[:min(shownReasons, len(reasons))] {
		if reason.Score > 0 {
			labels = append(labels, groupLabels[reason.Group])
		}
	}
	if len(labels) == 0 {
		return ""
	}
	return "　主要加分：" + strings.Join(labels, "、")
}

func printAccount(out io.Writer, ds *market.Dataset, result backtest.Result, reasons map[string][]model.Reason) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n現金：%.0f 元\n目前持股：%d 檔\n", result.Cash, len(result.Holdings))
	for _, held := range result.Holdings {
		write("  %s %s　%.0f 股　收盤 %.2f　市值 %.0f 元\n", held.Code, ds.Instruments[held.Code].Name, held.Units, held.Price, held.Units*held.Price)
	}
	write("\n成交紀錄：%d 筆\n", len(result.Fills))
	for _, fill := range result.Fills {
		side := "買進"
		if fill.Units < 0 {
			side = "賣出"
		}
		write("  %s %s %s %s　%.0f 股　成交價 %.2f　費用 %.0f 元\n", fill.Date, side, fill.Code, ds.Instruments[fill.Code].Name, max(fill.Units, -fill.Units), fill.Price, fill.Fees)
	}
	write("\n目標持股（以最新收盤計算）：\n")
	for _, code := range slices.Sorted(maps.Keys(result.Next)) {
		write("  %s %s　%.0f%%%s\n", code, ds.Instruments[code].Name, result.Next[code]*100, describeReasons(reasons[code]))
	}
	write("\n下一個交易日開盤的買賣清單（%s）：\n", orderTiming(result))
	printOrders(out, ds, plannedOrders(ds, result))
}
