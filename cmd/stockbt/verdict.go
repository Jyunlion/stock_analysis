package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	recentYears     = 3
	minVerdictSpan  = 200
	narrowMargin    = 0.01
	shortSpanNotice = "期間不到 200 個交易日，運氣成分太大，不判定是否過關"
	unseenOutcome   = "重要：挑選策略時沒看過的兩段期間，這個模型都沒有過關，所以不建議投入真錢\n" +
		"- 2009-01～2012-04：年化 12.6%，0050 是 16.7%；最大回撤 29.6%，0050 是 23.0%\n" +
		"- 2025-01～2026-12：年化 23.2%，0050 是 38.2%；最大回撤 45.9%，0050 是 27.5%"
	marketAwareOutcome = "重要：新版模型只在歷史資料上過關，還沒有用新資料驗證，所以不建議投入真錢\n" +
		"- 2009-01～2012-04：過關，年化約 26.3%，0050 是 16.7%；最大回撤約 22.7%，0050 是 23.0%，只差一點（換股日錯開 5 種的平均）\n" +
		"- 2022～2024 年沒看過的上櫃股票：沒過關，年化 8.3%，0050 是 13.6%（只當旁證，實際只買上市股票）\n" +
		"- 2025 年以後：刻意不看。看過再調整就不能當檢驗，所以改用 2026-12-28 起的每週報告判斷"
)

func unseenNote(models *model.WalkForward) string {
	if models.SeesMarket() {
		return marketAwareOutcome
	}
	return unseenOutcome
}

func tooShort(result backtest.Result) bool { return len(result.Curve) < minVerdictSpan }

func shortfalls(strategy, benchmark backtest.Metrics) string {
	var reasons []string
	if strategy.TotalReturn <= benchmark.TotalReturn {
		reasons = append(reasons, "報酬沒有贏過 0050")
	}
	if strategy.MaxDrawdown > benchmark.MaxDrawdown {
		reasons = append(reasons, "最大回撤比 0050 差")
	}
	return strings.Join(reasons, "，")
}

func conclusion(whole string, recentPassed, recentKnown bool) string {
	switch {
	case whole != "":
		return "未過關，因為" + whole
	case recentKnown && !recentPassed:
		return fmt.Sprintf("整段期間過關，但最後 %d 年沒有，優勢可能已經消失，不建議據此投入真錢", recentYears)
	case recentKnown:
		return fmt.Sprintf("整段期間與最後 %d 年都過關，但挑選策略時看過這些年份，不能只憑這個投入真錢", recentYears)
	default:
		return "過關，但只測了這一段，沒有更早的年份可以對照，還看不出是否穩定"
	}
}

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
		write("| %d | %+.1f%% | %+.1f%% | %+.1f 個百分點 |\n", year.Year, year.Return*100, referenceYears[i].Return*100, gap*100)
		if gap < 0 {
			lost = append(lost, fmt.Sprint(year.Year))
		}
	}
	if tooShort(result) {
		write("\n結論：%s\n- 總報酬 %.1f%%，0050 是 %.1f%%\n", shortSpanNotice, mine.TotalReturn*100, reference.TotalReturn*100)
		return
	}
	recent, recentKnown := backtest.LastYears(result, recentYears)
	recentBaseline, _ := backtest.LastYears(baseline, recentYears)
	a, b := backtest.Measure(recent), backtest.Measure(recentBaseline)
	write("\n結論：%s\n", conclusion(shortfalls(mine, reference), backtest.Passes(a, b), recentKnown))
	write("過關標準（報酬贏過 0050，且最大回撤不比 0050 差）：%s\n", verdictOf(mine, reference))
	write("- 年化報酬比 0050 %s，最大回撤 %.1f%%，0050 是 %.1f%%\n", difference(mine.CAGR-reference.CAGR), mine.MaxDrawdown*100, reference.MaxDrawdown*100)
	if gap := mine.CAGR - reference.CAGR; gap > 0 && gap < narrowMargin {
		write("- 只贏不到 1 個百分點，幾乎打平，換個起始日就可能反過來\n")
	}
	if mine.Sharpe < reference.Sharpe {
		write("- 每承受一單位波動換到的報酬（Sharpe）是 %.2f，低於 0050 的 %.2f，以承受的波動來看並不划算\n", mine.Sharpe, reference.Sharpe)
	}
	if len(lost) > 0 {
		write("- %d 個年度中有 %d 個輸給 0050：%s\n", len(years), len(lost), strings.Join(lost, "、"))
	}
	if recentKnown {
		write("- 只看最後 %d 年：年化 %.1f%%，0050 是 %.1f%%，%s\n", recentYears, a.CAGR*100, b.CAGR*100, verdictOf(a, b))
	}
	if !recentKnown {
		write("- 這次從 %s 才開始買進，持股和更早開始的回測不同，所以同一段期間的數字會有出入\n", result.Curve[0].Date)
	}
	oneYear, known := backtest.OddsOfBeating(result, baseline, 1)
	if known {
		threeYears, _ := backtest.OddsOfBeating(result, baseline, 3)
		write("- 如果未來和這段期間相似，持有 1 年贏過 0050 的機率約 %.0f%%，持有 3 年約 %.0f%%（挑選策略時看過這些年份，所以偏樂觀）\n", oneYear*100, threeYears*100)
	}
	write("- 交易成本平均每年吃掉資產的 %.1f%%，上面的報酬已經扣除\n", mine.CostRate*100)
}

func difference(gap float64) string {
	if gap < 0 {
		return fmt.Sprintf("少 %.1f 個百分點", -gap*100)
	}
	return fmt.Sprintf("多 %.1f 個百分點", gap*100)
}
