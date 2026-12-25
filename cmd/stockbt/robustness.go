package main

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const seedsPerGroup = 5

type scenario struct {
	name      string
	config    backtest.Config
	portfolio *model.Portfolio
}

type outcome struct {
	strategy, benchmark             backtest.Metrics
	recentStrategy, recentBenchmark backtest.Metrics
}

func robustness(args []string) error {
	flags := flag.NewFlagSet("robustness", flag.ContinueOnError)
	options := periodFlags(flags, "2016-01-01", "2024-12-31")
	modelFile := flags.String("models", defaultModels, "模型檔")
	riskName := riskFlag(flags)
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	risk, err := chooseRisk(*riskName)
	if err != nil {
		return err
	}
	if err := options.checkSeal(false); err != nil {
		return err
	}
	ds, config, err := options.load()
	if err != nil {
		return err
	}
	models, err := loadModels(*modelFile, config)
	if err != nil {
		return err
	}
	scenarios := robustnessScenarios(models, config, risk)
	fmt.Fprintf(os.Stderr, "回測 %d 種情境中，約需 40 秒\n", len(scenarios))
	outcomes := make([]outcome, len(scenarios))
	var group errgroup.Group
	group.SetLimit(runtime.GOMAXPROCS(0))
	for i, item := range scenarios {
		group.Go(func() error {
			var err error
			outcomes[i], err = evaluate(ds, item)
			return err
		})
	}
	if err := group.Wait(); err != nil {
		return err
	}
	printOutcomes(scenarios, outcomes)
	return nil
}

func robustnessScenarios(models *model.WalkForward, config backtest.Config, risk model.RiskControl) []scenario {
	shared := model.Memoize(models)
	portfolio := func() *model.Portfolio {
		created := model.NewPortfolio(shared)
		created.Risk = risk
		return created
	}
	scenarios := []scenario{{"預設", config, portfolio()}}
	add := func(name string, change func(*backtest.Config, *model.Portfolio)) {
		item := scenario{name, config, portfolio()}
		change(&item.config, item.portfolio)
		scenarios = append(scenarios, item)
	}
	for first := 0; first+seedsPerGroup <= models.Seeds; first += seedsPerGroup {
		name := fmt.Sprintf("只用第 %d～%d 個種子", first+1, first+seedsPerGroup)
		add(name, func(_ *backtest.Config, p *model.Portfolio) { p.Ranker = models.SeedRange(first, seedsPerGroup) })
	}
	for year := int(config.Start)/10000 + 1; year < int(config.End)/10000-1; year++ {
		add(fmt.Sprintf("%d 年才開始", year), func(c *backtest.Config, _ *model.Portfolio) { c.Start = market.Date(year*10000 + 101) })
	}
	for _, ticks := range []float64{0, 2} {
		add(fmt.Sprintf("滑價至少 %g 個跳動單位", ticks), func(c *backtest.Config, _ *model.Portfolio) { c.Costs.SlippageTicks = ticks })
	}
	add("成本加倍", func(c *backtest.Config, _ *model.Portfolio) { c.Costs = doubled(c.Costs) })
	for _, positions := range []int{6, 8} {
		add(fmt.Sprintf("持有 %d 檔", positions), func(_ *backtest.Config, p *model.Portfolio) { p.Positions = positions })
	}
	for _, rank := range []int{30, 45, 80} {
		add(fmt.Sprintf("跌出前 %d 名才換股", rank), func(_ *backtest.Config, p *model.Portfolio) { p.KeepRank = rank })
	}
	for _, exposure := range []float64{0.7, 0.9, 1} {
		add(fmt.Sprintf("選股比重 %.0f%%", exposure*100), func(_ *backtest.Config, p *model.Portfolio) { p.Exposure = exposure })
	}
	add("閒置現金不買 0050", func(_ *backtest.Config, p *model.Portfolio) { p.Core.MaxWeight = 0 })
	for _, variant := range riskVariants(risk) {
		add(variant.name, func(_ *backtest.Config, p *model.Portfolio) { p.Risk = variant.risk })
	}
	return scenarios
}

type riskVariant struct {
	name string
	risk model.RiskControl
}

