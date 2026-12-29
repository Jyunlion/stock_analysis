package source

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

func TestFetchRetriesBlockedPageAndKeepsOnlyValidContent(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			http.Redirect(w, r, "/blocked", http.StatusTemporaryRedirect)
			return
		}
		_, _ = w.Write([]byte("good"))
	}))
	defer server.Close()
	client := NewClient(t.TempDir(), time.Millisecond)
	if err := client.Fetch(context.Background(), "kind/one", server.URL, func([]byte) error { return nil }); err != nil {
		t.Fatal(err)
	}
	body, err := client.Read("kind/one")
	if err != nil || string(body) != "good" || calls != 2 {
		t.Fatalf("%q %v calls=%d", body, err, calls)
	}
}

func TestFetchAllStopsWhenTheSiteKeepsBlocking(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		http.Redirect(w, r, "/blocked", http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	valid := func([]byte) error { return nil }
	items := []Item{{Key: "kind/one", URL: server.URL, Validate: valid}, {Key: "kind/two", URL: server.URL, Validate: valid}}
	err := NewClient(t.TempDir(), time.Millisecond).FetchAll(context.Background(), items)
	if !errors.Is(err, ErrBlocked) || calls != blockedAttempts {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}

func TestFetchAllAcceptsOnlyTheLatestShareCountBeingLate(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = w.Write([]byte(`{"stat":"查詢日期大於可查詢最大日期，請重新查詢!"}`))
	}))
	defer server.Close()
	for _, c := range []struct {
		days     []market.Date
		accepted bool
	}{{[]market.Date{20261224, 20261228}, true}, {[]market.Date{20261228}, false}} {
		calls = 0
		items := IssuedItems(c.days)
		latest := items[len(items)-1]
		latest.URL = server.URL
		client := NewClient(t.TempDir(), time.Millisecond)
		err := client.FetchAll(context.Background(), []Item{latest})
		if (err == nil) != c.accepted || calls != 1 || client.Cached(latest.Key) {
			t.Errorf("%v: err=%v calls=%d", c.days, err, calls)
		}
	}
}

func TestFetchRestsAndResumesAfterBeingBlocked(t *testing.T) {
	for _, c := range []struct {
		blocked, wantCalls int
		wantBlocked        bool
	}{{blockedAttempts + 1, blockedAttempts + 2, false}, {1000, blockedAttempts + cooldowns, true}} {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if calls++; calls <= c.blocked {
				http.Redirect(w, r, "/blocked", http.StatusTemporaryRedirect)
				return
			}
			_, _ = w.Write([]byte("good"))
		}))
		client := NewClient(t.TempDir(), time.Microsecond)
		client.Cooldown = time.Millisecond
		err := client.Fetch(context.Background(), "kind/one", server.URL, func([]byte) error { return nil })
		server.Close()
		if errors.Is(err, ErrBlocked) != c.wantBlocked || (!c.wantBlocked && err != nil) || calls != c.wantCalls {
			t.Errorf("blocked %d times: err=%v calls=%d want %d", c.blocked, err, calls, c.wantCalls)
		}
	}
}

func TestFetchWaitsForTheQuotaWithoutLosingItsPlace(t *testing.T) {
	for _, c := range []struct {
		refused, wantCalls int
		wantBlocked        bool
	}{{attempts + 2, attempts + 3, false}, {1000, quotaRests + 1, true}} {
		calls := 0
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls++; calls <= c.refused {
				w.WriteHeader(http.StatusPaymentRequired)
				return
			}
			_, _ = w.Write([]byte("good"))
		}))
		client := NewClient(t.TempDir(), time.Microsecond)
		client.QuotaRest = time.Microsecond
		client.Cooldown = time.Millisecond
		valid := func([]byte) error { return nil }
		err := client.FetchAll(context.Background(), []Item{{Key: "kind/one", URL: server.URL, Validate: valid}})
		server.Close()
		if errors.Is(err, ErrBlocked) != c.wantBlocked || (!c.wantBlocked && err != nil) || calls != c.wantCalls {
			t.Errorf("refused %d times: err=%v calls=%d want %d", c.refused, err, calls, c.wantCalls)
		}
	}
}

func TestFetchAllRefreshesFilesSavedBeforeTheirPeriodEnded(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		_, _ = w.Write([]byte("good"))
	}))
	defer server.Close()
	client := NewClient(t.TempDir(), time.Millisecond)
	item := Item{Key: "calendar/202402", URL: server.URL, Settled: 20240231, Validate: func([]byte) error { return nil }}
	fetchAt := func(saved time.Time) {
		t.Helper()
		if err := client.FetchAll(context.Background(), []Item{item}); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(client.path(item.Key), saved, saved); err != nil {
			t.Fatal(err)
		}
	}
	fetchAt(time.Date(2024, 2, 15, 0, 0, 0, 0, time.UTC))
	fetchAt(time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC))
	fetchAt(time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC))
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestEndOfNextMonthCrossesYear(t *testing.T) {
	if got := endOfNextMonth(202312); got != 20240131 {
		t.Fatalf("got %d", got)
	}
}

func TestRegisteredFinMindUsersDownloadFasterWithTheirToken(t *testing.T) {
	sent := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sent = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("good"))
	}))
	defer server.Close()
	for _, c := range []struct {
		token, header string
		interval      time.Duration
	}{{"", "", 12 * time.Second}, {"abc", "Bearer abc", 6 * time.Second}} {
		client := NewFinMindClient(t.TempDir(), time.Second, c.token)
		if client.interval != c.interval {
			t.Errorf("token %q: interval %s want %s", c.token, client.interval, c.interval)
		}
		if _, err := client.get(context.Background(), server.URL); err != nil || sent != c.header {
			t.Errorf("token %q: header %q err %v", c.token, sent, err)
		}
	}
}

func TestRefusedRefreshKeepsTheSavedPages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	defer server.Close()
	client := NewClient(t.TempDir(), 0)
	accept := func([]byte) error { return nil }
	items := []Item{{Key: "kind/saved", URL: server.URL, Settled: 29991231, Validate: accept}}
	if err := client.Refresh(context.Background(), items); !errors.Is(err, ErrBlocked) {
		t.Errorf("a page that was never saved must stay an error: %v", err)
	}
	if err := client.save("kind/saved", []byte("old")); err != nil {
		t.Fatal(err)
	}
	if err := client.Refresh(context.Background(), items); err != nil {
		t.Errorf("the saved page is still usable: %v", err)
	}
	if body, err := client.Read("kind/saved"); err != nil || string(body) != "old" {
		t.Errorf("got %q %v", body, err)
	}
}
