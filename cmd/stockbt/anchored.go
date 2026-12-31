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
	firstJudgementMonths             = 12
	finalJudgementMonths             = 24
	passedOutcome                    = "符合全部條件，可以考慮採用，但不代表可以投入真錢"
	judgementPlan                    = "第一年沒過會再看滿兩年，因為做法就算真的有效，一年就全部符合條件的機會也只有一半左右"
	anchoredTitle                    = "觀察中的做法，不要照著買：大公司照市值比重買，其餘平均買 30 檔（用新版模型選股）"
	anchoredMeaning                  = "市值前 50 大裡占比超過 5% 的公司照比重持有，避免台積電這類大公司獨強時落後。整體漲跌幅度超過 0050 的 0.9 倍時，等比例少買"
	candidateFrom        market.Date = 20261231
	candidateName                    = "主要候選：大公司照比重＋30 檔，有保險"
	candidateMeaning                 = "只有這個版本會判斷要不要採用。最多投入一半的大空頭保險會讓每一檔都跟著減碼，沒投入的錢放美元短期公債 ETF，因為台股大跌時台幣多半也貶值"
	candidateRule                    = observationRule + "、贏過同曝險的 0050、新版的選股能力大於 0"
	insuredName                      = "原本的有保險版"
	plainName                        = "原本的沒有保險版"
	originalsNote                    = "原本的兩個版本只供對照，不再判斷要不要採用。它們的買賣差額不到總資產 1% 就不調整，所以減碼會不完整"
	insuredHistory                   = "2005～2024 年分成五段，每段都贏 0050 而且回撤較小。但規則是看過這些資料才定的，偏樂觀；2025～2026 年刻意沒有看"
	plainHistory                     = "同樣五段過四段，2005～2008 年最大回撤約 58%，比 0050 的 56% 差"
)

func anchoredLimits() backtest.Limits {
	return backtest.Limits{MaxPositions: 50, MaxWeight: 1, MaxETFWeight: 1}
}

func candidateConfig(config backtest.Config) backtest.Config {
	config.Start, config.Limits, config.TrackTargets = candidateFrom, anchoredLimits(), true
	return config
}

func printAnchored(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config, record *decisionRecord) (candidate, originals []standing, err error) {
	if newer == nil {
		return nil, nil, nil
	}
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n%s\n", anchoredTitle, anchoredMeaning)
	candidate, err = printCandidate(out, ds, newer, config, record)
	if err != nil {
		return nil, nil, err
	}
	config.Limits, config.PreviewNext = anchoredLimits(), false
	if len(newer.result.Curve) < 2 {
		return candidate, nil, nil
	}
	write("%s\n", originalsNote)
	for _, variant := range []anchoredVariant{
		{insuredStrategy, insuredName, insuredHistory, func() backtest.Strategy { return model.NewInsuredPortfolio(newer.ranker) }},
		{plainStrategy, plainName, plainHistory, func() backtest.Strategy { return model.NewAnchoredPortfolio(newer.ranker) }},
	} {
		seen, err := variant.observe(ds, config, record)
		if err != nil {
			return nil, nil, err
		}
		write("【%s】%s\n", variant.label, variant.history)
		seen.printScores(out)
		originals = append(originals, standing{variant.label, seen.mine})
	}
	return candidate, originals, nil
}

