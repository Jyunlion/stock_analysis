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
	firstJudgementMonths = 12
	finalJudgementMonths = 24
	passedOutcome        = "符合全部條件，可以考慮採用。仍然不代表可以投入真錢"
	judgementPlan        = "會判斷一到兩次：依歷史推算，就算做法真的有效，一年就全部符合條件的機會也只有一半左右，所以第一年沒過會再看滿兩年"
	anchoredTitle        = "觀察中的做法：大公司照市值比重買，其餘平均買 30 檔（用新版模型選股，不是正式紀錄，請不要照著買）"
	anchoredMeaning      = "市值前 50 大裡占比超過 5% 的公司照比重持有，避免台積電這類大公司獨強時落後。整體漲跌幅度超過 0050 的 0.9 倍時，等比例少買"
	insuredLabel         = "有大空頭保險（0050 跌破 200 日均線，而且均線也在下降時，最多投入一半；沒投入的錢放美元短期公債 ETF，因為台股大跌時台幣多半也貶值）"
	insuredHistory       = "2005～2024 年分成五段，每段都贏 0050 而且回撤較小。但規則是看過這些資料才定的，成績偏樂觀；2025～2026 年刻意沒有看，要用新資料再檢驗"
	plainLabel           = "沒有保險，沒投入的錢留現金"
	plainHistory         = "同樣五段過四段，2005～2008 年最大回撤約 58%，比 0050 的 56% 差"
)

func anchoredLimits() backtest.Limits {
	return backtest.Limits{MaxPositions: 50, MaxWeight: 1, MaxETFWeight: 1}
}

func printAnchored(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config) ([]standing, error) {
	if newer == nil {
		return nil, nil
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n%s\n", anchoredTitle, anchoredMeaning)
	config.Limits, config.PreviewNext = anchoredLimits(), true
	insured, err := backtest.Run(ds, model.NewInsuredPortfolio(newer.ranker), config)
	if err != nil {
		return nil, err
	}
	today := market.NewView(ds, len(ds.Days)-1)
	write("%s\n%s\n%s\n", describeAnchored(ds, insured.Next), describeInsurance(model.ConfirmedTrendFilter().Multiplier(today)), judgementPlan)
	config.PreviewNext = false
	var standings []standing
	for _, variant := range []anchoredVariant{
		{"大公司照比重＋30 檔，有保險", insuredLabel, insuredHistory, func() backtest.Strategy { return model.NewInsuredPortfolio(newer.ranker) }},
		{"大公司照比重＋30 檔，沒有保險", plainLabel, plainHistory, func() backtest.Strategy { return model.NewAnchoredPortfolio(newer.ranker) }},
	} {
		write("【%s】%s\n", variant.label, variant.history)
		if len(insured.Curve) < 2 {
			continue
		}
		seen, err := variant.observe(ds, config)
		if err != nil {
			return nil, err
		}
		standings = append(standings, standing{variant.name, seen.mine})
		seen.printScores(out)
		write("%s\n", seen.judgement())
	}
	return standings, nil
}

type anchoredVariant struct {
	name, label, history string
	build                func() backtest.Strategy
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

func (o observation) judgement() string {
	start, today := o.mine.Curve[0].Date.Time(), o.mine.Curve[len(o.mine.Curve)-1].Date
	first := market.DateOf(start.AddDate(0, firstJudgementMonths, 0))
	final := market.DateOf(start.AddDate(0, finalJudgementMonths, 0))
	conditions := "條件：" + observationRule
	if today < first {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷，沒過再到 %s 判斷最後一次，結果會寫在這裡。條件已先定好，中途不改：%s", first, firstJudgementMonths, final, observationRule)
	}
	reasons := o.failuresOn(first)
	if len(reasons) == 0 {
		return fmt.Sprintf("%s 的判斷：%s\n%s", first, passedOutcome, conditions)
	}
	failed := "不符合，因為" + strings.Join(reasons, "、")
	if today < final {
		return fmt.Sprintf("%s 的判斷：%s。先不採用，到 %s 再判斷最後一次\n%s", first, failed, final, conditions)
	}
	if reasons = o.failuresOn(final); len(reasons) == 0 {
		return fmt.Sprintf("%s 的最後判斷：%s\n%s", final, passedOutcome, conditions)
	}
	return fmt.Sprintf("%s 的最後判斷：不符合，因為%s。不採用，停止觀察\n%s", final, strings.Join(reasons, "、"), conditions)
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
		fund = fmt.Sprintf("，美元短期公債 ETF（%s）約 %.0f%%", market.DollarFund, parked*100)
	}
	return fmt.Sprintf("有保險版的目標：大公司 %s，其餘 %d 檔各約 %.1f%%%s，留現金約 %.0f%%", strings.Join(giants, "、"), others, smallest*100, fund, max(0, 1-invested-parked)*100)
}

func describeInsurance(multiplier float64) string {
	if multiplier < 1 {
		return "大空頭保險現在有啟動：0050 跌破 200 日均線，而且均線也在下降，所以股票最多投入一半"
	}
	return "大空頭保險現在沒有啟動：要 0050 跌破 200 日均線、均線也在下降才啟動。正式模擬只看有沒有跌破，所以兩邊的投入比重可能不同"
}
