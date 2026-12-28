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
	anchoredTitle   = "觀察中的做法：大公司照市值比重買，其餘平均買 30 檔（用新版模型選股，不是正式紀錄，請不要照著買）"
	anchoredMeaning = "市值前 50 大裡占比超過 5% 的公司照比重持有，避免台積電這類大公司獨強時落後。整體漲跌幅度超過 0050 的 0.9 倍時，等比例少買"
	insuredLabel    = "有大空頭保險（0050 跌破 200 日均線，而且均線也在下降時，最多投入一半；沒投入的錢放美元短期公債 ETF）"
	insuredHistory  = "歷史五段都贏 0050 而且回撤較小，但規則是看過這些資料才定的，要用新資料再檢驗"
	plainLabel      = "沒有保險，沒投入的錢留現金"
	plainHistory    = "歷史五段過四段，2005～2008 年最大回撤約 58%，比 0050 的 56% 差"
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
	insured, err := backtest.Run(ds, model.NewInsuredPortfolio(newer.ranker), config)
	if err != nil {
		return err
	}
	write("%s\n", describeAnchored(ds, insured.Next))
	config.PreviewNext = false
	for _, variant := range []anchoredVariant{
		{insuredLabel, insuredHistory, func() backtest.Strategy { return model.NewInsuredPortfolio(newer.ranker) }},
		{plainLabel, plainHistory, func() backtest.Strategy { return model.NewAnchoredPortfolio(newer.ranker) }},
	} {
		write("【%s】%s\n", variant.label, variant.history)
		if len(insured.Curve) < 2 {
			continue
		}
		seen, err := variant.observe(ds, config)
		if err != nil {
			return err
		}
		seen.printScores(out)
		write("%s\n", seen.judgementAfterYear())
	}
	return nil
}

type anchoredVariant struct {
	label, history string
	build          func() backtest.Strategy
}

func (v anchoredVariant) observe(ds *market.Dataset, config backtest.Config) (observation, error) {
	costly := config
	costly.Costs = config.Costs.Times(doubleCosts)
	mine, err := backtest.Run(ds, v.build(), config)
	if err != nil {
		return observation{}, err
	}
	mineCostly, err := backtest.Run(ds, v.build(), costly)
	if err != nil {
		return observation{}, err
	}
	reference, err := runBenchmark(ds, config)
	if err != nil {
		return observation{}, err
	}
	referenceCostly, err := runBenchmark(ds, costly)
	return observation{mine, reference, mineCostly, referenceCostly}, err
}

func (o observation) judgementAfterYear() string {
	day := market.DateOf(o.mine.Curve[0].Date.Time().AddDate(0, anchoredMonths, 0))
	if o.mine.Curve[len(o.mine.Curve)-1].Date < day {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷一次，結果會寫在這裡。條件已先定好，中途不改：%s。不符合就停止觀察", day, anchoredMonths, observationRule)
	}
	return o.outcomeOn(day)
}

func describeAnchored(ds *market.Dataset, targets map[string]float64) string {
	parked := targets[market.DollarFund]
	targets = maps.Clone(targets)
	delete(targets, market.DollarFund)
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
	fund := ""
	if parked > 0 {
		fund = fmt.Sprintf("，美元短期公債 ETF（%s）%.0f%%", market.DollarFund, parked*100)
	}
	return fmt.Sprintf("目標：大公司 %s，其餘 %d 檔各 %.1f%%%s，留現金 %.0f%%", strings.Join(giants, "、"), others, smallest*100, fund, max(0, 1-invested-parked)*100)
}
