package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	doubleCosts = 2

	observationRule = "扣掉成本後贏過 0050、最大回撤不比 0050 差、成本加倍後仍贏過 0050"
)

type observation struct{ mine, reference, mineCostly, referenceCostly backtest.Result }

func (o observation) printScores(out io.Writer) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	score, base := backtest.Measure(o.mine), backtest.Measure(o.reference)
	write("報酬：%+.2f%%　0050 同期：%+.2f%%\n", score.TotalReturn*100, base.TotalReturn*100)
	write("最大回撤：%.2f%%　0050 同期：%.2f%%\n", score.MaxDrawdown*100, base.MaxDrawdown*100)
	write("兩邊成本都加倍時的報酬：%+.2f%%　0050 同期：%+.2f%%\n", backtest.Measure(o.mineCostly).TotalReturn*100, backtest.Measure(o.referenceCostly).TotalReturn*100)
}

func (o observation) outcomeOn(day market.Date) string {
	mine, reference := measureUntil(o.mine, day), measureUntil(o.reference, day)
	var reasons []string
	if mine.TotalReturn <= reference.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過 0050")
	}
	if mine.MaxDrawdown > reference.MaxDrawdown {
		reasons = append(reasons, "最大回撤比 0050 差")
	}
	if measureUntil(o.mineCostly, day).TotalReturn <= measureUntil(o.referenceCostly, day).TotalReturn {
		reasons = append(reasons, "成本加倍後沒有贏過 0050")
	}
	outcome := "符合全部條件，可以考慮採用。仍然不代表可以投入真錢"
	if len(reasons) > 0 {
		outcome = "不符合，因為" + strings.Join(reasons, "、") + "。不採用，停止觀察"
	}
	return fmt.Sprintf("%s 的判斷：%s\n條件：%s", day, outcome, observationRule)
}

func measureUntil(result backtest.Result, day market.Date) backtest.Metrics {
	return backtest.Measure(version{result: result}.until(day).result)
}
