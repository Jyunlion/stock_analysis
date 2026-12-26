package main

import (
	"flag"
	"fmt"
	"sort"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	defaultModels            = "data/models.gob"
	defaultMarketAwareModels = "data/models-market-aware.gob"
)

func train(args []string) error {
	flags := flag.NewFlagSet("train", flag.ContinueOnError)
	dataset := flags.String("data", defaultDataset, "資料檔")
	output := flags.String("out", defaultModels, "輸出的模型檔")
	first := flags.Int("from-year", 2016, "第一個要預測的年份")
	last := flags.Int("to-year", 2025, "最後一個要預測的年份，每年只用該年以前的資料訓練")
	seed := flags.Uint64("seed", 1, "亂數種子")
	marketAware := flags.Bool("market-aware", false, "訓練看得到市況的新版模型，沒有指定 -out 時存到 "+defaultMarketAwareModels)
	unseal := flags.Bool("unseal", false, "解除封存期間。已在 2026-12-26 用過一次，不要再用來調整策略")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if err := checkSeal(market.Date((*last-1)*10000+1231), *unseal); err != nil {
		return err
	}
	ds, err := archive.Load(*dataset)
	if err != nil {
		return unreadable("資料檔", "bin/stockbt build", err)
	}
	config := model.DefaultConfig()
	if *marketAware {
		config = model.MarketAwareConfig()
		if *output == defaultModels {
			*output = defaultMarketAwareModels
		}
	}
	config.Tree.Seed = *seed
	models, err := model.Train(ds, config, *first, *last)
	if err != nil {
		return fmt.Errorf("訓練失敗：%w", err)
	}
	if err := model.Save(*output, models); err != nil {
		return fmt.Errorf("寫入模型檔失敗：%w", err)
	}
	fmt.Printf("已訓練 %d～%d 年的模型，每年 %d 個，存到 %s\n", *first, *last, len(models.Members[*last]), *output)
	printImportance(models, *last)
	return nil
}

func printImportance(models *model.WalkForward, year int) {
	totals := make([]float64, len(models.Features))
	sum := 0.0
	for _, member := range models.Members[year] {
		for i, gain := range member.Gain {
			totals[i] += gain
			sum += gain
		}
	}
	order := make([]int, len(totals))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return totals[order[a]] > totals[order[b]] })
	fmt.Printf("%d 年模型最看重的特徵：\n", year)
	for _, i := range order[:min(10, len(order))] {
		fmt.Printf("  %-22s %4.1f%%\n", models.Features[i], totals[i]/sum*100)
	}
}
