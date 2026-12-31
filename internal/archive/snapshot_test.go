package archive

import (
	"testing"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestFingerprintDependsOnlyOnTheContent(t *testing.T) {
	build := func() *market.Dataset {
		ds := &market.Dataset{Days: []market.Date{20270104}, Instruments: map[string]*market.Instrument{}}
		for _, code := range []string{"1101", "1102", "1103", "1104", "1105", "1106"} {
			ds.Instruments[code] = &market.Instrument{Code: code, Bars: []market.Bar{{Open: 10, Close: 10}}}
		}
		return ds
	}
	fingerprint := func(ds *market.Dataset) string {
		value, err := Fingerprint(ds)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	original := fingerprint(build())
	for range 10 {
		if fingerprint(build()) != original {
			t.Fatal("the same content got another fingerprint")
		}
	}
	for name, change := range map[string]func(*market.Dataset){
		"day":   func(ds *market.Dataset) { ds.Days[0]++ },
		"price": func(ds *market.Dataset) { ds.Instruments["1103"].Bars[0].Close = 10.01 },
		"shares": func(ds *market.Dataset) {
			ds.Instruments["1103"].Shares = []market.ShareCount{{Date: 20270104, Issued: 1}}
		},
		"missing": func(ds *market.Dataset) { delete(ds.Instruments, "1106") },
	} {
		ds := build()
		change(ds)
		if fingerprint(ds) == original {
			t.Errorf("a changed %s kept the fingerprint", name)
		}
	}
}
