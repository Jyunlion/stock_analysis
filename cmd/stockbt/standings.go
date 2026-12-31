package main

import (
	"fmt"
	"io"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	standingsTitle     = "全部做法比較"
	laterStandingsNote = "主要候選比較晚開始，只能和同一段期間的 0050 比，不要和上表比"
	standingsNote      = "只有現行版是正式紀錄。不要照報酬最高的買：時間還短，名次多半是運氣。投入比重越低，回撤通常越小，兩者要一起看"
)

type standing struct {
	name   string
	result backtest.Result
}

func printStandings(out io.Writer, rows, laterRows []standing) {
	_, _ = fmt.Fprintf(out, "\n%s（%s）\n%s\n", standingsTitle, spanOf(rows), standingsNote)
	printStandingRows(out, rows)
	if len(laterRows) > 0 {
		_, _ = fmt.Fprintf(out, "\n%s（%s）\n", laterStandingsNote, spanOf(laterRows))
		printStandingRows(out, laterRows)
	}
}

func spanOf(rows []standing) string {
	curve := rows[0].result.Curve
	return fmt.Sprintf("%s ～ %s", curve[0].Date, curve[len(curve)-1].Date)
}

func printStandingRows(out io.Writer, rows []standing) {
	_, _ = fmt.Fprint(out, "\n| 做法 | 報酬 | 最大回撤 | 目前投入股票 |\n|---|---|---|---|\n")
	for _, row := range rows {
		score := backtest.Measure(row.result)
		_, _ = fmt.Fprintf(out, "| %s | %+.2f%% | %.2f%% | %.0f%% |\n", row.name, score.TotalReturn*100, score.MaxDrawdown*100, stockShare(row.result)*100)
	}
}

func stockShare(result backtest.Result) float64 {
	stocks := 0.0
	for _, holding := range result.Holdings {
		if holding.Code != market.DollarFund {
			stocks += holding.Units * holding.Price
		}
	}
	return stocks / result.Curve[len(result.Curve)-1].Equity
}
