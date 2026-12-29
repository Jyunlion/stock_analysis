package source

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const (
	attempts        = 8
	blockedAttempts = 5
	cooldowns       = 3
	quotaRests      = 36
)

var (
	ErrBlocked   = errors.New("blocked by the site")
	errOverQuota = fmt.Errorf("%w: hourly quota used up", ErrBlocked)
)

type Client struct {
	Cooldown  time.Duration
	QuotaRest time.Duration
	http      *http.Client
	interval  time.Duration
	lastCall  time.Time
	dir       string
	token     string
}

func NewClient(dir string, interval time.Duration) *Client {
	return &Client{
		http: &http.Client{
			Timeout:       60 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		QuotaRest: 5 * time.Minute,
		interval:  interval,
		dir:       dir,
	}
}

func (c *Client) Cached(key string) bool {
	_, err := os.Stat(c.path(key))
	return err == nil
}

func (c *Client) fresh(item Item) bool {
	info, err := os.Stat(c.path(item.Key))
	return err == nil && (item.Settled == 0 || market.DateOf(info.ModTime()) > item.Settled)
}

func (c *Client) Discard(key string) error {
	if err := os.Remove(c.path(key)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

func (c *Client) Read(key string) ([]byte, error) {
	file, err := os.Open(c.path(key))
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	reader, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", key, err)
	}
	return io.ReadAll(reader)
}

func (c *Client) Fetch(ctx context.Context, key, url string, validate func([]byte) error) error {
	err := c.try(ctx, key, url, validate, blockedAttempts)
	for rest := range cooldowns {
		if c.Cooldown == 0 || !errors.Is(err, ErrBlocked) || errors.Is(err, errOverQuota) {
			return err
		}
		wait := c.Cooldown << rest
		slog.Warn("blocked by the site, resting", "key", key, "minutes", wait.Minutes(), "retry_at", time.Now().Add(wait).Format("15:04"))
		if err := c.pause(ctx, wait); err != nil {
			return err
		}
		err = c.try(ctx, key, url, validate, 1)
	}
	return err
}

func (c *Client) try(ctx context.Context, key, url string, validate func([]byte) error, blockedLimit int) error {
	var err error
	blocked := 0
	for attempt := range attempts {
		if err = c.pause(ctx, min(c.interval<<attempt, time.Minute)); err != nil {
			return err
		}
		var body []byte
		if body, err = c.getWithinQuota(ctx, key, url); err == nil {
			if err = validate(body); err == nil {
				return c.save(key, body)
			}
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		slog.Warn("fetch failed", "key", key, "attempt", attempt+1, "error", err)
		if errors.Is(err, errOverQuota) || errors.Is(err, ErrNotPublished) {
			break
		}
		if !errors.Is(err, ErrBlocked) {
			blocked = 0
		} else if blocked++; blocked == blockedLimit {
			break
		}
	}
	return fmt.Errorf("fetch %s: %w", key, err)
}

func (c *Client) pause(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(time.Until(c.lastCall.Add(wait)))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *Client) getWithinQuota(ctx context.Context, key, url string) ([]byte, error) {
	body, err := c.get(ctx, url)
	for rest := 0; rest < quotaRests && errors.Is(err, errOverQuota); rest++ {
		slog.Warn("hourly quota used up, resting", "key", key, "minutes", c.QuotaRest.Minutes())
		if err := c.pause(ctx, c.QuotaRest); err != nil {
			return nil, err
		}
		body, err = c.get(ctx, url)
	}
	return body, err
}

func (c *Client) get(ctx context.Context, url string) ([]byte, error) {
	c.lastCall = time.Now()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (compatible; stockbt/1.0)")
	if c.token != "" {
		request.Header.Set("Authorization", "Bearer "+c.token)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusTemporaryRedirect {
		return nil, fmt.Errorf("%w: %s", ErrBlocked, response.Status)
	}
	if response.StatusCode == http.StatusPaymentRequired {
		return nil, errOverQuota
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %s", response.Status)
	}
	body, err := io.ReadAll(response.Body)
	if err == nil && len(body) == 0 {
		err = errors.New("empty response")
	}
	return body, err
}

func (c *Client) save(key string, body []byte) error {
	var buffer bytes.Buffer
	writer := gzip.NewWriter(&buffer)
	if _, err := writer.Write(body); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	target := c.path(key)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(target+".tmp", buffer.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(target+".tmp", target)
}

func (c *Client) path(key string) string { return filepath.Join(c.dir, key+".gz") }
