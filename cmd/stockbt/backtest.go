package main

import (
	"flag"
	"fmt"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

const sealedFrom market.Date = 20250101

const (
	initialCash  = 1_000_000
	minTradeRate = 0.01
)

type period struct {
	dataset    *string
	start, end *string
}

func periodFlags(flags *flag.FlagSet, start, end string) period {
	return period{
		dataset: flags.String("data", defaultDataset, "資料檔"),
		start:   flags.String("from", start, "回測起始日期"),
		end:     flags.String("to", end, "回測結束日期"),
	}
}

func (p period) load() (*market.Dataset, backtest.Config, error) {
	config := backtest.Config{Cash: initialCash, Costs: backtest.DefaultCosts(), MinTradeRate: minTradeRate}
	var err error
	if config.Start, err = market.ParseDate(*p.start); err != nil {
		return nil, config, err
	}
	if config.End, err = market.ParseDate(*p.end); err != nil {
		return nil, config, err
	}
	ds, err := archive.Load(*p.dataset)
	if err != nil {
		return nil, config, fmt.Errorf("讀取資料檔失敗，請先執行 stockbt build：%w", err)
	}
	return ds, config, nil
}

func benchmark(args []string) error {
	flags := flag.NewFlagSet("benchmark", flag.ContinueOnError)
	options := periodFlags(flags, "2013-07-01", "2024-12-31")
	if err := flags.Parse(args); err != nil {
		return err
	}
	ds, config, err := options.load()
	if err != nil {
		return err
	}
	result, err := runBenchmark(ds, config)
	if err != nil {
		return err
	}
	printReport([]string{"0050 含息"}, []backtest.Result{result})
	return nil
}

func runBenchmark(ds *market.Dataset, config backtest.Config) (backtest.Result, error) {
	config.Limits = backtest.SingleAssetLimits()
	return backtest.Run(ds, &strategy.BuyAndHold{Code: strategy.BenchmarkCode}, config)
}

func runBacktest(args []string) error {
	flags := flag.NewFlagSet("backtest", flag.ContinueOnError)
	options := periodFlags(flags, "2016-01-01", "2024-12-31")
	name := flags.String("strategy", "model", "策略：model（模型）、rule（動能加營收規則）、momentum（動能規則）")
	modelFile := flags.String("models", defaultModels, "模型檔")
	exposure := flags.Float64("exposure", 0.8, "選股比重（只用於 model 與 rule）")
	core := flags.Float64("core", 0.2, "用閒置現金持有 0050 的比重上限，0 表示保留現金（只用於 model 與 rule）")
	trendFilter := flags.Bool("trend-filter", true, "0050 跌破 200 日均線時持股減半（只用於 model 與 rule）")
	unseal := flags.Bool("unseal", false, "解除封存期間，只能在策略定案後使用一次")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *exposure <= 0 || *exposure > 1 {
		return fmt.Errorf("選股比重必須大於 0 且不超過 1，目前是 %g", *exposure)
	}
	if *core < 0 || *core > 0.2 {
		return fmt.Errorf("0050 的比重必須介於 0 與 0.2，目前是 %g", *core)
	}
	ds, config, err := options.load()
	if err != nil {
		return err
	}
	if err := checkSeal(config.End, *unseal); err != nil {
		return err
	}
	chosen, label, err := chooseStrategy(*name, *modelFile, config)
	if err != nil {
		return err
	}
	if portfolio, ok := chosen.(*model.Portfolio); ok {
		portfolio.Exposure = *exposure
		portfolio.Core.MaxWeight = *core
		if !*trendFilter {
			portfolio.Filter = model.TrendFilter{}
		}
	}
	baseline, err := runBenchmark(ds, config)
	if err != nil {
		return err
	}
	config.Limits = backtest.StockLimits()
	result, err := backtest.Run(ds, chosen, config)
	if err != nil {
		return err
	}
	printReport([]string{label, "0050 含息"}, []backtest.Result{result, baseline})
	verdict := "未過關"
	if backtest.Passes(backtest.Measure(result), backtest.Measure(baseline)) {
		verdict = "過關"
	}
	fmt.Println("\n過關標準（報酬贏過 0050，且最大回撤不比 0050 差）：", verdict)
	return nil
}

func chooseStrategy(name, modelFile string, config backtest.Config) (backtest.Strategy, string, error) {
	switch name {
	case "model":
		models, err := loadModels(modelFile, config)
		if err != nil {
			return nil, "", err
		}
		return model.NewPortfolio(models), "選股模型", nil
	case "rule":
		return model.NewPortfolio(model.MomentumAndRevenue()), "動能加營收規則", nil
	case "momentum":
		return strategy.DefaultMomentum(), "動能規則", nil
	default:
		return nil, "", fmt.Errorf("沒有 %q 這種策略，可用 model、rule、momentum", name)
	}
}

func loadModels(path string, config backtest.Config) (*model.WalkForward, error) {
	models, err := model.Load(path)
	if err != nil {
		return nil, fmt.Errorf("讀取模型檔失敗，請先執行 stockbt train：%w", err)
	}
	if err := models.Covers(config.Start, config.End); err != nil {
		return nil, fmt.Errorf("模型沒有涵蓋整段回測期間：%w", err)
	}
	return models, nil
}

func checkSeal(end market.Date, unseal bool) error {
	if end >= sealedFrom && !unseal {
		return fmt.Errorf("%s 之後是封存的測試期間，策略定案後才能加上 --unseal 測試", sealedFrom)
	}
	return nil
}

func printReport(names []string, results []backtest.Result) {
	for i, result := range results {
		metrics := backtest.Measure(result)
		first, last := result.Curve[0], result.Curve[len(result.Curve)-1]
		fmt.Printf("\n【%s】%s ～ %s\n", names[i], first.Date, last.Date)
		fmt.Printf("  期末資產：%.0f 元（期初 %.0f 元）\n", last.Equity, result.InitialCash)
		fmt.Printf("  總報酬：%.1f%%　年化報酬：%.2f%%\n", metrics.TotalReturn*100, metrics.CAGR*100)
		fmt.Printf("  最大回撤：%.2f%%　年化波動：%.1f%%　Sharpe：%.2f\n", metrics.MaxDrawdown*100, metrics.Volatility*100, metrics.Sharpe)
		fmt.Printf("  交易：%d 筆　交易成本：%.0f 元　年週轉率：%.1f 倍\n", result.Trades, result.Costs, metrics.Turnover)
		fmt.Printf("  因漲跌停或停牌未成交：%d 次　持有到下市：%d 次\n", result.BlockedOrders, len(result.Settlements))
		fmt.Print("  各年度：")
		for _, year := range backtest.Yearly(result) {
			fmt.Printf(" %d年 %+.1f%%", year.Year, year.Return*100)
		}
		fmt.Println()
	}
}
