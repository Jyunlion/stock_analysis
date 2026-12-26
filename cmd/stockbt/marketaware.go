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
	if len(mine.Curve) > 1 {
		config.PreviewNext = false
		baseline, err := runBenchmark(ds, config)
		if err != nil {
			return err
		}
		score, official, base := backtest.Measure(mine), backtest.Measure(current), backtest.Measure(baseline)
		write("報酬：新版 %+.2f%%　現行版 %+.2f%%　0050 %+.2f%%\n", score.TotalReturn*100, official.TotalReturn*100, base.TotalReturn*100)
		write("最大回撤：新版 %.2f%%　現行版 %.2f%%　0050 %.2f%%\n", score.MaxDrawdown*100, official.MaxDrawdown*100, base.MaxDrawdown*100)
	}
	if mine.Next != nil {
		write("新版的目標持股：%s\n", compareTargets(ds, mine.Next, current.Next))
	}
	judged := market.DateOf(mine.Curve[0].Date.Time().AddDate(0, marketAwareMonths, 0))
	write("到 %s 滿 %d 個月後，才判斷要不要換成新版\n", judged, marketAwareMonths)
	return nil
}

func compareTargets(ds *market.Dataset, mine, current map[string]float64) string {
	var names []string
	shared := 0
	for _, code := range slices.Sorted(maps.Keys(mine)) {
		if code == strategy.BenchmarkCode {
			continue
		}
		names = append(names, code+" "+ds.Instruments[code].Name)
		if current[code] > 0 {
			shared++
		}
	}
	return fmt.Sprintf("%s（%d 檔裡有 %d 檔和現行版相同）", strings.Join(names, "、"), len(names), shared)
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
