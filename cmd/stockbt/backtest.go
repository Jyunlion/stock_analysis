package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
	"github.com/jyunlion/stock_analysis/internal/strategy"
)

const (
	sealedFrom    market.Date = 20250101
	modelStrategy             = "model"
)

const (
	initialCash   = 1_000_000
	minCash       = 10_000
	maxCore       = 0.5
	maxOddLotCost = 0.1
	minTradeRate  = 0.01
	staggeredRate = 0.005
	maxTranches   = 5
)

type period struct {
	dataset    *string
	start, end *string
	cash       *amount
	oddLot     *float64
}

func periodFlags(flags *flag.FlagSet, start, end string) period {
	return period{
		dataset: flags.String("data", defaultDataset, "資料檔"),
		start:   flags.String("from", start, "回測起始日期，例如 2023-01-01"),
		end:     flags.String("to", end, "回測結束日期，例如 2023-12-31"),
		cash:    cashFlag(flags, "起始資金（元）。資金越少，買零股的比例越高"),
		oddLot:  flags.Float64("odd-lot-cost", 0, "零股比整張多付的價差比例，0.002 表示買賣各 0.2%"),
	}
}

func (p period) checkSeal(unseal bool) error {
	if start, err := parseDate(*p.start); err == nil && checkSeal(start, unseal) != nil {
		return checkSeal(start, unseal)
	}
	_, end, err := parseRange(*p.start, *p.end)
	if err != nil {
		return err
	}
	return checkSeal(end, unseal)
}

func (p period) load() (*market.Dataset, backtest.Config, error) {
	if cash := float64(*p.cash); !(cash >= minCash) || math.IsInf(cash, 1) {
		return nil, backtest.Config{}, fmt.Errorf("起始資金至少要 %d 元，目前是 %.0f", minCash, *p.cash)
	}
	if !(*p.oddLot >= 0 && *p.oddLot <= maxOddLotCost) {
		return nil, backtest.Config{}, fmt.Errorf("零股價差必須介於 0 與 %g，目前是 %g", maxOddLotCost, *p.oddLot)
	}
	config := backtest.Config{Cash: float64(*p.cash), Costs: backtest.DefaultCosts(), MinTradeRate: minTradeRate}
	config.Costs.OddLotRate = *p.oddLot
	var err error
	if config.Start, config.End, err = parseRange(*p.start, *p.end); err != nil {
		return nil, config, err
	}
	ds, err := archive.Load(*p.dataset)
	if err != nil {
		return nil, config, unreadable("資料檔", "bin/stockbt build", err)
	}
	if latest := ds.Days[len(ds.Days)-1]; config.End > latest {
		fmt.Fprintf(os.Stderr, "資料只到 %s，結果只算到那一天\n", latest)
	}
	return ds, config, nil
}

