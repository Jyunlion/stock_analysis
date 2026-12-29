package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

func recordReleases(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("releases", flag.ContinueOnError)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	today := market.DateOf(time.Now().In(taipei))
	return saveReleases(ctx, source.NewClient(rawFolder, weeklyInterval), source.RevenueReleaseItems(today))
}

func saveReleases(ctx context.Context, client *source.Client, items []source.Item) error {
	if len(items) == 0 {
		fmt.Printf("每月 %d 日以後不用記錄，下個月 1 日再執行\n", source.ReleaseWindow)
		return nil
	}
	var failures []error
	for _, item := range items {
		if !client.Cached(item.Key) {
			if err := client.Fetch(ctx, item.Key, item.URL, item.Validate); err != nil {
				failures = append(failures, err)
				continue
			}
		}
		body, err := client.Read(item.Key)
		if err != nil {
			return err
		}
		rows, err := source.ParseForeignRevenues(body)
		if err != nil {
			return err
		}
		fmt.Printf("%s：已公布 %d 家\n", item.Key, len(rows))
	}
	if err := errors.Join(failures...); err != nil {
		return fmt.Errorf("今天的月營收公布名單沒有存齊，可以在今天內再執行一次：%w", err)
	}
	return nil
}
