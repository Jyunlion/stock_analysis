package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func TestSealedPeriodNeedsExplicitUnseal(t *testing.T) {
	if checkSeal(20250101, false) == nil {
		t.Fatal("sealed period opened by accident")
	}
	if checkSeal(20241231, false) != nil || checkSeal(20261223, true) != nil {
		t.Fatal("allowed period rejected")
	}
}

func TestTrainRefusesSealedTrainingData(t *testing.T) {
	if err := train([]string{"-data", "missing.gob", "-to-year", "2026"}); err == nil || !strings.Contains(err.Error(), "封存") {
		t.Fatalf("training on sealed data was not refused: %v", err)
	}
	if err := train([]string{"-data", "missing.gob", "-to-year", "2025"}); err == nil || strings.Contains(err.Error(), "封存") {
		t.Fatalf("a 2025 model only needs data before 2025: %v", err)
	}
}

func TestPaperTradingRefusesSealedHistory(t *testing.T) {
	if err := paper([]string{"-data", "missing.gob", "-from", "2025-01-02"}); err == nil || !strings.Contains(err.Error(), "不能用過去的日期") {
		t.Fatalf("paper trading replayed sealed history: %v", err)
	}
}

func TestCommonMistakesAreExplained(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{[]string{"backtest", "2022-01-01"}, `看不懂 "2022-01-01"`},
		{[]string{"backtest", "-trend-filter", "false"}, "開關要寫成"},
		{[]string{"backtest", "-form", "2022-01-01"}, "沒有 -form 這個參數"},
		{[]string{"backtest", "-from"}, "-from 後面少了值"},
		{[]string{"backtest", "-exposure", "abc"}, `-exposure 的值 "abc" 不正確`},
		{[]string{"backtest", "-tranches", "9"}, "分批數必須介於 1 與 5"},
		{[]string{"backtest", "-industry-cap", "-1"}, "同一產業的檔數不能是負數"},
		{[]string{"backtest", "-trend-filter=maybe"}, `-trend-filter 的值 "maybe" 不正確`},
		{[]string{"backtest", "-from", "2024/01/01"}, "2024-01-31 這種格式"},
		{[]string{"benchmark", "-from", "2023-01-01", "-to", "2020-01-01"}, "請改 -from 或 -to"},
		{[]string{"backtest", "-from", "2025-01-01"}, "2025-01-01 起的資料封存中"},
		{[]string{"build", "-from", "2023/01/01"}, "2024-01-31 這種格式"},
		{[]string{"fetch", "today"}, `看不懂 "today"`},
		{[]string{"fetch", "-cooldown", "-1m"}, "不能是負數"},
		{[]string{"compare"}, "請用 -models 指定"},
		{[]string{"compare", "-base", "a.gob,b.gob", "-models", "c.gob"}, "兩邊要一樣多"},
		{[]string{"compare", "-models", "c.gob", "-to", "2025-01-02"}, "封存"},
	}
	for _, c := range cases {
		if err := run(context.Background(), c.args); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: got %v, want %q", c.args, err, c.want)
		}
	}
}

