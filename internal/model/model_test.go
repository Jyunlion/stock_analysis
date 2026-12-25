package model

import (
	"maps"
	"math"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/gbdt"
	"github.com/jyunlion/stock_analysis/internal/market"
)

const sampleStocks = 30

func syntheticMarket(days int) *market.Dataset {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{}}
	for date := market.Date(20200101).Time(); len(ds.Days) < days; date = date.AddDate(0, 0, 1) {
		if date.Weekday() != 0 && date.Weekday() != 6 {
			ds.Days = append(ds.Days, market.DateOf(date))
		}
	}
	for n := range sampleStocks {
		code := string([]byte{'1', '1' + byte(n/10), '0' + byte(n%10), '1'})
		in := &market.Instrument{Code: code, Shares: []market.ShareCount{{Date: ds.Days[0], Issued: 1e6 * float64(n+1)}}}
		price := 100.0
		for day := range ds.Days {
			price *= 1 + 0.0002*float64(n-sampleStocks/2) + 0.01*math.Sin(float64(day*(n+3)))
			in.Bars = append(in.Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1e8 + 1e6*float64(day%7*n)})
			in.Flows = append(in.Flows, market.Flow{Date: ds.Days[day], Foreign: float64(n * day % 11), Trust: float64(n - day%5)})
		}
		ds.Instruments[code] = in
	}
	return ds
}

func smallConfig() Config {
	return Config{
		Universe: market.UniverseRule{MaxRank: sampleStocks, MinMedianTurnover: 1, TurnoverDays: 5, MinHistoryDays: historyDays + 1},
		Horizons: []int{5, 10},
		Seeds:    2,
		Tree:     gbdt.Params{Trees: 5, Depth: 2, LearningRate: 0.1, MinLeafSamples: 5, L2: 1, RowFraction: 0.8, FeatureFraction: 0.5, Seed: 1},
	}
}

func corruptFrom(ds *market.Dataset, day int) {
	for _, in := range ds.Instruments {
		for i := day; i < len(in.Bars); i++ {
			in.Bars[i].Open *= 7
			in.Bars[i].Close = 1 + math.Mod(in.Bars[i].Close*31, 90)
			in.Bars[i].Turnover *= 3
			in.Flows[i].Foreign = -in.Flows[i].Foreign * 9
			in.Flows[i].Trust *= -5
		}
		in.Actions = append(in.Actions, market.Action{Date: ds.Days[day], PrevClose: 100, Reference: 20})
		in.Shares = append(in.Shares, market.ShareCount{Date: ds.Days[day], Issued: 5})
		in.Valuations = append(in.Valuations, market.Valuation{Date: ds.Days[day], Book: 7, Earnings: 3})
		in.Margins = append(in.Margins, market.Margin{Date: ds.Days[day-1], Long: 9e6, Short: 1, Limit: 1e7})
		in.Revenues = append(in.Revenues, market.Revenue{Month: 202012, Amount: 9, YearAgo: 1, AvailableOn: ds.Days[day]})
	}
}

func TestFeaturesIgnoreFutureData(t *testing.T) {
	clean, corrupted := syntheticMarket(300), syntheticMarket(300)
	corruptFrom(corrupted, 281)
	rule := smallConfig().Universe
	want, got := Extract(market.NewView(clean, 280), rule), Extract(market.NewView(corrupted, 280), rule)
	if len(want.Codes) != sampleStocks || !reflect.DeepEqual(want, got) {
		t.Fatalf("features changed with future data (%d stocks)", len(want.Codes))
	}
	if reflect.DeepEqual(want.Rows, Extract(market.NewView(corrupted, 285), rule).Rows) {
		t.Fatal("corruption had no visible effect, the test proves nothing")
	}
}

func TestValueFeaturesCompareWithOneYearEarlier(t *testing.T) {
	history := []market.Valuation{{Date: 20190103, Book: 50, Earnings: 1}, {Date: 20190110, Book: 80, Earnings: 8}, {Date: 20190117, Book: 90, Earnings: 9}, {Date: 20200115, Book: 100, Earnings: 15}}
	got := valueFeatures(history, 20200110, 200)
	for i, want := range []float64{0.5, 0.15, 0.05, 1.25} {
		if math.Abs(got[i]-want) > 1e-12 {
			t.Fatalf("got %v", got)
		}
	}
	if got := valueFeatures(history[3:], 20200110, 200); math.IsNaN(got[1]) || !math.IsNaN(got[2]) || !math.IsNaN(got[3]) {
		t.Fatalf("a stock without last year's data: got %v", got)
	}
	for _, value := range valueFeatures(history, 20200116, 200) {
		if !math.IsNaN(value) {
			t.Fatal("stale valuations were used")
		}
	}
}

