package main

import (
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func storeRows(t *testing.T, folder string, kind source.OTCKind, code string, target market.Date, rows ...string) {
	t.Helper()
	path := filepath.Join(folder, source.RecentKey(kind, code, target)+".gz")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	writer := gzip.NewWriter(file)
	if _, err := fmt.Fprintf(writer, `{"msg":"success","status":200,"data":[%s]}`, strings.Join(rows, ",")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
}

func officialUntil(last market.Date) *market.Dataset {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{"0050": {Code: "0050"}, "1111": {Code: "1111"}}}
	for day := last.Time().AddDate(0, 0, -45); market.DateOf(day) <= last; day = day.AddDate(0, 0, 1) {
		if day.Weekday() != time.Saturday && day.Weekday() != time.Sunday {
			ds.Days = append(ds.Days, market.DateOf(day))
		}
	}
	for _, in := range ds.Instruments {
		for range ds.Days {
			in.Bars = append(in.Bars, market.Bar{Open: 100, High: 100, Low: 100, Close: 100, Turnover: 1e9})
		}
	}
	return ds
}

func priceRow(day market.Date, code string, price, change int) string {
	return fmt.Sprintf(`{"date":"%s","stock_id":"%s","Trading_money":1000,"open":%d,"max":%d,"min":%d,"close":%d,"spread":%d}`, day, code, price, price, price, price, change)
}

func TestBackupBringsTheDatasetUpToTheLatestDayWithoutTheOfficialSite(t *testing.T) {
	const official, first, target = market.Date(20261217), market.Date(20261218), market.Date(20261221)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	folder := t.TempDir()
	storeRows(t, folder, source.OTCPrice, "0050", target, priceRow(first, "0050", 101, 1), priceRow(target, "0050", 102, 1))
	storeRows(t, folder, source.OTCPrice, "1111", target, priceRow(first, "1111", 98, 0), priceRow(target, "1111", 99, 1))
	storeRows(t, folder, source.OTCFlow, "1111", target, `{"date":"2026-12-21","name":"Investment_Trust","buy":5000,"sell":1000}`)
	storeRows(t, folder, source.OTCDividend, "1111", target, `{"date":"2026-12-18","stock_id":"1111","before_price":100,"after_price":98,"reference_price":98}`)
	storeRows(t, folder, source.OTCReduction, "1111", target)
	ds := officialUntil(official)
	if err := extendWithBackup(ctx, source.NewFinMindClient(folder, 0, ""), ds, target); err != nil {
		t.Fatal(err)
	}
	last := len(ds.Days) - 1
	stock := ds.Instruments["1111"]
	if ds.Days[last] != target || ds.Days[last-1] != first || stock.Bars[last].Close != 99 {
		t.Fatalf("days %v bars %+v", ds.Days[last-2:], stock.Bars[last-1:])
	}
	if len(stock.Actions) != 1 || stock.Actions[0].Reference != 98 || len(stock.Flows) != 1 || stock.Flows[0].Trust != 4000 {
		t.Fatalf("actions %+v flows %+v", stock.Actions, stock.Flows)
	}
}