func riskVariants(risk model.RiskControl) []riskVariant {
	var variants []riskVariant
	switch chosen := risk.(type) {
	case model.VolatilityScale:
		for _, days := range []int{10, 40} {
			variants = append(variants, riskVariant{fmt.Sprintf("近期波動看 %d 日", days), model.VolatilityScale{RecentDays: days, NormalDays: chosen.NormalDays}})
		}
		variants = append(variants, riskVariant{"平常波動看 120 日", model.VolatilityScale{RecentDays: chosen.RecentDays, NormalDays: 120}})
	case model.TrendFilter:
		for _, days := range []int{120, 160, 240} {
			variants = append(variants, riskVariant{fmt.Sprintf("大盤濾網 %d 日", days), model.TrendFilter{Code: chosen.Code, AverageDays: days, WeakExposure: chosen.WeakExposure}})
		}
	default:
		return nil
	}
	return append(variants, riskVariant{"不減碼", nil})
}

func doubled(costs backtest.Costs) backtest.Costs {
	return backtest.Costs{
		CommissionRate: costs.CommissionRate * 2, MinCommission: costs.MinCommission * 2,
		StockTaxRate: costs.StockTaxRate * 2, ETFTaxRate: costs.ETFTaxRate * 2, SlippageRate: costs.SlippageRate * 2, SlippageTicks: costs.SlippageTicks * 2, OddLotRate: costs.OddLotRate * 2,
	}
}

func evaluate(ds *market.Dataset, item scenario) (outcome, error) {
	baseline, err := runBenchmark(ds, item.config)
	if err != nil {
		return outcome{}, err
	}
	config := item.config
	config.Limits = backtest.StockLimits()
	result, err := backtest.Run(ds, item.portfolio, config)
	if err != nil {
		return outcome{}, fmt.Errorf("%s：%w", item.name, err)
	}
	recent, _ := backtest.LastYears(result, recentYears)
	recentBaseline, _ := backtest.LastYears(baseline, recentYears)
	return outcome{
		strategy: backtest.Measure(result), benchmark: backtest.Measure(baseline),
		recentStrategy: backtest.Measure(recent), recentBenchmark: backtest.Measure(recentBaseline),
	}, nil
}

func printOutcomes(scenarios []scenario, outcomes []outcome) {
	recentPassed := 0
	var failed []string
	fmt.Printf("| 情境 | 年化報酬 | 0050 年化 | 最大回撤 | 0050 回撤 | 結果 | 最後 %d 年年化 | 0050 | 結果 |\n", recentYears)
	fmt.Println("|---|---|---|---|---|---|---|---|---|")
	for i, item := range outcomes {
		verdict, recentVerdict := verdictOf(item.strategy, item.benchmark), verdictOf(item.recentStrategy, item.recentBenchmark)
		if !backtest.Passes(item.strategy, item.benchmark) {
			failed = append(failed, scenarios[i].name)
		}
		if backtest.Passes(item.recentStrategy, item.recentBenchmark) {
			recentPassed++
		}
		fmt.Printf("| %s | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %s | %.1f%% | %.1f%% | %s |\n", scenarios[i].name,
			item.strategy.CAGR*100, item.benchmark.CAGR*100, item.strategy.MaxDrawdown*100, item.benchmark.MaxDrawdown*100, verdict,
			item.recentStrategy.CAGR*100, item.recentBenchmark.CAGR*100, recentVerdict)
	}
	fmt.Printf("\n整段期間：%d 種情境中有 %d 種過關\n", len(outcomes), len(outcomes)-len(failed))
	if len(failed) > 0 {
		fmt.Printf("沒過關的情境：%s\n", strings.Join(failed, "、"))
	}
	fmt.Printf("只看最後 %d 年：%d 種情境中有 %d 種過關\n", recentYears, len(outcomes), recentPassed)
	fmt.Printf("結論：%s\n", stability(len(outcomes), len(outcomes)-len(failed), recentPassed))
}

func stability(total, passed, recentPassed int) string {
	switch {
	case passed*10 < total*8:
		return "換個條件就常常不過關，成績不穩定"
	case recentPassed*10 < total*8:
		return fmt.Sprintf("整段期間穩定，但最後 %d 年不穩定，不建議據此投入真錢", recentYears)
	default:
		return fmt.Sprintf("整段期間與最後 %d 年都穩定", recentYears)
	}
}
