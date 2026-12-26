package main

import (
	"fmt"
	"io"
	"math"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/disposition"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

const (
	observationMonths = 6
	observationTrades = 40
	doubleCosts       = 2

	dispositionMeaning = "處置股：短期漲跌太大，被證交所限制一段時間只能每 5～20 分鐘撮合一次的股票"

	observationTitle = "觀察中的做法：買進處置股（還沒通過檢驗，不是正式紀錄，請不要照著買）"
)

func printObservation(out io.Writer, ds *market.Dataset, config backtest.Config) error {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n%s\n", observationTitle, dispositionMeaning)
	if ds.NoticesThrough < config.End {
		write("處置股公告還沒更新到 %s，這次不計算，下次更新後會補算\n", config.End)
		return nil
	}
	first := ds.IndexOnOrAfter(config.Start)
	if ds.IndexOnOrBefore(config.End) <= first {
		write("%s 收盤後決定，下一個交易日開始計算\n", ds.Days[first])
		return nil
	}
	config.Costs, config.Limits = disposition.Costs(config.Costs), disposition.Limits()
	costly := config
	costly.Costs = config.Costs.Times(doubleCosts)
	mine, reference, err := observe(ds, config)
	if err != nil {
		return err
	}
	mineCostly, referenceCostly, err := observe(ds, costly)
	if err != nil {
		return err
	}
	score, base := backtest.Measure(mine), backtest.Measure(reference)
	write("報酬：%+.2f%%　0050 同期：%+.2f%%\n", score.TotalReturn*100, base.TotalReturn*100)
	write("最大回撤：%.2f%%　0050 同期：%.2f%%\n", score.MaxDrawdown*100, base.MaxDrawdown*100)
	write("兩邊成本都加倍時的報酬：%+.2f%%　0050 同期：%+.2f%%\n", backtest.Measure(mineCostly).TotalReturn*100, backtest.Measure(referenceCostly).TotalReturn*100)
	var held []string
	for _, holding := range mine.Holdings {
		if holding.Code != strategy.BenchmarkCode {
			held = append(held, holding.Code+" "+ds.Instruments[holding.Code].Name)
		}
	}
	if len(held) == 0 {
		held = []string{"沒有，錢先全部放在 0050"}
	}
	write("目前持有的處置股：%s\n", strings.Join(held, "、"))
	judged := market.DateOf(ds.Days[first].Time().AddDate(0, observationMonths, 0))
	write("已完成 %d 次交易。滿 %d 次而且到 %s 以後，才判斷要不要採用\n", completedTrades(mine.Fills), observationTrades, judged)
	return nil
}

func observe(ds *market.Dataset, config backtest.Config) (mine, reference backtest.Result, err error) {
	rule := &disposition.Strategy{Core: strategy.BenchmarkCode, Events: disposition.Events(ds, ds.Notices)}
	if mine, err = backtest.Run(ds, rule, config); err != nil {
		return mine, reference, err
	}
	reference, err = backtest.Run(ds, &strategy.BuyAndHold{Code: strategy.BenchmarkCode}, config)
	return mine, reference, err
}

func completedTrades(fills []backtest.Fill) int {
	const nothing = 1e-6
	units := map[string]float64{}
	completed := 0
	for _, fill := range fills {
		units[fill.Code] += fill.Units
		if fill.Code != strategy.BenchmarkCode && fill.Units < 0 && math.Abs(units[fill.Code]) < nothing {
			completed++
		}
	}
	return completed
}
