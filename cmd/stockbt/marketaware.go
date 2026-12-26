package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

const (
	marketAwareMonths = 12
	marketAwareTitle  = "觀察中的做法：看得到市況的新版模型（和現行版並列比較，不是正式紀錄，請不要照著買）"
	marketAwareRule   = "報酬要贏過現行版與 0050，而且最大回撤不能比 0050 差"
	marketAwareUsage  = "改用看得到市況的新版模型（" + defaultMarketAwareModels + "）"
)

func printMarketAware(out io.Writer, ds *market.Dataset, file string, config backtest.Config, current backtest.Result) error {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n", marketAwareTitle)
	models, err := model.Load(file)
	if errors.Is(err, fs.ErrNotExist) {
		write("還沒有新版模型，這次不計算。執行 bin/stockbt train -market-aware 後，下次會從 %s 起補算\n", config.Start)
		return nil
	}
	if err != nil {
		return unreadable("新版模型檔", "bin/stockbt train -market-aware", err)
	}
	ranker, _, err := models.Frozen()
	if err != nil {
		return fmt.Errorf("新版模型檔沒有內容：%w", err)
	}
	config.PreviewNext = true
	mine, err := backtest.Run(ds, model.NewPortfolio(ranker), config)
	if err != nil {
		return err
	}
	write("目前市況：%s\n", describeState(models.MarketState(market.NewView(ds, len(ds.Days)-1))))
	config.PreviewNext = false
	baseline := current
	if len(mine.Curve) > 1 {
		if baseline, err = runBenchmark(ds, config); err != nil {
			return err
		}
		score, official, base := backtest.Measure(mine), backtest.Measure(current), backtest.Measure(baseline)
		write("報酬：新版 %+.2f%%　現行版 %+.2f%%　0050 %+.2f%%\n", score.TotalReturn*100, official.TotalReturn*100, base.TotalReturn*100)
		write("最大回撤：新版 %.2f%%　現行版 %.2f%%　0050 %.2f%%\n", score.MaxDrawdown*100, official.MaxDrawdown*100, base.MaxDrawdown*100)
	}
	if mine.Next != nil {
		write("新版的目標持股：%s\n", compareTargets(ds, mine.Next, current.Next))
		write("市況只影響挑哪些股票。買多少和現行版一樣，只在 0050 跌破 200 日均線時減半\n")
	}
	write("%s\n", judgement(mine, current, baseline))
	return nil
}

func judgement(mine, current, benchmark backtest.Result) string {
	day := market.DateOf(mine.Curve[0].Date.Time().AddDate(0, marketAwareMonths, 0))
	if mine.Curve[len(mine.Curve)-1].Date < day {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷一次，結果會寫在這裡。換成新版的條件已先定好，中途不改：%s。不符合就維持現行版", day, marketAwareMonths, marketAwareRule)
	}
	score, official, base := measureUntil(mine, day), measureUntil(current, day), measureUntil(benchmark, day)
	var reasons []string
	if score.TotalReturn <= official.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過現行版")
	}
	if score.TotalReturn <= base.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過 0050")
	}
	if score.MaxDrawdown > base.MaxDrawdown {
		reasons = append(reasons, "最大回撤比 0050 差")
	}
	outcome := "符合全部條件，可以考慮換成新版"
	if len(reasons) > 0 {
		outcome = "不符合，因為" + strings.Join(reasons, "、") + "。維持現行版"
	}
	return fmt.Sprintf("%s 滿 %d 個月的判斷：%s\n條件：%s", day, marketAwareMonths, outcome, marketAwareRule)
}

func measureUntil(result backtest.Result, day market.Date) backtest.Metrics {
	end := slices.IndexFunc(result.Curve, func(point backtest.Point) bool { return point.Date > day })
	if end >= 0 {
		result.Curve = result.Curve[:end]
	}
	return backtest.Measure(result)
}

func compareTargets(ds *market.Dataset, mine, current map[string]float64) string {
	stocks := func(targets, exclude map[string]float64) []string {
		var names []string
		for _, code := range slices.Sorted(maps.Keys(targets)) {
			if code != strategy.BenchmarkCode && exclude[code] == 0 {
				names = append(names, code+" "+ds.Instruments[code].Name)
			}
		}
		return names
	}
	all, added, dropped := stocks(mine, nil), stocks(mine, current), stocks(current, mine)
	text := fmt.Sprintf("%s（%d 檔裡有 %d 檔和現行版相同）", strings.Join(all, "、"), len(all), len(all)-len(added))
	if len(added) > 0 {
		text += "\n  只有新版買：" + strings.Join(added, "、")
	}
	if len(dropped) > 0 {
		text += "\n  只有現行版買：" + strings.Join(dropped, "、")
	}
	return text
}

func printComparison(out io.Writer, results []backtest.Result) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	first, last := results[0].Curve[0], results[0].Curve[len(results[0].Curve)-1]
	write("\n| %s ～ %s | 新版 | 現行版 | 0050 |\n|---|---|---|---|\n", first.Date, last.Date)
	row := func(label string, measured []backtest.Metrics, value func(backtest.Metrics) float64) {
		write("| %s |", label)
		for _, metrics := range measured {
			write(" %.1f%% |", value(metrics)*100)
		}
		write("\n")
	}
	growth := func(metrics backtest.Metrics) float64 { return metrics.CAGR }
	drawdown := func(metrics backtest.Metrics) float64 { return metrics.MaxDrawdown }
	whole, recent := make([]backtest.Metrics, len(results)), make([]backtest.Metrics, len(results))
	recentKnown := true
	for i, result := range results {
		whole[i] = backtest.Measure(result)
		part, known := backtest.LastYears(result, recentYears)
		recent[i], recentKnown = backtest.Measure(part), recentKnown && known
	}
	row("年化報酬", whole, growth)
	row("最大回撤", whole, drawdown)
	if recentKnown {
		row(fmt.Sprintf("最後 %d 年年化報酬", recentYears), recent, growth)
		row(fmt.Sprintf("最後 %d 年最大回撤", recentYears), recent, drawdown)
	}
	write("以下的年度對照與結論是新版的\n")
}

func describeState(state model.MarketState) string {
	pick := func(level model.Level, low, middle, high string) string {
		switch level {
		case model.Low:
			return low
		case model.High:
			return high
		}
		return middle
	}
	return strings.Join([]string{
		pick(state.Trend, "0050 低於 200 日均線", "0050 略高於 200 日均線", "0050 遠高於 200 日均線"),
		pick(state.Breadth, "多數股票走弱", "強弱股票各半", "多數股票走強"),
		pick(state.Leadership, "大型股領漲", "大小型股差不多", "中小型股領漲"),
		pick(state.Volatility, "大盤波動小", "大盤波動普通", "大盤波動大"),
	}, "、")
}