func TestValuationPublishedTodayIsNotVisible(t *testing.T) {
	ds := syntheticMarket(300)
	in := ds.Instruments["1101"]
	in.Valuations = []market.Valuation{{Date: ds.Days[279], Book: 1}, {Date: ds.Days[280], Book: 2}}
	if got := market.NewView(ds, 280).ValuationsBeforeToday("1101"); len(got) != 1 || got[0].Book != 1 {
		t.Fatalf("got %v", got)
	}
}

func TestMarginFeaturesNeedYesterdaysBalance(t *testing.T) {
	ds := syntheticMarket(300)
	in := ds.Instruments["1101"]
	for _, day := range []int{255, 260, 265, 270, 275, 280} {
		in.Margins = append(in.Margins, market.Margin{Date: ds.Days[day], Long: float64(day) * 100, Short: 2750, Limit: 1e5})
	}
	issued := 1e6
	got := marginFeatures(market.NewView(ds, 280), "1101", issued)
	want := []float64{0.0275, 0.002, 0.275, 0.1}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	for _, value := range marginFeatures(market.NewView(ds, 295), "1101", issued) {
		if !math.IsNaN(value) {
			t.Fatal("stale balances were used")
		}
	}
}

func TestTrainingIgnoresDataFromPredictedYear(t *testing.T) {
	clean, corrupted := syntheticMarket(560), syntheticMarket(560)
	firstDayOf2022 := clean.IndexOnOrAfter(20220101)
	corruptFrom(corrupted, firstDayOf2022)
	want, err := Train(clean, smallConfig(), 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Train(corrupted, smallConfig(), 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(want, got) {
		t.Fatal("model for 2022 depends on data from 2022")
	}
}

func TestEarlierYearsModelIgnoresLaterTrainingData(t *testing.T) {
	ds := syntheticMarket(800)
	both, err := Train(ds, smallConfig(), 2022, 2023)
	if err != nil {
		t.Fatal(err)
	}
	alone, err := Train(ds, smallConfig(), 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(both.Members[2022], alone.Members[2022]) {
		t.Fatal("2022 model changed when 2023 was trained too")
	}
}

func TestForwardReturnUsesLastPriceOfDelistedStock(t *testing.T) {
	ds := syntheticMarket(300)
	in := ds.Instruments["1101"]
	in.Bars = in.Bars[:260]
	want := in.Bars[259].Close/in.Bars[250].Close - 1
	if got, ok := forwardReturn(ds, "1101", 250, 270); !ok || math.Abs(got-want) > 1e-9 {
		t.Fatalf("got %v %v want %v", got, ok, want)
	}
	if _, ok := forwardReturn(ds, "1101", 259, 270); ok {
		t.Fatal("return without a later price must be skipped")
	}
}

func TestMissingRevenueIsNeutral(t *testing.T) {
	section := Extract(market.NewView(syntheticMarket(300), 280), smallConfig().Universe)
	column := slices.Index(FeatureNames, "revenue_growth_3")
	for _, row := range section.Rows {
		if row[column] != neutralRank {
			t.Fatalf("missing revenue ranked %v", row[column])
		}
	}
}

func TestRevenueFeatures(t *testing.T) {
	var revenues []market.Revenue
	for month := 202301; month <= 202312; month++ {
		revenues = append(revenues, market.Revenue{Month: month, Amount: 120, YearAgo: 100})
	}
	revenues[11].Amount = 240
	got := revenueFeatures(revenues, 202401, 1560)
	want := []float64{2.4, 1.6, 1.3, 0.3, 1, 1}
	for i := range want {
		if math.Abs(got[i]-want[i]) > 1e-9 {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if stale := revenueFeatures(revenues, 202405, 1560); !math.IsNaN(stale[0]) {
		t.Fatalf("stale revenue used: %v", stale)
	}
}

func TestRanksAverageTiesAndKeepMissingNeutral(t *testing.T) {
	got := Ranks([]float64{3, 1, math.NaN(), 1, 9})
	if want := []float64{0.625, 0.25, 0.5, 0.25, 0.875}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

type fixedRanking [][]string

func (f *fixedRanking) Rank(market.View) []string {
	next := (*f)[0]
	*f = (*f)[1:]
	return next
}

func TestPortfolioKeepsHoldingUntilItFallsBelowKeepRank(t *testing.T) {
	ranking := &fixedRanking{{"A", "B", "C", "D"}, {"C", "D", "A", "B"}, {"C", "D", "B", "A"}}
	portfolio := &Portfolio{Ranker: ranking, Positions: 2, KeepRank: 3, Exposure: 0.8}
	for week, want := range []map[string]float64{{"A": 0.4, "B": 0.4}, {"A": 0.4, "C": 0.4}, {"C": 0.4, "D": 0.4}} {
		if got := portfolio.Targets(market.NewView(&market.Dataset{Days: []market.Date{20240102}}, 0)); !reflect.DeepEqual(got, want) {
			t.Fatalf("week %d: got %v want %v", week, got, want)
		}
	}
}

func TestPortfolioCapsStocksPerIndustry(t *testing.T) {
	ds := &market.Dataset{Days: []market.Date{20240102}, Instruments: map[string]*market.Instrument{}}
	for code, industry := range map[string]string{"A": "半導體業", "B": "半導體業", "C": "航運業", "D": "半導體業", "E": "", "F": "", "G": ""} {
		ds.Instruments[code] = &market.Instrument{Code: code, Industry: industry}
	}
	ranking := &fixedRanking{{"A", "B", "D", "C", "E", "F", "G"}, {"D", "B", "A", "C", "E", "F", "G"}, {"D", "B", "A", "C", "E", "F", "G"}}
	portfolio := &Portfolio{Ranker: ranking, Positions: 5, KeepRank: 3, MaxPerIndustry: 2, Exposure: 1}
	chosen := func() []string { return slices.Sorted(maps.Keys(portfolio.Targets(market.NewView(ds, 0)))) }
	if got, want := chosen(), []string{"A", "B", "C", "E", "F"}; !slices.Equal(got, want) {
		t.Fatalf("unclassified stocks must not be capped: got %v want %v", got, want)
	}
	if got, want := chosen(), []string{"A", "B", "C", "E", "F"}; !slices.Equal(got, want) {
		t.Fatalf("holdings count against the cap: got %v want %v", got, want)
	}
	portfolio.MaxPerIndustry = 0
	if got, want := chosen(), []string{"A", "B", "C", "D", "E"}; !slices.Equal(got, want) {
		t.Fatalf("no cap: got %v want %v", got, want)
	}
}

func TestTranchesTakeTurnsChangingHoldings(t *testing.T) {
	ds := &market.Dataset{Days: []market.Date{20240102}}
	ranking := &fixedRanking{{"A", "B"}, {"C", "A"}, {"C", "A"}, {"C", "A"}}
	portfolio := &Portfolio{Ranker: ranking, Positions: 1, KeepRank: 1, Tranches: 2, Exposure: 0.8, Core: Core{Code: "0050", MaxWeight: 0.2}}
	if !portfolio.DecidesDaily() {
		t.Fatal("tranches need a decision every day")
	}
	for step, want := range []map[string]float64{{"A": 0.8}, {"A": 0.4, "C": 0.4}, {"C": 0.8}} {
		got := portfolio.Targets(market.NewView(ds, 0))
		if math.Abs(got["0050"]-0.2) > 1e-9 {
			t.Fatalf("step %d: core = %v", step, got["0050"])
		}
		delete(got, "0050")
		if len(got) != len(want) {
			t.Fatalf("step %d: got %v want %v", step, got, want)
		}
		for code, weight := range want {
			if math.Abs(got[code]-weight) > 1e-9 {
				t.Fatalf("step %d: got %v want %v", step, got, want)
			}
		}
	}
}

func TestTrendFilterReducesExposureOnlyInWeakMarket(t *testing.T) {
	ds := &market.Dataset{Days: []market.Date{20240102, 20240103, 20240104}, Instruments: map[string]*market.Instrument{
		"0050": {Code: "0050", Bars: []market.Bar{{Open: 1, Close: 10}, {Open: 1, Close: 12}, {Open: 1, Close: 7}}},
	}}
	filter := TrendFilter{Code: "0050", AverageDays: 2, WeakExposure: 0.5}
	if strong, weak := filter.Multiplier(market.NewView(ds, 1)), filter.Multiplier(market.NewView(ds, 2)); strong != 1 || weak != 0.5 {
		t.Fatalf("strong %v weak %v", strong, weak)
	}
}

func TestSavedModelsLoadUnchangedAndRejectOtherFeatures(t *testing.T) {
	models, err := Train(syntheticMarket(560), smallConfig(), 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "models.gob")
	if err := Save(path, models); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil || !reflect.DeepEqual(models, loaded) {
		t.Fatalf("round trip failed: %v", err)
	}
	models.Features = models.Features[1:]
	if err := Save(path, models); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("model with different features was accepted")
	}
	if loaded.Covers(20220101, 20231231) == nil || loaded.Covers(20220101, 20221231) != nil {
		t.Fatal("coverage check is wrong")
	}
}

func TestSeedRangeSplitsModelsWithoutOverlap(t *testing.T) {
	models, err := Train(syntheticMarket(560), smallConfig(), 2022, 2022)
	if err != nil {
		t.Fatal(err)
	}
	all := models.Members[2022]
	first, second := models.SeedRange(0, 1).Members[2022], models.SeedRange(1, 1).Members[2022]
	if len(all) != 4 || !slices.Equal(first, []*gbdt.Model{all[0], all[2]}) || !slices.Equal(second, []*gbdt.Model{all[1], all[3]}) {
		t.Fatalf("got %d, %d and %d models", len(all), len(first), len(second))
	}
}

func TestFrozenModelRanksYearsAfterItsTraining(t *testing.T) {
	ds := syntheticMarket(800)
	models, err := Train(ds, smallConfig(), 2021, 2022)
	if err != nil {
		t.Fatal(err)
	}
	ranker, year, err := models.Frozen()
	if err != nil || year != 2022 {
		t.Fatalf("got year %d, %v", year, err)
	}
	view := market.NewView(ds, ds.IndexOnOrAfter(20230110))
	if got := ranker.Rank(view); len(got) != sampleStocks || !slices.Equal(got, models.rankWith(view, 2022)) {
		t.Fatalf("ranked %d stocks", len(got))
	}
	if _, _, err := (&WalkForward{}).Frozen(); err == nil {
		t.Fatal("empty model accepted")
	}
}

func TestFixedYearUsesOneModelForEveryTestedYear(t *testing.T) {
	early, late := []*gbdt.Model{{Base: 1}}, []*gbdt.Model{{Base: 2}}
	models := &WalkForward{Seeds: 1, Members: map[int][]*gbdt.Model{2016: early, 2017: late}}
	fixed, err := models.FixedYear(2016, 20090105, 20120430)
	if err != nil || fixed.Covers(20090105, 20120430) != nil || len(fixed.Members) != 4 {
		t.Fatalf("got %v, %v", fixed, err)
	}
	for year, members := range fixed.Members {
		if !slices.Equal(members, early) {
			t.Errorf("%d uses another model", year)
		}
	}
	if _, err := models.FixedYear(2015, 20090105, 20120430); err == nil {
		t.Fatal("a missing year was accepted")
	}
}

func TestIdleCashGoesToCoreWithoutLeverage(t *testing.T) {
	for exposure, wantCore := range map[float64]float64{0.7: 0.2, 0.9: 0.1, 1: 0} {
		portfolio := &Portfolio{Ranker: &fixedRanking{{"A", "B"}}, Positions: 2, KeepRank: 2, Exposure: exposure, Core: Core{Code: "0050", MaxWeight: 0.2}}
		targets := portfolio.Targets(market.NewView(&market.Dataset{Days: []market.Date{20240102}}, 0))
		if math.Abs(targets["0050"]-wantCore) > 1e-9 || math.Abs(targets["A"]-exposure/2) > 1e-9 {
			t.Fatalf("exposure %v: %v", exposure, targets)
		}
	}
}

func TestExplainNamesTheGroupThatDrivesTheScore(t *testing.T) {
	ds := syntheticMarket(300)
	momentum := slices.Index(FeatureNames, "return_60")
	models := &WalkForward{Universe: smallConfig().Universe, Seeds: 1, Members: map[int][]*gbdt.Model{2021: {{Trees: []gbdt.Tree{{Nodes: []gbdt.Node{
		{Feature: momentum, Threshold: 0.8, Left: 1, Right: 2}, {Value: 0}, {Value: 1},
	}}}}}}}
	view := market.NewView(ds, 280)
	ranked := models.rankWith(view, 2021)
	best, worst := ranked[0], ranked[len(ranked)-1]
	reasons := models.Explain(view, 2021, []string{best, worst})
	if len(reasons) != 2 || reasons[best][0].Group != "momentum" || reasons[best][0].Score <= 0 || reasons[best][1].Score != 0 {
		t.Fatalf("got %+v", reasons)
	}
	if reasons[worst][0].Score != 0 {
		t.Fatalf("a stock below the threshold got credit: %+v", reasons[worst])
	}
}

func TestEveryFeatureBelongsToExactlyOneGroup(t *testing.T) {
	for _, name := range FeatureNames {
		groups := 0
		for _, group := range featureGroups {
			if slices.ContainsFunc(group.prefixes, func(prefix string) bool { return strings.HasPrefix(name, prefix) }) {
				groups++
			}
		}
		if groups != 1 {
			t.Errorf("%s is in %d groups", name, groups)
		}
	}
}
