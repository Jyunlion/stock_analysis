package main

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

const (
	marketAwareMonths = 12
	marketAwareTitle  = "觀察中的做法，不要照著買：看得到市況的新版模型"
	marketAwareRule   = "選股能力要大於 0 而且高於現行版，報酬也要贏過現行版"
	realMoneyRule     = "兩版投入多少比重的規則相同，所以條件不看回撤。換版不代表可以投入真錢，那仍要報酬贏過 0050，而且最大回撤不比 0050 差"
	earlyWeeks        = 26
	failingWeeks      = 50
	statePicks        = 10
	noticeableShift   = 0.05
	shownTraits       = 3
	failingNotice     = "累計約一年仍小於 0，歷史上幾乎沒發生過，模型可能已經失效"
	marketAwareUsage  = "改用看得到市況的新版模型（" + defaultMarketAwareModels + "）"
)

type newerRun struct {
	version
	models *model.WalkForward
	ranker model.Ranker
	scored model.Ranker
	year   int
}

type frozenModel struct {
	models *model.WalkForward
	ranker model.Ranker
	year   int
}

func loadNewer(file string) (*frozenModel, error) {
	models, err := model.Load(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, unreadable("新版模型檔", "bin/stockbt train -market-aware", err)
	}
	ranker, year, err := models.Frozen()
	if err != nil {
		return nil, fmt.Errorf("新版模型檔沒有內容：%w", err)
	}
	return &frozenModel{models, model.Memoize(ranker), year}, nil
}

func (f *frozenModel) memoized() model.Ranker {
	if f == nil {
		return nil
	}
	return f.ranker
}

func runNewer(ds *market.Dataset, file string, config backtest.Config, record *decisionRecord, saved []savedDay) (*newerRun, error) {
	newer, err := loadNewer(file)
	if newer == nil || err != nil {
		return nil, err
	}
	config.PreviewNext = true
	result, err := backtest.Run(ds, record.follow(newerStrategy, model.NewPortfolio(newer.ranker)), config)
	if err != nil {
		return nil, err
	}
	scored := newArchivedRanker(saved, newerModel, newer.ranker)
	return &newerRun{version{result: result, skill: model.SelectionSkill(ds, scored, config.Start)}, newer.models, newer.ranker, scored, newer.year}, nil
}

func printMarketAware(out io.Writer, ds *market.Dataset, newer *newerRun, config backtest.Config, official version) error {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n%s\n", marketAwareTitle)
	if newer == nil {
		printSkill(out, official, nil)
		write("還沒有新版模型，這次不計算。執行 bin/stockbt train -market-aware 後，下次會從 %s 起補算\n", config.Start)
		return nil
	}
	current, mine := official.result, newer.result
	printSkill(out, official, &newer.version)
	today := market.NewView(ds, len(ds.Days)-1)
	write("目前市況：%s\n%s\n", describeState(newer.models.MarketState(today)), describeEffect(newer.models.StateEffect(today, newer.year, statePicks)))
	config.PreviewNext = false
	if len(mine.Curve) > 1 {
		baseline, err := runBenchmark(ds, config)
		if err != nil {
			return err
		}
		score, reference, base := backtest.Measure(mine), backtest.Measure(current), backtest.Measure(baseline)
		write("報酬：新版 %+.2f%%　現行版 %+.2f%%　0050 %+.2f%%\n", score.TotalReturn*100, reference.TotalReturn*100, base.TotalReturn*100)
		write("最大回撤：新版 %.2f%%　現行版 %.2f%%　0050 %.2f%%\n", score.MaxDrawdown*100, reference.MaxDrawdown*100, base.MaxDrawdown*100)
	}
	if mine.Next != nil {
		write("新版的目標持股：%s\n", compareTargets(ds, mine.Next, current.Next))
		write("市況只影響挑哪些股票，買多少的規則和現行版一樣\n")
	}
	write("%s\n%s\n", judgement(newer.version, official), realMoneyRule)
	return nil
}

type version struct {
	result backtest.Result
	skill  []model.SelectionWeek
}

func (v version) until(day market.Date) version {
	if end := slices.IndexFunc(v.result.Curve, func(point backtest.Point) bool { return point.Date > day }); end >= 0 {
		v.result.Curve = v.result.Curve[:end]
	}
	if end := slices.IndexFunc(v.skill, func(week model.SelectionWeek) bool { return week.Known > day }); end >= 0 {
		v.skill = v.skill[:end]
	}
	return v
}

