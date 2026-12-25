package archive

import (
	"slices"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func LiquidCodes(ds *market.Dataset) []string {
	liquid := map[string]bool{}
	for code, in := range ds.Instruments {
		if in.IsCommonStock() && everLiquid(in.Bars, market.DefaultUniverse()) {
			liquid[code] = true
		}
	}
	return sortedKeys(liquid)
}

func AddValuations(ds *market.Dataset, reader Reader) (missing []string, err error) {
	sampled := dayBeforeEachWeekEnds(ds.Days)
	for _, code := range LiquidCodes(ds) {
		key := source.ValuationKey(code)
		if !reader.Cached(key) {
			missing = append(missing, key)
			continue
		}
		rows, err := readRows(reader, key, source.ParsePriceRatios)
		if err != nil {
			return nil, err
		}
		in := ds.Instruments[code]
		in.Valuations = nil
		for _, row := range rows {
			day, ok := slices.BinarySearch(ds.Days, row.Date)
			if !ok || !sampled[row.Date] || row.PriceToBook <= 0 {
				continue
			}
			bar, _ := in.BarAt(day)
			capital := bar.Close * in.IssuedOn(row.Date)
			if capital <= 0 {
				continue
			}
			valuation := market.Valuation{Date: row.Date, Book: capital / row.PriceToBook}
			if row.PriceToEarnings > 0 {
				valuation.Earnings = capital / row.PriceToEarnings
			}
			in.Valuations = append(in.Valuations, valuation)
		}
	}
	return missing, nil
}

func dayBeforeEachWeekEnds(days []market.Date) map[market.Date]bool {
	chosen := map[market.Date]bool{}
	for i := 1; i+1 < len(days); i++ {
		if !days[i].SameWeek(days[i+1]) {
			chosen[days[i-1]] = true
		}
	}
	return chosen
}
