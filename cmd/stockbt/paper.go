package main

import (
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const paperFrom market.Date = 20261225

const (
	shownReasons = 2
	trialMonths  = 3
	recentWeeks  = 8
	recentDays   = 28
)

type notStarted struct{ latest, start market.Date }

func (e notStarted) Error() string {
	return fmt.Sprintf("資料只到 %s，還沒有 %s 以後的行情。\n請在 %s晚上 %d 點後執行 bin/stockbt weekly，如果當天臨時休市就改成下一個交易日", e.latest, e.start, dayWithWeekday(firstTradingDay(e.start)), completeHour-12)
}

func paper(args []string) error {
	_, err := paperReport(args, os.Stdout)
	return err
}

func paperReport(args []string, out io.Writer) (market.Date, error) {
	flags := flag.NewFlagSet("paper", flag.ContinueOnError)
	dataset := flags.String("data", defaultDataset, "資料檔")
	modelFile := flags.String("models", defaultModels, "模型檔")
	marketAwareFile := flags.String("market-aware-models", defaultMarketAwareModels, "新版模型檔，只用來並列觀察")
	startText := flags.String("from", paperFrom.String(), "模擬交易的起始日期")
	all := flags.Bool("all", false, "列出每一週的對照與每一筆成交，不只最近的")
	if err := parseFlags(flags, args); err != nil {
		return 0, err
	}
	start, err := parseDate(*startText)
	if err != nil {
		return 0, err
	}
	if start < paperFrom {
		return 0, fmt.Errorf("模擬交易最早從 %s 開始，不能用過去的日期重跑，想看過去的成績請用 bin/stockbt backtest", paperFrom)
	}
	ds, err := archive.Load(*dataset)
	if err != nil {
		return 0, unreadable("資料檔", "bin/stockbt build", err)
	}
	latest := ds.Days[len(ds.Days)-1]
	if latest < start {
		return 0, notStarted{latest, start}
	}
	models, ranker, year, err := loadOfficial(*modelFile)
	if err != nil {
		return 0, err
	}
	record := &decisionRecord{}
	var saved []savedDay
	if start == paperFrom && *modelFile == defaultModels && *marketAwareFile == defaultMarketAwareModels {
		if record, err = (decisionBook{decisionFolder}).load(); err != nil {
			return 0, err
		}
		if saved, err = (scorebook{filepath.Join(dailyFolder, scoresFolder)}).load(); err != nil {
			return 0, err
		}
	}
	config := paperConfig(start, latest)
	ranker = model.Memoize(ranker)
	portfolio := model.NewPortfolio(ranker)
	result, err := backtest.Run(ds, record.follow(officialStrategy, portfolio), config)
	if err != nil {
		return 0, err
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	config.PreviewNext = false
	write("模擬交易 %s ～ %s，模型只用 %d 年以前的資料訓練\n", start, latest, year)
	if start != paperFrom {
		write("注意：這是從 %s 才開始的另一次試算，不是 %s 起的正式紀錄\n", start, paperFrom)
	}
	newer, err := runNewer(ds, *marketAwareFile, config, record, saved)
	if err != nil {
		return 0, err
	}
	orders := plannedOrders(ds, result, config)
	exposure := exposureSummary(result.Next, investedShare(result), portfolio.Filter.Multiplier(market.NewView(ds, len(ds.Days)-1)) < 1)
	var baseline backtest.Result
	if len(result.Curve) > 1 {
		if baseline, err = runBenchmark(ds, config); err != nil {
			return 0, err
		}
		printHighlights(out, result, weekSummary(result, baseline), exposure, orders)
		printTrial(out, result, baseline, newer, *all)
	} else {
		printHighlights(out, result, "第一天只決定要買什麼，還沒有輸贏", exposure, orders)
	}
	printAccount(out, ds, result, models.Explain(market.NewView(ds, len(ds.Days)-1), year, slices.Collect(maps.Keys(result.Next))), *all)
	printCosts(out, ds, result, config.Costs)
	write("\n%s：\n", orderTitle(result, orders))
	printOrders(out, ds, orders, portfolio.KeepRank)
	official := version{result: result, skill: model.SelectionSkill(ds, newArchivedRanker(saved, currentModel, ranker), start)}
	if err := printMarketAware(out, ds, newer, config, official); err != nil {
		return 0, err
	}
	candidate, originals, err := printAnchored(out, ds, newer, config, record)
	if err != nil {
		return 0, err
	}
	breadth, err := printBreadth(out, ds, newer, config)
	if err != nil {
		return 0, err
	}
	if newer != nil && len(result.Curve) > 1 {
		rows := []standing{{"現行版（正式）", result}, {"新版", newer.result}}
		printStandings(out, append(slices.Concat(rows, originals, breadth), standing{"0050", baseline}), candidate)
	}
	record.print(out)
	write("選股能力：有評分存檔的 %d 天用當時的評分計算，其他日子用模型重算\n", len(saved))
	write("\n%s\n", unseenOutcome)
	return latest, nil
}

func loadOfficial(file string) (*model.WalkForward, model.Ranker, int, error) {
	models, err := model.Load(file)
	if err != nil {
		return nil, nil, 0, unreadable("模型檔", "bin/stockbt train", err)
	}
	if models.SeesMarket() {
		return nil, nil, 0, fmt.Errorf("正式的模擬交易固定用現行版模型，新版只並列觀察。請拿掉 -models，改用 -market-aware-models %s", file)
	}
	ranker, year, err := models.Frozen()
	if err != nil {
		return nil, nil, 0, fmt.Errorf("模型檔沒有內容：%w", err)
	}
	return models, ranker, year, nil
}

func paperConfig(start, end market.Date) backtest.Config {
	return backtest.Config{
		Start: start, End: end, Cash: initialCash, Costs: backtest.DefaultCosts(),
		MinTradeRate: minTradeRate, Limits: backtest.StockLimits(), PreviewNext: true,
	}
}

func printTrial(out io.Writer, result, baseline backtest.Result, newer *newerRun, all bool) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	mine, reference := backtest.Measure(result), backtest.Measure(baseline)
	first, last := result.Curve[0].Date, result.Curve[len(result.Curve)-1]
	write("模擬資產：%.0f 元（%+.2f%%）　0050 同期：%+.2f%%\n", last.Equity, mine.TotalReturn*100, reference.TotalReturn*100)
	write("最大回撤：%.2f%%　0050 同期：%.2f%%\n", mine.MaxDrawdown*100, reference.MaxDrawdown*100)
	if end := market.DateOf(first.Time().AddDate(0, trialMonths, 0)); last.Date < end {
		write("試跑進度：至少要到 %s 才滿 %d 個月，只用來確認流程與成交是否正常，輸贏多半是運氣\n", end, trialMonths)
	} else {
		write("試跑進度：已滿 %d 個月\n", trialMonths)
	}
	printWeeks(out, result, baseline, newer, all)
	if newer != nil {
		write("\n觀察中的做法見後面的「%s」\n", standingsTitle)
	}
}

func printWeeks(out io.Writer, result, baseline backtest.Result, newer *newerRun, all bool) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	weeks, referenceWeeks := backtest.Weekly(result), backtest.Weekly(baseline)
	total, referenceTotal := backtest.Measure(result).TotalReturn, backtest.Measure(baseline).TotalReturn
	observed := make([][]float64, len(weeks)+1)
	if newer == nil {
		write("\n| 每週到這天為止 | 現行版 | 0050 | 現行版減 0050 |\n|---|---|---|---|\n")
	} else {
		write("\n| 每週到這天為止 | 現行版 | 新版（觀察） | 0050 | 現行版減 0050 | 新版減 0050 |\n|---|---|---|---|---|---|\n")
		for i, week := range backtest.Weekly(newer.result) {
			observed[i] = []float64{week.Return}
		}
		observed[len(weeks)] = []float64{backtest.Measure(newer.result).TotalReturn}
	}
	earlier := max(0, len(weeks)-recentWeeks)
	if all {
		earlier = 0
	}
	for i, week := range weeks {
		if i < earlier {
			continue
		}
		label := week.End.String()
		if i == len(weeks)-1 && weekUnfinished(week.End) {
			label += "（這週還沒結束）"
		}
		write("%s", comparisonRow(label, referenceWeeks[i].Return, week.Return, observed[i]...))
	}
	write("%s", comparisonRow("開始到現在", referenceTotal, total, observed[len(weeks)]...))
	if earlier > 0 {
		write("\n只列最近 %d 週，更早的 %d 週用 bin/stockbt paper -all 看\n", recentWeeks, earlier)
	}
}

