package archive

import (
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func AddLendings(ds *market.Dataset, reader Reader) (int, error) {
	chosen := map[market.Date]bool{}
	for i := 1; i+1 < len(ds.Days); i++ {
		if !ds.Days[i].SameWeek(ds.Days[i+1]) {
			chosen[ds.Days[i-1]] = true
		}
	}
	added := 0
	for code, in := range ds.Instruments {
		if !reader.Cached(source.LendingKey(code)) {
			continue
		}
		rows, err := readRows(reader, source.LendingKey(code), source.ParseLendings)
		if err != nil {
			return added, err
		}
		added++
		for _, row := range rows {
			if chosen[row.Date] {
				in.Lendings = append(in.Lendings, row)
			}
		}
	}
	return added, nil
}