func (v version) averageSkill() float64 {
	sum := 0.0
	for _, week := range v.skill {
		sum += week.Excess
	}
	return sum / float64(max(1, len(v.skill)))
}

func printSkill(out io.Writer, official version, newer *version) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("選股能力：每週前 %d 名在之後 %d 個交易日，平均比全部候選股票多賺多少\n", model.SelectionDepth, model.SelectionDays)
	if len(official.skill) == 0 {
		write("  還沒有結果，要等第一個換股日之後 %d 個交易日\n", model.SelectionDays+1)
		return
	}
	write("  累計 %d 週平均：現行版 %+.2f%%", len(official.skill), official.averageSkill()*100)
	if newer != nil {
		write("　新版 %+.2f%%", newer.averageSkill()*100)
	}
	write("（2012～2024 年是現行版 +0.95%%、新版 +1.4%%）\n")
	if len(official.skill) < earlyWeeks {
		write("  只累計 %d 週，正負多半是運氣，還不能判斷\n", len(official.skill))
	}
	if len(official.skill) >= failingWeeks {
		if official.averageSkill() < 0 {
			write("  注意：現行版%s\n", failingNotice)
		}
		if newer != nil && newer.averageSkill() < 0 {
			write("  注意：新版%s\n", failingNotice)
		}
	}
}

func judgement(newer, official version) string {
	day := market.DateOf(newer.result.Curve[0].Date.Time().AddDate(0, marketAwareMonths, 0))
	if newer.result.Curve[len(newer.result.Curve)-1].Date < day {
		return fmt.Sprintf("到 %s 滿 %d 個月後判斷一次要不要換成新版，條件中途不改：%s", day, marketAwareMonths, marketAwareRule)
	}
	newer, official = newer.until(day), official.until(day)
	var reasons []string
	if newer.averageSkill() <= 0 {
		reasons = append(reasons, "選股能力沒有大於 0")
	}
	if newer.averageSkill() <= official.averageSkill() {
		reasons = append(reasons, "選股能力沒有高於現行版")
	}
	if backtest.Measure(newer.result).TotalReturn <= backtest.Measure(official.result).TotalReturn {
		reasons = append(reasons, "報酬沒有贏過現行版")
	}
	outcome := "符合全部條件，可以換成新版"
	if len(reasons) > 0 {
		outcome = "不符合，因為" + strings.Join(reasons, "、") + "。維持現行版"
	}
	return fmt.Sprintf("%s 滿 %d 個月的判斷：%s\n條件：%s", day, marketAwareMonths, outcome, marketAwareRule)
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

var traitNames = map[string][2]string{
	"return_60":        {"近 3 個月漲較多", "近 3 個月漲較少或下跌"},
	"volatility_20":    {"波動較大", "波動較小"},
	"market_cap":       {"市值較大", "市值較小"},
	"turnover_rate_20": {"交易較熱絡", "交易較冷清"},
	"revenue_growth_3": {"營收成長較快", "營收成長較慢"},
	"revenue_to_price": {"股價相對營收較便宜", "股價相對營收較貴"},
	"foreign_flow_20":  {"外資買超較多", "外資買超較少或賣超"},
	"trust_flow_20":    {"投信買超較多", "投信買超較少或賣超"},
}

func describeEffect(effect model.StateEffect) string {
	shifts := slices.DeleteFunc(slices.Clone(effect.Preferences), func(p model.Preference) bool { return math.Abs(p.Shift) < noticeableShift })
	slices.SortStableFunc(shifts, func(a, b model.Preference) int { return cmp.Compare(math.Abs(b.Shift), math.Abs(a.Shift)) })
	var names []string
	for _, shift := range shifts[:min(shownTraits, len(shifts))] {
		name := traitNames[shift.Trait]
		if shift.Shift > 0 {
			names = append(names, name[0])
		} else {
			names = append(names, name[1])
		}
	}
	text := "市況的影響（新版自己比）：如果把市況當成普通，新版評分的前 " + fmt.Sprint(effect.Picks) + " 名"
	if effect.Changed == 0 {
		text += "還是一樣"
	} else {
		text += fmt.Sprintf("會有 %d 檔不同", effect.Changed)
	}
	if len(names) == 0 {
		return text + "，挑的股票類型差不多"
	}
	return text + "。目前市況讓它更常挑這類股票：" + strings.Join(names, "、")
}
