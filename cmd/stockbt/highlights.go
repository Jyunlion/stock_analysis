package main

import (
	"cmp"
	"fmt"
	"io"
	"math"
	"slices"
	"time"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	realMoneyAdvice = "還不能放。挑選策略時沒看過的兩段期間都沒過關，數字在最後"
	cashHeavyShare  = 0.25
)

var (
	fixedHolidays     = []int{101, 228, 404, 501, 928, 1010, 1025, 1225}
	announcedClosures = map[int][]int{
		2027: {101, 202, 203, 204, 205, 208, 209, 210, 301, 405, 406, 430, 609, 915, 928, 1011, 1025, 1224, 1231},
	}
)

func fixedHoliday(day time.Time) bool {
	return slices.Contains(fixedHolidays, int(market.DateOf(day))%10000)
}

func knownClosed(day time.Time) bool {
	if closures, announced := announcedClosures[day.Year()]; announced {
		return slices.Contains(closures, int(market.DateOf(day))%10000)
	}
	return fixedHoliday(day) || day.Weekday() == time.Friday && fixedHoliday(day.AddDate(0, 0, 1))
}

func firstTradingDay(start market.Date) time.Time {
	return nearestTradingDay(start, 1)
}

func lastTradingDay(end market.Date) time.Time {
	return nearestTradingDay(end, -1)
}

func nearestTradingDay(from market.Date, step int) time.Time {
	day := from.Time()
	for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday || knownClosed(day) {
		day = day.AddDate(0, 0, step)
	}
	return day
}

func dayWithWeekday(day time.Time) string {
	weekday := []string{"日", "一", "二", "三", "四", "五", "六"}[day.Weekday()]
	return fmt.Sprintf("%s（週%s）", market.DateOf(day), weekday)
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
	} else if cash := 1 - investedShare(result); cash >= cashHeavyShare {
		fall += fmt.Sprintf("。但模擬現在有 %.0f%% 是現金，本來就跌得較少，不代表選的股票比較穩", cash*100)
	}
	return fmt.Sprintf("開始到現在%s\n- 這週：%s\n- 正常嗎：%s\n- 最大回撤（從最高點跌下來的幅度）：模擬 %.2f%%，0050 %.2f%%，%s",
		versus(total.TotalReturn, referenceTotal.TotalReturn), versus(mine, reference), usualSummary(result, baseline), total.MaxDrawdown*100, referenceTotal.MaxDrawdown*100, fall)
}

type gapRange struct {
	days      int
	span      string
	low, high float64
}

var usualGaps = []gapRange{
	{5, "1 週", -3, 3}, {10, "2 週", -4, 5}, {20, "1 個月", -6, 7}, {40, "2 個月", -8, 10},
	{60, "3 個月", -10, 11}, {120, "半年", -12, 19}, {240, "1 年", -12, 31},
}

func usualSummary(result, baseline backtest.Result) string {
	days := len(result.Curve) - 1
	if days < usualGaps[0].days {
		return "不到 1 週，還看不出來"
	}
	usual := slices.MinFunc(usualGaps, func(a, b gapRange) int {
		return cmp.Compare(math.Abs(float64(a.days-days)), math.Abs(float64(b.days-days)))
	})
	gap := shownGap(backtest.Measure(result).TotalReturn, backtest.Measure(baseline).TotalReturn)
	outcome := "在常見範圍內，照常模擬就好"
	switch {
	case gap < usual.low:
		outcome = "比常見範圍差，歷史上約十次才有一次。模擬不花錢，可以繼續觀察"
	case gap > usual.high:
		outcome = "比常見範圍好，多半是運氣，不代表之後也會這樣"
	}
	return fmt.Sprintf("%s。2016～2024 年回測中，%s左右和 0050 的差距有八成落在 %+.0f～%+.0f 個百分點", outcome, usual.span, usual.low, usual.high)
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

func orderTitle(result backtest.Result, orders []order) string {
	title := "下一個交易日開盤的買賣清單"
	if len(orders) == 0 {
		return title
	}
	return title + "（" + orderTiming(result) + "）"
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
	return fmt.Sprintf("下一個交易日模擬賣出 %d 檔、買進 %d 檔，請看下面的「買賣清單」。程式會自動記帳，下次執行前不用做任何事", sells, len(orders)-sells)
}

func investedShare(result backtest.Result) float64 {
	return 1 - result.Cash/result.Curve[len(result.Curve)-1].Equity
}

func exposureSummary(targets map[string]float64, current float64, weakMarket bool) string {
	invested := 0.0
	for _, weight := range targets {
		invested += weight
	}
	if weakMarket {
		return fmt.Sprintf("目標約 %.0f%%，目前 %.0f%%，其餘留現金。0050 低於 200 日均線，代表大盤轉弱，所以自動減半；站回均線後，換股日會加回來", invested*100, current*100)
	}
	return fmt.Sprintf("目標約 %.0f%%，目前 %.0f%%。0050 在 200 日均線之上，不減碼；跌破時會自動減半", invested*100, current*100)
}

func printHighlights(out io.Writer, result backtest.Result, week, exposure string, orders []order) {
	run := dayWithWeekday(nextRun(result.Curve[len(result.Curve)-1].Date))
	_, _ = fmt.Fprintf(out, "\n這週重點\n- 輸贏：%s\n- 動作：%s\n- 投入比重：%s\n- 真錢：%s\n- 下次：%s晚上 %d 點後執行 bin/stockbt weekly，那是該週最後一個交易日。如果當天臨時休市，一樣在當晚執行就好\n\n",
		week, actionSummary(result, orders), exposure, realMoneyAdvice, run, completeHour-12)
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
	_, _ = fmt.Fprintf(out, "\n交易成本：到目前共 %.0f 元，已從模擬資產扣除。其中手續費與證交稅 %.0f 元，其餘是滑價，也就是假設成交價比開盤價差一點\n如果現在全部賣出，還要約 %.0f 元手續費與證交稅，尚未扣除\n", result.Costs, fees, exit)
}
