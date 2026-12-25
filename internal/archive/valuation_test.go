package archive

import (
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestAddValuationsSamplesTheDayBeforeEachWeekEnds(t *testing.T) {
	days := []market.Date{20240101, 20240102, 20240103, 20240104, 20240105, 20240108, 20240109}
	in := &market.Instrument{Code: "2448", Shares: []market.ShareCount{{Date: days[0], Issued: 1e6}}}
	for range days {
		in.Bars = append(in.Bars, market.Bar{Close: 20, Turnover: 1e9})
	}
	for range market.DefaultUniverse().TurnoverDays {
		in.Bars = append(in.Bars, market.Bar{Close: 20, Turnover: 1e9})
	}
	other := &market.Instrument{Code: "1101", Bars: in.Bars}
	ds := &market.Dataset{Days: days, Instruments: map[string]*market.Instrument{"2448": in, "1101": other}}
	reader := memory{"valuation/2448": `{"status":200,"data":[{"date":"2024-01-03","PER":10,"PBR":2},{"date":"2024-01-04","PER":0,"PBR":2},{"date":"2024-01-05","PER":10,"PBR":2}]}`}
	missing, err := AddValuations(ds, reader)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 1 || missing[0] != "valuation/1101" {
		t.Fatalf("missing = %v", missing)
	}
	if len(in.Valuations) != 1 || in.Valuations[0] != (market.Valuation{Date: 20240104, Book: 1e7}) {
		t.Fatalf("a loss must count as zero earnings, sampled once a week: got %+v", in.Valuations)
	}
}