func TestVerdictNamesLosingYearsAndRecentResult(t *testing.T) {
	mine := backtest.Result{InitialCash: 100, Curve: []backtest.Point{{Date: 20200102, Equity: 100}, {Date: 20201231, Equity: 200}, {Date: 20211231, Equity: 200}, {Date: 20221230, Equity: 202}, {Date: 20231231, Equity: 204}}}
	reference := backtest.Result{InitialCash: 100, Curve: []backtest.Point{{Date: 20200102, Equity: 100}, {Date: 20201231, Equity: 90}, {Date: 20211231, Equity: 95}, {Date: 20221230, Equity: 100}, {Date: 20231231, Equity: 100.5}}}
	mine.Curve, reference.Curve = daily(mine.Curve), daily(reference.Curve)
	var out bytes.Buffer
	printVerdict(&out, mine, reference)
	for _, want := range []string{"0050 差）：過關", "結論：整段期間過關，但最後 3 年沒有", "4 個年度中有 2 個輸給 0050：2021、2022", "只看最後 3 年", "，未過關"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
}

func daily(marks []backtest.Point) []backtest.Point {
	points := []backtest.Point{marks[0]}
	for i, mark := range marks[1:] {
		for day := marks[i].Date.Time().AddDate(0, 0, 1); market.DateOf(day) < mark.Date; day = day.AddDate(0, 0, 1) {
			points = append(points, backtest.Point{Date: market.DateOf(day), Equity: marks[i].Equity})
		}
		points = append(points, mark)
	}
	return points
}

func TestConclusionSaysWhichRuleFailed(t *testing.T) {
	better := backtest.Metrics{TotalReturn: 0.5, MaxDrawdown: 0.2}
	reference := backtest.Metrics{TotalReturn: 0.3, MaxDrawdown: 0.1}
	if got := conclusion(shortfalls(better, reference), true, true); got != "未過關，因為最大回撤比 0050 差" {
		t.Error(got)
	}
	if got := conclusion(shortfalls(backtest.Metrics{MaxDrawdown: 0.3}, reference), true, true); got != "未過關，因為報酬沒有贏過 0050，最大回撤比 0050 差" {
		t.Error(got)
	}
	if got := conclusion("", true, true); got != "整段期間與最後 3 年都過關，但挑選策略時看過這些年份，不能只憑這個投入真錢" {
		t.Error(got)
	}
	if got := conclusion("", false, false); !strings.Contains(got, "看不出是否穩定") {
		t.Error(got)
	}
}

func TestVerdictWarnsAboutNarrowAndVolatileWins(t *testing.T) {
	curve := func(up, down float64) backtest.Result {
		result, equity := backtest.Result{InitialCash: 100}, 100.0
		for i := range 400 {
			if i%2 == 0 {
				equity *= up
			} else {
				equity *= down
			}
			result.Curve = append(result.Curve, backtest.Point{Date: market.DateOf(market.Date(20230102).Time().AddDate(0, 0, i)), Equity: equity})
		}
		return result
	}
	var out bytes.Buffer
	printVerdict(&out, curve(1.02, 0.98078), curve(1.01, 0.99042))
	requireAll(t, out.String(), "只贏不到 1 個百分點", "低於 0050 的", "這次從 2023-01-02 才開始買進")
}

func TestStartingCashMustBeEnoughToTrade(t *testing.T) {
	for _, cash := range []string{"0", "-5", "NaN", "+Inf", "9999"} {
		if err := run(context.Background(), []string{"backtest", "-cash=" + cash}); err == nil || !strings.Contains(err.Error(), "起始資金至少要 10000 元") {
			t.Errorf("cash %s: %v", cash, err)
		}
	}
}

func TestCashAcceptsCommonWaysToWriteMoney(t *testing.T) {
	for text, want := range map[string]amount{"300000": 300_000, "300,000": 300_000, "30萬": 300_000, "1.5萬": 15_000} {
		var got amount
		if err := got.Set(text); err != nil || got != want {
			t.Errorf("%s: got %v %v", text, got, err)
		}
	}
	err := run(t.Context(), []string{"backtest", "-cash", "三十萬"})
	if err == nil || !strings.Contains(err.Error(), "300000 或 30萬") {
		t.Errorf("no example of the format: %v", err)
	}
}

func TestOddLotCostMustBeARealisticFraction(t *testing.T) {
	for _, cost := range []string{"-0.1", "0.2", "NaN"} {
		if err := run(context.Background(), []string{"backtest", "-odd-lot-cost=" + cost}); err == nil || !strings.Contains(err.Error(), "零股價差必須介於 0 與 0.1") {
			t.Errorf("odd lot cost %s: %v", cost, err)
		}
	}
}

func TestShortBacktestGivesNoVerdict(t *testing.T) {
	short := backtest.Result{InitialCash: 100, Curve: []backtest.Point{{Date: 20241230, Equity: 100}, {Date: 20241231, Equity: 102}}}
	var out bytes.Buffer
	printVerdict(&out, short, short)
	if text := out.String(); strings.Contains(text, "：過關") || strings.Contains(text, "年化") || !strings.Contains(text, "不判定是否過關") {
		t.Fatal(text)
	}
}

func TestMissingFileExplainsWhereToLook(t *testing.T) {
	folder := t.TempDir()
	t.Chdir(folder)
	err := run(context.Background(), []string{"backtest"})
	if err == nil || !strings.Contains(err.Error(), folder) || !strings.Contains(err.Error(), "切換到專案資料夾") {
		t.Fatal(err)
	}
}

func TestPlannedOrdersSellFirstAndSkipSmallChanges(t *testing.T) {
	stock := func(price float64) *market.Instrument {
		return &market.Instrument{Name: "名稱", Bars: []market.Bar{{Open: price, Close: price}, {}}}
	}
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"1111": stock(100), "2222": stock(50), "3333": stock(30), "4444": stock(20)}}
	result := backtest.Result{
		Cash:     70_000,
		Holdings: []backtest.Holding{{Code: "2222", Units: 200, Price: 50}, {Code: "3333", Units: 300, Price: 30}, {Code: "4444", Units: 550, Price: 20}},
		Next:     map[string]float64{"1111": 0.5, "3333": 0.095, "4444": 0.05},
	}
	want := []order{{"2222", -200, 50}, {"4444", -300, 20}, {"1111", 500, 100}}
	if got := plannedOrders(ds, result, backtest.Config{MinTradeRate: minTradeRate}); !slices.Equal(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
	var out bytes.Buffer
	printOrders(&out, ds, want, 60)
	if text := out.String(); !strings.Contains(text, "賣出 2222 名稱　約 200 股") || !strings.Contains(text, "買進 1111 名稱　約 500 股　參考價 100.00　約 50000 元") {
		t.Fatalf("orders:\n%s", text)
	}
	out.Reset()
	printOrders(&out, ds, nil, 60)
	if !strings.Contains(out.String(), "不用買賣：持有的股票都還在模型的前 60 名內") {
		t.Fatalf("empty orders:\n%s", out.String())
	}
}

