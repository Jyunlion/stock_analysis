package main

import (
	"fmt"
	"io"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	standingsTitle = "全部做法比較"
	standingsNote  = "只有現行版是正式紀錄，其他都在觀察，不要照報酬最高的買：時間還短，名次多半是運氣。投入股票的比重越低，回撤通常越小，所以回撤要和比重一起看"
)

type standing struct {
	name   string
	result backtest.Result
}

func printStandings(out io.Writer, rows []standing) {
	last := rows[0].result.Curve[len(rows[0].result.Curve)-1].Date
	_, _ = fmt.Fprintf(out, "\n%s（%s ～ %s）\n%s\n\n| 做法 | 報酬 | 最大回撤 | 目前投入股票 |\n|---|---|---|---|\n", standingsTitle, rows[0].result.Curve[0].Date, last, standingsNote)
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