func benchmark(args []string) error {
	flags := flag.NewFlagSet("benchmark", flag.ContinueOnError)
	options := periodFlags(flags, "2013-07-01", "2024-12-31")
	if err := parseFlags(flags, args); err != nil {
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
	if ds.IndexOnOrBefore(config.End) <= ds.IndexOnOrAfter(config.Start) {
		return backtest.Result{}, fmt.Errorf("%s ～ %s 之間不到 2 個交易日，請拉長期間", config.Start, config.End)
	}
	config.Limits = backtest.SingleAssetLimits()
	return backtest.Run(ds, &strategy.BuyAndHold{Code: strategy.BenchmarkCode}, config)
}

func runBacktest(args []string) error {
	flags := flag.NewFlagSet("backtest", flag.ContinueOnError)
	options := periodFlags(flags, "2016-01-01", "2024-12-31")
	name := flags.String("strategy", modelStrategy, "策略：model（模型）、rule（動能加營收規則）、momentum（動能規則）")
	modelFile := flags.String("models", defaultModels, "模型檔")
	marketAware := flags.Bool("market-aware", false, marketAwareUsage+"，並和 -models 的現行版比較")
	selection := modelSelection{file: modelFile}
	selection.year = flags.Int("model-year", 0, "進階：整段期間都用這一年的模型，0 表示每年用各自的模型")
	selection.seedGroup = flags.Int("seed-group", 0, "進階：只用第幾組種子（每組 5 個），0 表示全部")
	exposure := flags.Float64("exposure", 0.8, "買進模型選股的資金比重，0.8 表示 80%（只用於 model 與 rule）")
	core := flags.Float64("core", 0.2, "用閒置現金持有 0050 的比重上限，0 表示保留現金（只用於 model 與 rule）")
	trendFilter := flags.Bool("trend-filter", true, "0050 跌破 200 日均線時持股減半（只用於 model 與 rule）")
	industryCap := flags.Int("industry-cap", 0, "進階：新買進時同一產業最多持有幾檔，0 表示不限（只用於 model 與 rule）")
	tranches := flags.Int("tranches", 1, "進階：把資金分成幾份輪流換股，5 表示每天換五分之一（只用於 model 與 rule）")
	unseal := flags.Bool("unseal", false, "解除封存期間。已在 2026-12-26 用過一次，不要再用來調整策略")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *exposure <= 0 || *exposure > 1 {
		return fmt.Errorf("選股比重必須大於 0 且不超過 1，目前是 %g", *exposure)
	}
	if *tranches < 1 || *tranches > maxTranches {
		return fmt.Errorf("分批數必須介於 1 與 %d，目前是 %d", maxTranches, *tranches)
	}
	if *industryCap < 0 {
		return fmt.Errorf("同一產業的檔數不能是負數，目前是 %d", *industryCap)
	}
	if *core < 0 || *core > maxCore {
		return fmt.Errorf("0050 的比重必須介於 0 與 %g，目前是 %g", maxCore, *core)
	}
	if *marketAware && *name != modelStrategy {
		return errors.New("-market-aware 只能搭配 -strategy model")
	}
	if err := options.checkSeal(*unseal); err != nil {
		return err
	}
	ds, config, err := options.load()
	if err != nil {
		return err
	}
	if *industryCap > 0 {
		if err := requireIndustries(ds); err != nil {
			return err
		}
	}
	configure := func(chosen backtest.Strategy) {
		portfolio, ok := chosen.(*model.Portfolio)
		if !ok {
			return
		}
		portfolio.Exposure = *exposure
		portfolio.Core.MaxWeight = *core
		portfolio.MaxPerIndustry = *industryCap
		portfolio.Tranches = *tranches
		if !*trendFilter {
			portfolio.Filter = model.TrendFilter{}
		}
	}
	current, currentLabel, err := chooseStrategy(*name, selection, config)
	if err != nil {
		return err
	}
	configure(current)
	chosen, label, seconds := current, currentLabel, 15
	if *marketAware {
		file := defaultMarketAwareModels
		selection.file = &file
		if chosen, label, err = chooseStrategy(*name, selection, config); err != nil {
			return err
		}
		configure(chosen)
		seconds *= 2
	}
	fmt.Fprintf(os.Stderr, "回測中，整段期間約需 %d 秒\n", seconds)
	baseline, err := runBenchmark(ds, config)
	if err != nil {
		return err
	}
	config = staggered(config, *tranches)
	result, err := backtest.Run(ds, chosen, config)
	if err != nil {
		return err
	}
	if *marketAware {
		reference, err := backtest.Run(ds, current, config)
		if err != nil {
			return err
		}
		results := []backtest.Result{result, reference, baseline}
		printReport([]string{label, currentLabel + "（現行版）", "0050 含息"}, results)
		printComparison(os.Stdout, results)
	} else {
		printReport([]string{label, "0050 含息"}, []backtest.Result{result, baseline})
	}
	printVerdict(os.Stdout, result, baseline)
	if portfolio, ok := chosen.(*model.Portfolio); ok {
		if models, ok := portfolio.Ranker.(*model.WalkForward); ok {
			fmt.Printf("\n%s\n", unseenNote(models))
		}
	}
	return nil
}

func staggered(config backtest.Config, tranches int) backtest.Config {
	config.Limits = backtest.StockLimits().Staggered(tranches)
	if tranches > 1 {
		config.MinTradeRate = staggeredRate
	}
	return config
}

type modelSelection struct {
	file            *string
	year, seedGroup *int
}

func (s modelSelection) load(config backtest.Config) (*model.WalkForward, error) {
	models, err := readModels(*s.file)
	if err != nil {
		return nil, err
	}
	if *s.year != 0 {
		if models, err = models.FixedYear(*s.year, config.Start, config.End); err != nil {
			return nil, fmt.Errorf("模型檔裡沒有 %d 年的模型", *s.year)
		}
		if int(config.Start)/10000 < *s.year {
			fmt.Fprintf(os.Stderr, "注意：%d 年的模型用了回測期間或之後的資料訓練，成績不代表當時賺得到\n", *s.year)
		}
	}
	if groups := models.Seeds / seedsPerGroup; *s.seedGroup < 0 || *s.seedGroup > groups {
		return nil, fmt.Errorf("種子組別必須介於 0 與 %d，目前是 %d", groups, *s.seedGroup)
	}
	if *s.seedGroup > 0 {
		models = models.SeedRange((*s.seedGroup-1)*seedsPerGroup, seedsPerGroup)
	}
	return covering(models, config)
}

func chooseStrategy(name string, selection modelSelection, config backtest.Config) (backtest.Strategy, string, error) {
	switch name {
	case modelStrategy:
		models, err := selection.load(config)
		if err != nil {
			return nil, "", err
		}
		if models.SeesMarket() {
			return model.NewPortfolio(models), "看得到市況的新版模型", nil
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
	models, err := readModels(path)
	if err != nil {
		return nil, err
	}
	return covering(models, config)
}

func readModels(path string) (*model.WalkForward, error) {
	models, err := model.Load(path)
	if err != nil {
		return nil, unreadable("模型檔", "bin/stockbt train", err)
	}
	return models, nil
}

func covering(models *model.WalkForward, config backtest.Config) (*model.WalkForward, error) {
	if err := models.Covers(config.Start, config.End); err != nil {
		years := slices.Sorted(maps.Keys(models.Members))
		return nil, fmt.Errorf("模型只能用在 %d～%d 年，回測期間是 %s ～ %s", years[0], years[len(years)-1], config.Start, config.End)
	}
	return models, nil
}

func checkSeal(end market.Date, unseal bool) error {
	if end >= sealedFrom && !unseal {
		return fmt.Errorf("%s 起的資料封存中，已檢驗過一次（沒有過關），不再用來測試，請改成更早的日期", sealedFrom)
	}
	return nil
}

func printReport(names []string, results []backtest.Result) {
	for i, result := range results {
		metrics := backtest.Measure(result)
		first, last := result.Curve[0], result.Curve[len(result.Curve)-1]
		fmt.Printf("\n【%s】%s ～ %s\n", names[i], first.Date, last.Date)
		fmt.Printf("  期末資產：%.0f 元（期初 %.0f 元）\n", last.Equity, result.InitialCash)
		if tooShort(result) {
			fmt.Printf("  總報酬：%.1f%%（期間太短，不換算成年化）\n", metrics.TotalReturn*100)
		} else {
			fmt.Printf("  總報酬：%.1f%%　年化報酬：%.2f%%\n", metrics.TotalReturn*100, metrics.CAGR*100)
		}
		fmt.Printf("  最大回撤：%.2f%%　年化波動：%.1f%%　Sharpe：%.2f\n", metrics.MaxDrawdown*100, metrics.Volatility*100, metrics.Sharpe)
		fmt.Printf("  交易：%d 筆　交易成本：%.0f 元　年週轉率：%.1f 倍\n", result.Trades, result.Costs, metrics.Turnover)
		fmt.Printf("  因漲跌停或停牌未成交：%d 次　持有到下市：%d 次\n", len(result.Unfilled), len(result.Settlements))
	}
}
