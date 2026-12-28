package main

import (
	"cmp"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	anchoredMonths  = 12
	anchoredTitle   = "觀察中的做法：大公司照市值比重買，其餘平均買 30 檔（用新版模型選股，還沒通過檢驗，不是正式紀錄，請不要照著買）"
	anchoredMeaning = "市值前 50 大裡占比超過 5% 的公司照比重持有，避免台積電這類大公司獨強時落後。整體漲跌幅度超過 0050 的 0.9 倍時，等比例少買、多留現金"
	anchoredHistory = "歷史上還沒通過的原因：2005～2008 年最大回撤約 58%，比 0050 的 56% 差。其他四段都贏 0050 而且回撤較小"
)

func anchoredLimits() backtest.Limits {
	return backtest.Limits{MaxPositions: 50, MaxWeight: 1, MaxETFWeight: 1}
}

func printAnchored(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config) error {
	if newer == nil {
		return nil
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n%s\n", anchoredTitle, anchoredMeaning)
	config.Limits, config.PreviewNext = anchoredLimits(), true
	mine, err := backtest.Run(ds, model.NewAnchoredPortfolio(newer.ranker), config)
	if err != nil {
		return err
	}
	if mine.Next != nil {
		write("%s\n", describeAnchored(ds, mine.Next))
	}
	if len(mine.Curve) > 1 {
		if err := judgeAnchored(out, ds, newer, mine, config); err != nil {
			return err
		}
	}
	write("%s\n", anchoredHistory)
	return nil
}

func judgeAnchored(out io.Writer, ds *market.Dataset, newer *newerRun, mine backtest.Result, config backtest.Config) error {
	config.PreviewNext = false
	costly := config
	costly.Costs = config.Costs.Times(doubleCosts)
	mineCostly, err := backtest.Run(ds, model.NewAnchoredPortfolio(newer.ranker), costly)
	if err != nil {
		return err
	}
	reference, err := runBenchmark(ds, config)
	if err != nil {
		return err
	}
	referenceCostly, err := runBenchmark(ds, costly)
	if err != nil {
		return err
	}
	seen := observation{mine, reference, mineCostly, referenceCostly}
	seen.printScores(out)
	_, err = fmt.Fprintln(out, seen.judgementAfterYear())
	return err
}

func (o observation) judgementAfterYear() string {
	day := market.DateOf(o.mine.Curve[0].Date.Time().AddDate(0, anchoredMonths, 0))
	if o.mine.Curve[len(o.mine.Curve)-1].Date < day {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷一次，結果會寫在這裡。條件已先定好，中途不改：%s。不符合就停止觀察", day, anchoredMonths, observationRule)
	}
	return o.outcomeOn(day)
}

func describeAnchored(ds *market.Dataset, targets map[string]float64) string {
	weights := slices.Sorted(maps.Values(targets))
	if len(weights) == 0 {
		return "目前沒有可以買的股票"
	}
	smallest, invested := weights[0], 0.0
	for _, weight := range weights {
		invested += weight
	}
	var giants []string
	for _, code := range slices.SortedFunc(maps.Keys(targets), func(a, b string) int {
		return cmp.Or(cmp.Compare(targets[b], targets[a]), cmp.Compare(a, b))
	}) {
		if targets[code] > smallest*(1+1e-9) {
			giants = append(giants, fmt.Sprintf("%s %s %.0f%%", code, ds.Instruments[code].Name, targets[code]*100))
		}
	}
	others := len(targets) - len(giants)
	if len(giants) == 0 {
		giants = []string{"沒有"}
	}
	return fmt.Sprintf("目標：大公司 %s，其餘 %d 檔各 %.1f%%，留現金 %.0f%%", strings.Join(giants, "、"), others, smallest*100, max(0, 1-invested)*100)
}