func TestDataIsCompleteOnlyAfterTheEvening(t *testing.T) {
	for clock, want := range map[string]market.Date{
		"2026-12-28T11:59:00Z": 20261227,
		"2026-12-28T12:00:00Z": 20261228,
		"2026-12-28T17:00:00Z": 20261228,
	} {
		now, err := time.Parse(time.RFC3339, clock)
		if err != nil {
			t.Fatal(err)
		}
		if got := latestCompleteDay(now); got != want {
			t.Errorf("%s: got %s want %s", clock, got, want)
		}
	}
}

func TestEveryFeatureGroupHasALabel(t *testing.T) {
	for _, group := range model.FeatureGroups() {
		if groupLabels[group] == "" {
			t.Errorf("%s has no label", group)
		}
	}
}

func TestBackupReportNeedsAlmostEveryStockUpToDate(t *testing.T) {
	if err := requireComplete(5, 100); err != nil {
		t.Fatal(err)
	}
	if err := requireComplete(6, 100); err == nil || !strings.Contains(err.Error(), "100 檔裡有 6 檔") {
		t.Fatalf("got %v", err)
	}
}

func TestIncompleteExchangeDataGivesNoOrders(t *testing.T) {
	err := explainIncomplete(fmt.Errorf("fetch flow/20261228: %w", source.ErrIncomplete))
	if !errors.Is(err, source.ErrIncomplete) || !strings.Contains(err.Error(), "不列買賣清單") {
		t.Fatalf("got %v", err)
	}
	if other := errors.New("disk full"); explainIncomplete(other) != other {
		t.Fatal("unrelated errors must stay unchanged")
	}
}

func TestTrainingOnSealedYearsNeedsAnExplicitFlag(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "none.gob")
	if err := train([]string{"-data", missing, "-to-year", "2026"}); err == nil || !strings.Contains(err.Error(), "封存") {
		t.Fatalf("got %v", err)
	}
	if err := train([]string{"-data", missing, "-to-year", "2026", "-unseal"}); err == nil || strings.Contains(err.Error(), "封存") {
		t.Fatalf("got %v", err)
	}
}

func TestSkillComparisonOnlyCallsClearGaps(t *testing.T) {
	cases := []struct {
		gap  skillGap
		want string
	}{
		{skillGap{mean: 0.1, t: 2.1, weeks: 300}, "明顯變準"},
		{skillGap{mean: -0.1, t: -2.1, weeks: 300}, "明顯變差"},
		{skillGap{mean: 0.3, t: 1.9, weeks: 300}, "分不出差別"},
		{skillGap{mean: 3, t: 9, weeks: 4}, "資料太少，無法判斷"},
		{skillGap{}, "資料太少，無法判斷"},
	}
	for _, c := range cases {
		if got := describeGap(c.gap); got != c.want {
			t.Errorf("%+v: got %s want %s", c.gap, got, c.want)
		}
	}
	if empty := (skillGap{}).String(); empty != "沒有股票" {
		t.Errorf("an empty range shows %q", empty)
	}
}

func TestSkillRowsAverageTheBatchesAndSplitTheYears(t *testing.T) {
	week := func(day market.Date, usual float64) model.RankingWeek {
		return model.RankingWeek{Decided: day, Usual: usual, HasUsual: true}
	}
	rows := skillRows([][]model.RankingWeek{
		{week(20201225, 0.01), week(20210108, 0.03)},
		{week(20201225, 0.03), week(20210108, 0.05)},
	})
	want := []struct {
		name string
		mean float64
	}{{"全部", 3}, {"第 1 批種子", 2}, {"第 2 批種子", 4}, {"2020 年", 2}, {"2021 年", 4}}
	if len(rows) != len(want) {
		t.Fatalf("rows %+v", rows)
	}
	for i, row := range rows {
		if row.name != want[i].name || math.Abs(row.usual.mean-want[i].mean) > 1e-9 || row.quiet.weeks != 0 {
			t.Errorf("row %+v want %+v", row, want[i])
		}
	}
}
