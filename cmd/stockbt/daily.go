package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const (
	dailyFolder  = "data/paper/daily"
	scoresFolder = "scores"
	dailyPage    = "index.html"
	dailyCurves  = "pnl.csv"
)

var (
	groupNames    = map[time.Weekday]string{time.Monday: "週一換股", time.Tuesday: "週二換股", time.Wednesday: "週三換股", time.Thursday: "週四換股", time.Friday: "週五換股"}
	groupWeekdays = []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	skillHorizons = []int{5, model.SelectionDays}
)

func trackDaily(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("daily", flag.ContinueOnError)
	folder := flags.String("out", dailyFolder, "每日紀錄的資料夾")
	skipUpdate := flags.Bool("no-update", false, "不下載，直接用目前的資料檔，例如剛執行過 weekly")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	target := latestCompleteDay(time.Now())
	var late error
	if !*skipUpdate {
		if late = updateOfficial(ctx, fetch, target); late != nil && !errors.Is(late, source.ErrBlocked) && !errors.Is(late, source.ErrIncomplete) {
			return late
		}
	}
	ds, err := archive.Load(defaultDataset)
	if err != nil {
		return unreadable("資料檔", "bin/stockbt build", err)
	}
	if err := recordDay(ds, *folder, time.Now(), target); err != nil {
		return explainNotStarted(err, target)
	}
	if late != nil {
		return fmt.Errorf("證交所的資料沒有拿齊，今天的評分可能還沒存檔。請在下一個交易日 %d 點開盤前再執行一次：%w", marketOpenHour, late)
	}
	return nil
}

func updateOfficial(ctx context.Context, fetch func(context.Context, []string) error, target market.Date) error {
	fetchErr := fetch(ctx, []string{"-to", target.String(), "-interval", weeklyInterval.String(), "-cooldown", "0"})
	if fetchErr == nil {
		return build([]string{"-to", target.String()})
	}
	if !errors.Is(fetchErr, source.ErrBlocked) {
		return fetchErr
	}
	from, err := parseDate(firstDate)
	if err != nil {
		return err
	}
	ds, err := archive.BuildLatest(source.NewClient(rawFolder, 0), from, target)
	if err != nil {
		return fetchErr
	}
	if err := archive.Save(defaultDataset, ds); err != nil {
		return err
	}
	if _, missing := missingDay(ds.Days[len(ds.Days)-1], target); missing {
		return fetchErr
	}
	return nil
}

type group struct {
	name    string
	weekday time.Weekday
	result  backtest.Result
}

type dailyRecord struct {
	official, baseline backtest.Result
	groups             []group
	saved              []savedDay
	skills             []skillRecord
}

type skillRecord struct {
	horizon, days  int
	current, newer float64
	hasNewer       bool
	firstKnown     market.Date
}

func recordDay(ds *market.Dataset, folder string, now time.Time, target market.Date) error {
	latest := ds.Days[len(ds.Days)-1]
	if latest < paperFrom {
		return notStarted{latest, paperFrom}
	}
	models, live, year, err := loadOfficial(defaultModels)
	if err != nil {
		return err
	}
	sources := []scoreSource{{currentModel, defaultModels, models, year}}
	if newer, err := model.Load(defaultMarketAwareModels); err == nil {
		_, newerYear, err := newer.Frozen()
		if err != nil {
			return err
		}
		sources = append(sources, scoreSource{newerModel, defaultMarketAwareModels, newer, newerYear})
	} else if !errors.Is(err, os.ErrNotExist) {
		return unreadable("新版模型檔", "bin/stockbt train -market-aware", err)
	}
	book := scorebook{filepath.Join(folder, scoresFolder)}
	outcome, err := book.save(ds, sources, now)
	if err != nil {
		return err
	}
	fmt.Println(outcome)
	sealed, err := sealDecisions(ds, decisionFolder, now)
	if err != nil {
		return err
	}
	fmt.Println(sealed)
	decisions, err := decisionBook{decisionFolder}.load()
	if err != nil {
		return err
	}
	saved, err := book.load()
	if err != nil {
		return err
	}
	record, err := simulateDaily(ds, model.Memoize(live), saved, decisions)
	if err != nil {
		return err
	}
	if err := errors.Join(writeCurves(filepath.Join(folder, dailyCurves), record), writeDailyPage(filepath.Join(folder, dailyPage), newPageData(ds, record, now, target))); err != nil {
		return fmt.Errorf("每日紀錄存檔失敗：%w", err)
	}
	printDaily(record, filepath.Join(folder, dailyPage))
	return nil
}