func printCandidate(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config, record *decisionRecord) ([]standing, error) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("【%s】%s\n", candidateName, candidateMeaning)
	latest := ds.Days[len(ds.Days)-1]
	if latest < candidateFrom {
		write("從 %s 收盤後的決策開始計算\n", candidateFrom)
		return nil, nil
	}
	config = candidateConfig(config)
	config.PreviewNext = true
	build := func() backtest.Strategy { return model.NewInsuredPortfolio(newer.ranker) }
	planned, err := backtest.Run(ds, record.follow(candidateStrategy, build()), config)
	if err != nil {
		return nil, err
	}
	insurance := model.ConfirmedTrendFilter()
	write("%s\n%s\n", describeAnchored(ds, planned.Next), describeInsurance(insurance.Multiplier(market.NewView(ds, len(ds.Days)-1))))
	if len(planned.Curve) < 2 {
		write("%s\n", judgeTwice(planned, candidateRule, nil))
		return nil, nil
	}
	config.PreviewNext = false
	seen, err := anchoredVariant{candidateStrategy, candidateName, "", build}.observe(ds, config, record)
	if err != nil {
		return nil, err
	}
	matched, err := backtest.Run(ds, model.ExposureMatched{Leader: record.follow(candidateStrategy, build())}, config)
	if err != nil {
		return nil, err
	}
	trial := candidateTrial{seen, matched, model.SelectionSkill(ds, newer.scored, candidateFrom)}
	seen.printScores(out)
	write("同曝險 0050（把股票全部換成等額的 0050）的報酬：%+.2f%%\n", backtest.Measure(matched).TotalReturn*100)
	write("%s\n%s\n%s\n", describeInsuredDays(ds, planned.Curve, insurance), judgementPlan, judgeTwice(seen.mine, candidateRule, trial.failuresOn))
	return []standing{{candidateName, seen.mine}, {"0050", seen.reference}}, nil
}

func describeInsuredDays(ds *market.Dataset, curve []backtest.Point, insurance model.ExposureFilter) string {
	days := 0
	for _, point := range curve {
		if insurance.Multiplier(market.NewView(ds, ds.IndexOnOrAfter(point.Date))) < 1 {
			days++
		}
	}
	if days == 0 {
		return "保險到現在沒有啟動過，所以還沒有經過新資料檢驗"
	}
	return fmt.Sprintf("保險到現在啟動過 %d 個交易日", days)
}

type candidateTrial struct {
	observation
	matched backtest.Result
	skill   []model.SelectionWeek
}

func (c candidateTrial) failuresOn(day market.Date) []string {
	reasons := c.observation.failuresOn(day)
	if measureUntil(c.mine, day).TotalReturn <= measureUntil(c.matched, day).TotalReturn {
		reasons = append(reasons, "沒有贏過同曝險的 0050")
	}
	if (version{skill: c.skill}).until(day).averageSkill() <= 0 {
		reasons = append(reasons, "新版的選股能力沒有大於 0")
	}
	return reasons
}

type anchoredVariant struct {
	key, label, history string
	build               func() backtest.Strategy
}

func (v anchoredVariant) observe(ds *market.Dataset, config backtest.Config, record *decisionRecord) (observation, error) {
	costly := config
	costly.Costs = config.Costs.Times(doubleCosts)
	mine, err := backtest.Run(ds, record.follow(v.key, v.build()), config)
	if err != nil {
		return observation{}, err
	}
	mineCostly, err := backtest.Run(ds, record.follow(v.key, v.build()), costly)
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

func judgeTwice(mine backtest.Result, rule string, failuresOn func(market.Date) []string) string {
	start, today := mine.Curve[0].Date.Time(), mine.Curve[len(mine.Curve)-1].Date
	first := market.DateOf(start.AddDate(0, firstJudgementMonths, 0))
	final := market.DateOf(start.AddDate(0, finalJudgementMonths, 0))
	conditions := "條件：" + rule
	if today < first {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷，沒過再到 %s 判斷最後一次，條件中途不改：%s", first, firstJudgementMonths, final, rule)
	}
	reasons := failuresOn(first)
	if len(reasons) == 0 {
		return fmt.Sprintf("%s 的判斷：%s\n%s", first, passedOutcome, conditions)
	}
	failed := "不符合，因為" + strings.Join(reasons, "、")
	if today < final {
		return fmt.Sprintf("%s 的判斷：%s。先不採用，到 %s 再判斷最後一次\n%s", first, failed, final, conditions)
	}
	if reasons = failuresOn(final); len(reasons) == 0 {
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
	return fmt.Sprintf("目標：大公司 %s，其餘 %d 檔各約 %.1f%%%s，留現金約 %.0f%%", strings.Join(giants, "、"), others, smallest*100, fund, max(0, 1-invested-parked)*100)
}

func describeInsurance(multiplier float64) string {
	if multiplier < 1 {
		return "大空頭保險現在有啟動：0050 跌破 200 日均線，均線也在下降，所以股票最多投入一半"
	}
	return "大空頭保險現在沒有啟動：要 0050 跌破 200 日均線、均線也在下降才啟動。正式模擬只看有沒有跌破，所以投入比重可能不同"
}
