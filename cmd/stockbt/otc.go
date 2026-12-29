package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/source"
)

const firstOTCDate market.Date = 20080101

func fetchOTC(ctx context.Context, client *source.Client, days []market.Date) error {
	from, to := firstOTCDate, days[len(days)-1]
	if err := client.FetchAll(ctx, source.OTCReferenceItems(from, to)); err != nil {
		return err
	}
	download := func(kind source.OTCKind, codes []string) error {
		slog.Info("otc plan", "kind", kind, "codes", len(codes))
		return client.FetchAll(ctx, source.OTCItems(kind, codes, from, to))
	}
	candidates, err := archive.OTCCandidates(client, days)
	if err != nil {
		return err
	}
	if err := download(source.OTCShares, candidates); err != nil {
		return err
	}
	listed, err := archive.ListedOTCCodes(client, days)
	if err != nil {
		return err
	}
	if err := download(source.OTCPrice, listed); err != nil {
		return err
	}
	liquid, halted, err := archive.LiquidOTCCodes(client, days)
	if err != nil {
		return err
	}
	for _, kind := range []source.OTCKind{source.OTCDividend, source.OTCRevenue, source.OTCFlow} {
		if err := download(kind, liquid); err != nil {
			return err
		}
	}
	return download(source.OTCReduction, halted)
}

func addOTC(ds *market.Dataset, reader archive.Reader, partial bool) error {
	coverage, err := archive.AddOTC(ds, reader)
	if err != nil {
		return err
	}
	fmt.Printf("上櫃股票：新增 %d 檔，補上轉上市前的紀錄 %d 檔，無法銜接 %d 檔，缺少的檔案 %d\n",
		coverage.Added, coverage.Extended, len(coverage.Unmatched), len(coverage.Missing))
	if len(coverage.Missing) > 0 && !partial {
		return errors.New("上櫃資料還沒下載完，請先執行 bin/stockbt fetch -only otc，或加上 --allow-missing")
	}
	return nil
}
