package main

import (
	"fmt"
	"io"
	"math"
	"slices"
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

	observationRule = "扣掉成本後贏過 0050、最大回撤不比 0050 差、成本加倍後仍贏過 0050"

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
	seen := observation{mine, reference, mineCostly, referenceCostly}
	seen.printScores(out)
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
	write("%s\n", seen.judgement())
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

type observation struct{ mine, reference, mineCostly, referenceCostly backtest.Result }

func (o observation) printScores(out io.Writer) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	score, base := backtest.Measure(o.mine), backtest.Measure(o.reference)
	write("報酬：%+.2f%%　0050 同期：%+.2f%%\n", score.TotalReturn*100, base.TotalReturn*100)
	write("最大回撤：%.2f%%　0050 同期：%.2f%%\n", score.MaxDrawdown*100, base.MaxDrawdown*100)
	write("兩邊成本都加倍時的報酬：%+.2f%%　0050 同期：%+.2f%%\n", backtest.Measure(o.mineCostly).TotalReturn*100, backtest.Measure(o.referenceCostly).TotalReturn*100)
}

func (o observation) judgement() string {
	earliest := market.DateOf(o.mine.Curve[0].Date.Time().AddDate(0, observationMonths, 0))
	day, ready := o.judgementDay(earliest)
	if !ready {
		return fmt.Sprintf("已完成 %d 次交易。滿 %d 次而且到 %s 以後判斷一次，結果會寫在這裡。條件已先定好，中途不改：%s。不符合就停止觀察", completedTrades(o.mine.Fills), observationTrades, earliest, observationRule)
	}
	return o.outcomeOn(day)
}

func (o observation) outcomeOn(day market.Date) string {
	mine, reference := measureUntil(o.mine, day), measureUntil(o.reference, day)
	var reasons []string
	if mine.TotalReturn <= reference.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過 0050")
	}
	if mine.MaxDrawdown > reference.MaxDrawdown {
		reasons = append(reasons, "最大回撤比 0050 差")
	}
	if measureUntil(o.mineCostly, day).TotalReturn <= measureUntil(o.referenceCostly, day).TotalReturn {
		reasons = append(reasons, "成本加倍後沒有贏過 0050")
	}
	outcome := "符合全部條件，可以考慮採用。仍然不代表可以投入真錢"
	if len(reasons) > 0 {
		outcome = "不符合，因為" + strings.Join(reasons, "、") + "。不採用，停止觀察"
	}
	return fmt.Sprintf("%s 的判斷：%s\n條件：%s", day, outcome, observationRule)
}

func (o observation) judgementDay(earliest market.Date) (market.Date, bool) {
	for _, point := range o.mine.Curve {
		if point.Date >= earliest && completedTrades(fillsUntil(o.mine.Fills, point.Date)) >= observationTrades {
			return point.Date, true
		}
	}
	return 0, false
}

func fillsUntil(fills []backtest.Fill, day market.Date) []backtest.Fill {
	if end := slices.IndexFunc(fills, func(fill backtest.Fill) bool { return fill.Date > day }); end >= 0 {
		return fills[:end]
	}
	return fills
}

func measureUntil(result backtest.Result, day market.Date) backtest.Metrics {
	return backtest.Measure(version{result: result}.until(day).result)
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
