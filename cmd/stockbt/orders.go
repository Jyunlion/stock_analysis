package main

import (
	"fmt"
	"io"
	"maps"
	"math"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const haltedNote = "　（最新一天沒有成交，沿用前次收盤價）"

type order struct {
	code  string
	units float64
	price float64
}

func plannedOrders(ds *market.Dataset, result backtest.Result) []order {
	held := map[string]backtest.Holding{}
	equity := result.Cash
	for _, holding := range result.Holdings {
		held[holding.Code] = holding
		equity += holding.Units * holding.Price
	}
	codes := maps.Clone(result.Next)
	for code := range held {
		if _, wanted := codes[code]; !wanted {
			codes[code] = 0
		}
	}
	var sells, buys []order
	for _, code := range slices.Sorted(maps.Keys(codes)) {
		current, price := held[code], latestClose(ds, code)
		if price <= 0 {
			continue
		}
		if codes[code] == 0 {
			sells = append(sells, order{code, -current.Units, price})
			continue
		}
		gap := codes[code]*equity - current.Units*price
		units := math.Trunc(gap / price)
		switch {
		case math.Abs(gap) <= minTradeRate*equity || units == 0:
		case units < 0:
			sells = append(sells, order{code, units, price})
		default:
			buys = append(buys, order{code, units, price})
		}
	}
	return append(sells, buys...)
}

func latestClose(ds *market.Dataset, code string) float64 {
	bars := ds.Instruments[code].Bars
	for i := len(bars) - 1; i >= 0; i-- {
		if bars[i].Traded() {
			return bars[i].Close
		}
	}
	return 0
}

func haltedMark(ds *market.Dataset, code string) string {
	if bar, ok := ds.Instruments[code].BarAt(len(ds.Days) - 1); ok && bar.Traded() {
		return ""
	}
	return haltedNote
}

func printOrders(out io.Writer, ds *market.Dataset, orders []order, keepRank int) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	if len(orders) == 0 {
		write("  不用買賣：持有的股票都還在模型的前 %d 名內，各檔比重和目標也差不到資產的 %.0f%%\n", keepRank, minTradeRate*100)
		return
	}
	for _, item := range orders {
		side := "買進"
		if item.units < 0 {
			side = "賣出"
		}
		units := math.Abs(item.units)
		write("  %s %s %s　約 %.0f 股　參考價 %.2f　約 %.0f 元%s\n", side, item.code, ds.Instruments[item.code].Name, units, item.price, units*item.price, haltedMark(ds, item.code))
	}
	write("  和目標差不到資產 %.0f%% 的股票不調整。實際成交時現金不夠，會少買幾股\n", minTradeRate*100)
}
