package archive

import (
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

func AddMargins(ds *market.Dataset, reader Reader) ([]string, error) {
	chosen := map[market.Date]bool{}
	for _, day := range source.MarginDays(ds.Days) {
		chosen[day] = true
	}
	var missing []string
	for _, code := range LiquidCodes(ds) {
		key := source.MarginKey(code)
		if !reader.Cached(key) {
			missing = append(missing, key)
			continue
		}
		rows, err := readRows(reader, key, source.ParseMargins)
		if err != nil {
			return nil, err
		}
		in := ds.Instruments[code]
		for _, row := range rows {
			if chosen[row.Date] {
				in.Margins = append(in.Margins, row)
			}
		}
	}
	return missing, nil
}