func comparisonRow(label string, reference, mine float64, observed ...float64) string {
	returns, gaps := "", ""
	for _, value := range append([]float64{mine}, observed...) {
		returns += fmt.Sprintf(" %+.2f%% |", value*100)
		gaps += fmt.Sprintf(" %+.2f 個百分點 |", shownGap(value, reference))
	}
	return fmt.Sprintf("| %s |%s %+.2f%% |%s\n", label, returns, reference*100, gaps)
}

var groupLabels = map[string]string{
	"momentum": "股價走勢", "volatility": "波動程度", "trading": "成交熱度", "size": "公司規模",
	"foreign": "外資買賣", "trust": "投信買賣", "dealer": "自營商買賣", "revenue": "月營收",
}

func describeReasons(reasons []model.Reason) string {
	if len(reasons) == 0 {
		return ""
	}
	var labels []string
	for _, reason := range reasons[:min(shownReasons, len(reasons))] {
		if reason.Score > 0 {
			labels = append(labels, groupLabels[reason.Group])
		}
	}
	if len(labels) == 0 {
		return "　沒有特別突出的單一原因"
	}
	return "　主要加分：" + strings.Join(labels, "、")
}

func printAccount(out io.Writer, ds *market.Dataset, result backtest.Result, reasons map[string][]model.Reason, all bool) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n現金：%.0f 元\n目前持股：%d 檔\n", result.Cash, len(result.Holdings))
	for _, held := range result.Holdings {
		value := held.Units * held.Price
		write("  %s %s　%.0f 股　收盤 %.2f　市值 %.0f 元　賺賠 %+.0f 元（%+.1f%%）%s\n", held.Code, ds.Instruments[held.Code].Name, held.Units, held.Price, value, value-held.Cost, (value/held.Cost-1)*100, haltedMark(ds, held.Code))
	}
	if len(result.Holdings) > 0 {
		write("  賺賠含配息，已扣買進費用，還沒扣賣出費用\n")
	}
	since := market.DateOf(ds.Days[len(ds.Days)-1].Time().AddDate(0, 0, -recentDays))
	fills := slices.DeleteFunc(slices.Clone(result.Fills), func(fill backtest.Fill) bool { return !all && fill.Date <= since })
	if earlier := len(result.Fills) - len(fills); earlier > 0 {
		write("\n成交紀錄：共 %d 筆，只列最近 %d 天的 %d 筆，全部用 bin/stockbt paper -all 看\n", len(result.Fills), recentDays, len(fills))
	} else {
		write("\n成交紀錄：%d 筆\n", len(result.Fills))
	}
	for _, fill := range fills {
		side := "買進"
		if fill.Units < 0 {
			side = "賣出"
		}
		write("  %s %s %s %s　%.0f 股　成交價 %.2f　費用 %.0f 元\n", fill.Date, side, fill.Code, ds.Instruments[fill.Code].Name, max(fill.Units, -fill.Units), fill.Price, fill.Fees)
	}
	for _, settled := range result.Settlements {
		write("  %s 下市結清 %s %s　收回 %.0f 元\n", settled.Date, settled.Code, ds.Instruments[settled.Code].Name, settled.Cash)
	}
	printUnfilled(out, ds, result)
	write("\n目標持股（以最新收盤計算）：\n")
	for _, code := range slices.Sorted(maps.Keys(result.Next)) {
		write("  %s %s　%.0f%%%s\n", code, ds.Instruments[code].Name, result.Next[code]*100, describeReasons(reasons[code]))
	}
}
