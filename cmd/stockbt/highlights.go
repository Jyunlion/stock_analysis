package main

import (
	"fmt"
	"io"
	"math"
	"slices"
	"time"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

var fixedHolidays = []int{101, 228, 404, 501, 928, 1010, 1025, 1225}

func fixedHoliday(day time.Time) bool {
	return slices.Contains(fixedHolidays, int(market.DateOf(day))%10000)
}

func knownClosed(day time.Time) bool {
	return fixedHoliday(day) || day.Weekday() == time.Friday && fixedHoliday(day.AddDate(0, 0, 1))
}

func rebalanceDay(week time.Time) time.Time {
	day := week.AddDate(0, 0, int(time.Friday-week.Weekday()))
	for knownClosed(day) {
		day = day.AddDate(0, 0, -1)
	}
	return day
}

func nextRun(latest market.Date) time.Time {
	if day := rebalanceDay(latest.Time()); market.DateOf(day) > latest {
		return day
	}
	return rebalanceDay(latest.Time().AddDate(0, 0, 7))
}

func weekSummary(result, baseline backtest.Result) string {
	weeks, referenceWeeks := backtest.Weekly(result), backtest.Weekly(baseline)
	mine, reference := weeks[len(weeks)-1].Return, referenceWeeks[len(referenceWeeks)-1].Return
	total, referenceTotal := backtest.Measure(result), backtest.Measure(baseline)
	fall := "沒有比 0050 差"
	if total.MaxDrawdown > referenceTotal.MaxDrawdown {
		fall = "比 0050 差"
	}
	return fmt.Sprintf("開始到現在%s\n- 這週：%s\n- 最大回撤：模擬 %.2f%%，0050 %.2f%%，%s",
		versus(total.TotalReturn, referenceTotal.TotalReturn), versus(mine, reference), total.MaxDrawdown*100, referenceTotal.MaxDrawdown*100, fall)
}

func shownGap(mine, reference float64) float64 {
	return (math.Round(mine*10_000) - math.Round(reference*10_000)) / 100
}

func versus(mine, reference float64) string {
	outcome := "贏"
	gap := shownGap(mine, reference)
	if gap < 0 {
		outcome = "輸"
	}
	return fmt.Sprintf("模擬 %+.2f%%，0050 %+.2f%%，%s %.2f 個百分點", mine*100, reference*100, outcome, math.Abs(gap))
}

func weekUnfinished(latest market.Date) bool {
	return market.DateOf(rebalanceDay(latest.Time())) > latest
}

func orderTiming(result backtest.Result) string {
	switch {
	case len(result.Curve) == 1:
		return "今天是模擬交易第一天，下一個交易日就會照這份清單買進"
	case weekUnfinished(result.Curve[len(result.Curve)-1].Date):
		return "這週還沒結束，先不成交；如果臨時休市到週末，才會照這份成交"
	}
	return "今天是這週最後一個交易日，下一個交易日會照這份清單成交"
}

func actionSummary(result backtest.Result, orders []order) string {
	latest := result.Curve[len(result.Curve)-1].Date
	switch {
	case len(result.Curve) > 1 && weekUnfinished(latest):
		return "這週還沒結束，先不換股"
	case len(orders) == 0:
		return "不用買賣"
	}
	sells := 0
	for _, item := range orders {
		if item.units < 0 {
			sells++
		}
	}
	return fmt.Sprintf("下一個交易日模擬賣出 %d 檔、買進 %d 檔，清單在最後面。程式會自動記帳，不用真的下單", sells, len(orders)-sells)
}

func printHighlights(out io.Writer, result backtest.Result, week string, orders []order) {
	run := nextRun(result.Curve[len(result.Curve)-1].Date)
	weekday := []string{"日", "一", "二", "三", "四", "五", "六"}[run.Weekday()]
	_, _ = fmt.Fprintf(out, "\n這週重點\n- 輸贏：%s\n- 動作：%s\n- 下次：%s（週%s）晚上 %d 點後執行 bin/stockbt weekly，遇到連假就改成該週最後一個交易日\n\n",
		week, actionSummary(result, orders), market.DateOf(run), weekday, completeHour-12)
}

func printCosts(out io.Writer, ds *market.Dataset, result backtest.Result, costs backtest.Costs) {
	exit := 0.0
	for _, held := range result.Holdings {
		exit += costs.SellingFees(ds.Instruments[held.Code], held.Units*held.Price)
	}
	fees := 0.0
	for _, fill := range result.Fills {
		fees += fill.Fees
	}
	_, _ = fmt.Fprintf(out, "\n交易成本：到目前共 %.0f 元，已從模擬資產扣除。其中成交紀錄列出的費用 %.0f 元，其餘是滑價，也就是假設成交價比開盤價差一點\n如果現在全部賣出，還要約 %.0f 元手續費與證交稅，尚未扣除\n", result.Costs, fees, exit)
}
