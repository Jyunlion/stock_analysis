package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/backtest"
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
		{[]string{"backtest", "-trend-filter=maybe"}, `-trend-filter 的值 "maybe" 不正確`},
		{[]string{"backtest", "-from", "2024/01/01"}, "2024-01-31 這種格式"},
		{[]string{"benchmark", "-from", "2023-01-01", "-to", "2020-01-01"}, "請對調"},
		{[]string{"build", "-from", "2023/01/01"}, "2024-01-31 這種格式"},
		{[]string{"fetch", "today"}, `看不懂 "today"`},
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
	var out bytes.Buffer
	printVerdict(&out, mine, reference)
	for _, want := range []string{"0050 差）：過關", "4 個年度中有 2 個輸給 0050：2021、2022", "只看最後 3 年", "，未過關"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in\n%s", want, out.String())
		}
	}
}
