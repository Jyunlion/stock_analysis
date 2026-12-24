package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
)

const recentYears = 3

func verdictOf(strategy, benchmark backtest.Metrics) string {
	if backtest.Passes(strategy, benchmark) {
		return "過關"
	}
	return "未過關"
}

func printVerdict(out io.Writer, result, baseline backtest.Result) {
	mine, reference := backtest.Measure(result), backtest.Measure(baseline)
	years, referenceYears := backtest.Yearly(result), backtest.Yearly(baseline)
	var lost []string
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n| 年度 | 策略 | 0050 | 差距 |\n|---|---|---|---|\n")
	for i, year := range years {
		gap := year.Return - referenceYears[i].Return
		write("| %d | %+.1f%% | %+.1f%% | %+.1f |\n", year.Year, year.Return*100, referenceYears[i].Return*100, gap*100)
		if gap < 0 {
			lost = append(lost, fmt.Sprint(year.Year))
		}
	}
	write("\n過關標準（報酬贏過 0050，且最大回撤不比 0050 差）：%s\n", verdictOf(mine, reference))
	write("- 年化報酬比 0050 %s，最大回撤 %.1f%%，0050 是 %.1f%%\n", difference(mine.CAGR-reference.CAGR), mine.MaxDrawdown*100, reference.MaxDrawdown*100)
	if len(lost) > 0 {
		write("- %d 個年度中有 %d 個輸給 0050：%s\n", len(years), len(lost), strings.Join(lost, "、"))
	}
	if recent, ok := backtest.LastYears(result, recentYears); ok {
		recentReference, _ := backtest.LastYears(baseline, recentYears)
		a, b := backtest.Measure(recent), backtest.Measure(recentReference)
		write("- 只看最後 %d 年：年化 %.1f%%，0050 是 %.1f%%，%s\n", recentYears, a.CAGR*100, b.CAGR*100, verdictOf(a, b))
	}
	oneYear, known := backtest.OddsOfBeating(result, baseline, 1)
	if known {
		threeYears, _ := backtest.OddsOfBeating(result, baseline, 3)
		write("- 如果未來和這段期間相似，持有 1 年贏過 0050 的機率約 %.0f%%，持有 3 年約 %.0f%%\n", oneYear*100, threeYears*100)
	}
	write("- 交易成本平均每年吃掉資產的 %.1f%%，上面的報酬已經扣除\n", mine.CostRate*100)
}

func difference(gap float64) string {
	if gap < 0 {
		return fmt.Sprintf("少 %.1f 個百分點", -gap*100)
	}
	return fmt.Sprintf("多 %.1f 個百分點", gap*100)
}