func simulateDaily(ds *market.Dataset, live model.Ranker, saved []savedDay, decisions *decisionRecord) (dailyRecord, error) {
	record := dailyRecord{saved: saved, skills: measureSaved(ds, saved)}
	config := paperConfig(paperFrom, ds.Days[len(ds.Days)-1])
	var err error
	if record.official, err = backtest.Run(ds, decisions.follow(officialStrategy, model.NewPortfolio(live)), config); err != nil {
		return record, err
	}
	if record.baseline = record.official; len(record.official.Curve) > 1 {
		if record.baseline, err = runBenchmark(ds, config); err != nil {
			return record, err
		}
	}
	ranker := newArchivedRanker(saved, currentModel, live)
	for _, weekday := range groupWeekdays {
		config.TradeWeekday = weekday
		result, err := backtest.Run(ds, model.NewPortfolio(ranker), config)
		if err != nil {
			return record, err
		}
		record.groups = append(record.groups, group{groupNames[weekday], weekday, result})
	}
	return record, nil
}

func measureSaved(ds *market.Dataset, saved []savedDay) []skillRecord {
	var records []skillRecord
	for _, horizon := range skillHorizons {
		record := skillRecord{horizon: horizon, hasNewer: len(saved) > 0}
		for _, item := range saved {
			day := ds.IndexOnOrAfter(item.day)
			current, known := model.TopExcess(ds, item.ranked[currentModel], day, horizon)
			if !known {
				continue
			}
			newer, known := model.TopExcess(ds, item.ranked[newerModel], day, horizon)
			record.days++
			record.current += current
			record.newer += newer
			record.hasNewer = record.hasNewer && known
		}
		if record.days > 0 {
			record.current /= float64(record.days)
			record.newer /= float64(record.days)
		} else if len(saved) > 0 {
			record.firstKnown = tradingDaysAfter(saved[0].day, horizon+1)
		}
		records = append(records, record)
	}
	return records
}

func tradingDaysAfter(day market.Date, count int) market.Date {
	for range count {
		day = market.DateOf(nearestTradingDay(market.DateOf(day.Time().AddDate(0, 0, 1)), 1))
	}
	return day
}

func nextTrade(latest market.Date, weekday time.Weekday) market.Date {
	day := latest.Time().AddDate(0, 0, 1)
	for day.Weekday() != weekday {
		day = day.AddDate(0, 0, 1)
	}
	return market.DateOf(nearestTradingDay(market.DateOf(day), 1))
}

func (r dailyRecord) groupAverage(day int) float64 {
	sum := 0.0
	for _, item := range r.groups {
		sum += growth(item.result, day)
	}
	return sum / float64(len(r.groups))
}

func growth(result backtest.Result, day int) float64 {
	return result.Curve[day].Equity/result.InitialCash - 1
}

func writeCurves(path string, record dailyRecord) error {
	header := []string{"day", "official", "0050"}
	for _, item := range record.groups {
		header = append(header, "group_"+item.weekday.String())
	}
	rows := [][]string{header}
	for day, point := range record.official.Curve {
		row := []string{point.Date.String()}
		for _, result := range append([]backtest.Result{record.official, record.baseline}, groupResults(record.groups)...) {
			row = append(row, fmt.Sprintf("%.6f", growth(result, day)))
		}
		rows = append(rows, row)
	}
	text, err := csvText(rows)
	if err != nil {
		return err
	}
	return errors.Join(os.MkdirAll(filepath.Dir(path), 0o755), os.WriteFile(path, []byte(text), 0o644))
}

func groupResults(groups []group) []backtest.Result {
	var results []backtest.Result
	for _, item := range groups {
		results = append(results, item.result)
	}
	return results
}

func printDaily(record dailyRecord, page string) {
	last := len(record.official.Curve) - 1
	fmt.Printf("\n%s 收盤，開始到現在：正式模擬 %+.2f%%，五組平均 %+.2f%%，0050 %+.2f%%\n",
		record.official.Curve[last].Date, growth(record.official, last)*100, record.groupAverage(last)*100, growth(record.baseline, last)*100)
	for _, item := range record.groups {
		fmt.Printf("  %s %+.2f%%，最大回撤 %.2f%%\n", item.name, growth(item.result, last)*100, backtest.Measure(item.result).MaxDrawdown*100)
	}
	fmt.Printf("已存檔 %d 天的評分\n損益頁面：%s\n", len(record.saved), page)
}
