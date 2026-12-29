package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/source"
)

func TestReleasesKeepTheFirstSnapshotOfTheDay(t *testing.T) {
	page, err := os.ReadFile("../../internal/source/testdata/revenue-202401.html")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write(page)
	}))
	defer server.Close()
	client := source.NewClient(t.TempDir(), 0)
	items := source.RevenueReleaseItems(20270104)
	for i := range items {
		items[i].URL = server.URL
	}
	for range 2 {
		if err := saveReleases(context.Background(), client, items); err != nil {
			t.Fatal(err)
		}
	}
	if calls != len(items) {
		t.Errorf("asked %d times, want %d", calls, len(items))
	}
	if !client.Cached(items[0].Key) || !client.Cached(items[1].Key) {
		t.Error("a board was not saved")
	}
}

func TestReleasesReportWhichDayIsMissing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := saveReleases(ctx, source.NewClient(t.TempDir(), 0), source.RevenueReleaseItems(20270104))
	if err == nil || !strings.Contains(err.Error(), "沒有存齊") {
		t.Errorf("got %v", err)
	}
}
