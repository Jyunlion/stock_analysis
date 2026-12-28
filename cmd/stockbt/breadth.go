package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	breadthMonths   = 12
	breadthGapDays  = 20
	breadthTitle    = "觀察中的做法：看多數股票強弱決定減碼（用新版模型選股，不是正式紀錄，請不要照著買）"
	breadthMeaning  = "可選股票中，站上自己 200 日均線的不到一半時，持股減半。目前正式做法是看 0050 有沒有跌破 200 日均線"
	breadthRule     = "報酬贏過看 0050 均線的做法，而且最大回撤不比它差"
	fullExposure    = "不減碼"
	reducedExposure = "減半"
)

func printBreadth(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config) ([]standing, error) {
	if newer == nil {
		return nil, nil
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	breadth, trend := model.DefaultBreadthFilter(), model.DefaultTrendFilter()
	today := market.NewView(ds, len(ds.Days)-1)
	strong, counted := breadth.Strong(today)
	write("\n%s\n%s\n", breadthTitle, breadthMeaning)
	write("今天站上 200 日均線的有 %d 檔，共 %d 檔。看多數股票：%s　看 0050 均線：%s\n", strong, counted, exposureName(breadth.Multiplier(today)), exposureName(trend.Multiplier(today)))
	if len(newer.result.Curve) < 2 {
		return nil, nil
	}
	config.PreviewNext = false
	portfolio := model.NewPortfolio(newer.ranker)
	portfolio.Filter = breadth
	mine, err := backtest.Run(ds, portfolio, config)
	if err != nil {
		return nil, err
	}
	score, reference := backtest.Measure(mine), backtest.Measure(newer.result)
	write("報酬：看多數股票 %+.2f%%　看 0050 均線 %+.2f%%\n", score.TotalReturn*100, reference.TotalReturn*100)
	write("最大回撤：看多數股票 %.2f%%　看 0050 均線 %.2f%%\n", score.MaxDrawdown*100, reference.MaxDrawdown*100)
	write("%s\n", breadthTrial{mine, newer.result, daysApart(ds, mine.Curve, breadth, trend)}.judgement())
	return []standing{{"新版，看多數股票減碼", mine}}, nil
}

func exposureName(multiplier float64) string {
	if multiplier < 1 {
		return reducedExposure
	}
	return fullExposure
}

func daysApart(ds *market.Dataset, curve []backtest.Point, a, b model.ExposureFilter) []market.Date {
	var apart []market.Date
	for _, point := range curve {
		view := market.NewView(ds, ds.IndexOnOrAfter(point.Date))
		if a.Multiplier(view) != b.Multiplier(view) {
			apart = append(apart, point.Date)
		}
	}
	return apart
}

type breadthTrial struct {
	mine, reference backtest.Result
	apart           []market.Date
}

func (b breadthTrial) judgement() string {
	earliest := market.DateOf(b.mine.Curve[0].Date.Time().AddDate(0, breadthMonths, 0))
	last := b.mine.Curve[len(b.mine.Curve)-1].Date
	if len(b.apart) < breadthGapDays || last < max(earliest, b.apart[breadthGapDays-1]) {
		return fmt.Sprintf("兩種做法結論不同的日子累計 %d 天。滿 %d 天而且到 %s 以後判斷一次，結果會寫在這裡。條件已先定好，中途不改：%s。不符合就停止觀察", len(b.apart), breadthGapDays, earliest, breadthRule)
	}
	day := b.judgementDay(max(earliest, b.apart[breadthGapDays-1]))
	mine, reference := measureUntil(b.mine, day), measureUntil(b.reference, day)
	var reasons []string
	if mine.TotalReturn <= reference.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過看 0050 均線的做法")
	}
	if mine.MaxDrawdown > reference.MaxDrawdown {
		reasons = append(reasons, "最大回撤較差")
	}
	outcome := "符合全部條件，可以考慮放進下一版。仍然不代表可以投入真錢"
	if len(reasons) > 0 {
		outcome = "不符合，因為" + strings.Join(reasons, "、") + "。不採用，停止觀察"
	}
	return fmt.Sprintf("%s 的判斷：%s\n條件：%s", day, outcome, breadthRule)
}

func (b breadthTrial) judgementDay(ready market.Date) market.Date {
	for _, point := range b.mine.Curve {
		if point.Date >= ready {
			return point.Date
		}
	}
	return ready
}
