package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

func syntheticMarket(from, to market.Date, holidays ...market.Date) *market.Dataset {
	ds := &market.Dataset{Instruments: map[string]*market.Instrument{}}
	for date := from.Time(); market.DateOf(date) <= to; date = date.AddDate(0, 0, 1) {
		if day := market.DateOf(date); date.Weekday() != 0 && date.Weekday() != 6 && !slices.Contains(holidays, day) {
			ds.Days = append(ds.Days, day)
		}
	}
	codes := []string{"0050"}
	for n := range 30 {
		codes = append(codes, fmt.Sprintf("%d", 1101+n))
	}
	for n, code := range codes {
		in := &market.Instrument{Code: code, Name: "測試" + code, Industry: fmt.Sprintf("產業%d", n%8), Shares: []market.ShareCount{{Date: from, Issued: 1e8 * float64(n+1)}}}
		price := 50.0
		for day := range ds.Days {
			price *= 1 + 0.0003 + 0.01*math.Sin(float64(day*(n+3)))
			in.Bars = append(in.Bars, market.Bar{Open: price, High: price, Low: price, Close: price, Turnover: 1e9})
			in.Flows = append(in.Flows, market.Flow{Date: ds.Days[day], Foreign: float64(n * day % 11), Trust: float64(n - day%5)})
		}
		ds.Instruments[code] = in
	}
	return ds
}

func output(t *testing.T, args ...string) string {
	t.Helper()
	file, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stdout
	os.Stdout = file
	err = run(context.Background(), args)
	os.Stdout = original
	if closing := file.Close(); err != nil || closing != nil {
		t.Fatalf("%v: %v %v", args, err, closing)
	}
	text, err := os.ReadFile(file.Name())
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func requireAll(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
}

func requireLabelledReasons(t *testing.T) {
	t.Helper()
	ds, dataErr := archive.Load(defaultDataset)
	models, _, year, modelErr := loadOfficial(defaultModels)
	if err := errors.Join(dataErr, modelErr); err != nil {
		t.Fatal(err)
	}
	reasons := models.Explain(market.NewView(ds, len(ds.Days)-1), year, []string{"1101"})["1101"]
	if len(reasons) == 0 {
		t.Fatal("no reasons were given")
	}
	for _, reason := range reasons {
		if groupLabels[reason.Group] == "" {
			t.Errorf("%s has no label", reason.Group)
		}
	}
}

func TestJourneyFromTrainingToFirstPaperOrders(t *testing.T) {
	t.Chdir(t.TempDir())
	save := func(to market.Date) {
		ds := syntheticMarket(20210104, to, 20261225, 20270101)
		if err := archive.Save(defaultDataset, ds); err != nil {
			t.Fatal(err)
		}
	}
	save(20261228)
	requireAll(t, output(t, "train", "-from-year", "2023", "-to-year", "2025"), "已訓練 2023～2025 年的模型，每年 60 個")
	requireAll(t, output(t, "backtest", "-from", "2023-01-01"), "【選股模型】2023-01-02 ～ 2024-12-31", "結論：", "贏過 0050 的機率", unseenOutcome)
	if rule := output(t, "backtest", "-from", "2023-01-01", "-strategy", "rule"); strings.Contains(rule, unseenOutcome) {
		t.Errorf("the outcome of the model is shown for another strategy:\n%s", rule)
	}
	requireAll(t, output(t, "backtest", "-from", "2023-01-01", "-cash", "30萬"), "期初 300000 元")
	requireAll(t, output(t, "backtest", "-from", "2024-07-01", "-tranches", "5", "-industry-cap", "3"), "【選股模型】2024-07-01 ～ 2024-12-31", "結論：")
	requireAll(t, output(t, "robustness", "-from", "2023-01-01"), "只用第 16～20 個種子", "整段期間：", "結論：", unseenOutcome)

	before := output(t, "paper")
	requireAll(t, before, "模擬交易 2026-12-25 ～ 2026-12-28", "第一天只決定要買什麼", "模擬賣出 0 檔、買進 11 檔", "- 投入比重：目標約 ", "下次：2026-12-31（週四）晚上 8 點後", "模擬交易第一天", "現金：1000000 元", "目前持股：0 檔", "成交紀錄：0 筆", "主要加分：", "買進 0050", unseenOutcome, marketAwareTitle, "還沒有新版模型，這次不計算", "選股能力：", "還沒有結果，要等第一個換股日之後 21 個交易日")
	if orders := strings.Count(before, "  買進 "); orders != 11 {
		t.Errorf("planned %d buys, want 10 stocks and 0050\n%s", orders, before)
	}
	requireLabelledReasons(t)
	save(20261229)
	after := output(t, "paper")
	requireAll(t, after, "目前持股：11 檔", "　賺賠 ", "成交紀錄：11 筆", "2026-12-29 買進 0050", "這週還沒結束，先不換股", "不用買賣：", "- 真錢：還不能放", "- 正常嗎：不到 1 週，還看不出來", "如果現在全部賣出")
	if planned, filled := tradedCodes(before), tradedCodes(after); !slices.Equal(planned, filled) {
		t.Errorf("planned %v but filled %v", planned, filled)
	}
	requireAll(t, output(t, "train", "-market-aware", "-from-year", "2025", "-to-year", "2025"), "存到 "+defaultMarketAwareModels)
	requireAll(t, output(t, "train", "-market-aware", "-from-year", "2024", "-to-year", "2024", "-out", "aware.gob"), "存到 aware.gob")
	aware := output(t, "backtest", "-from", "2024-01-01", "-models", "aware.gob")
	requireAll(t, aware, "【看得到市況的新版模型】", marketAwareOutcome)
	if strings.Contains(aware, unseenOutcome) {
		t.Errorf("the record of the current model is shown for the new one:\n%s", aware)
	}
	if err := run(context.Background(), []string{"backtest", "-market-aware", "-strategy", "rule"}); err == nil || !strings.Contains(err.Error(), "-strategy model") {
		t.Errorf("another strategy accepted the new model: %v", err)
	}
	requireAll(t, output(t, "train", "-market-aware", "-from-year", "2024", "-to-year", "2025"), "存到 "+defaultMarketAwareModels)
	requireAll(t, output(t, "backtest", "-from", "2024-01-01", "-market-aware"), "【看得到市況的新版模型】", "【選股模型（現行版）】", "【0050 含息】", "| 2024-01-01 ～ 2024-12-31 | 新版 | 現行版 | 0050 |", "| 最大回撤 | ", marketAwareOutcome)
	requireAll(t, output(t, "robustness", "-from", "2024-01-01", "-market-aware"), marketAwareOutcome)
	requireAll(t, output(t, "compare", "-base", "aware.gob", "-models", "aware.gob", "-from", "2024-01-01", "-to", "2024-12-31"), "| 全部 | +0.00（t 0.0） | 沒有股票 |", "| 2024 年 | ", "結論：平常範圍分不出差別，冷門股資料太少，無法判斷")
	if err := run(context.Background(), []string{"compare", "-base", "aware.gob", "-models", "aware.gob"}); err == nil || !strings.Contains(err.Error(), "沒有涵蓋") {
		t.Errorf("years without a model were compared: %v", err)
	}
	if err := run(context.Background(), []string{"paper", "-models", "aware.gob"}); err == nil || !strings.Contains(err.Error(), "-market-aware-models aware.gob") {
		t.Errorf("the official record accepted the new model: %v", err)
	}
	save(20261228)
	requireAll(t, output(t, "paper"), "目前市況：0050 ", "新版的目標持股：", "（10 檔裡有 ", "到 2027-12-28 滿 12 個月後判斷一次", "選股能力要大於 0 而且高於現行版", "換版不代表可以投入真錢")
	save(20270104)
	requireAll(t, output(t, "paper"), "報酬：新版 ", "最大回撤：新版 ", "2027-01-04", "- 輸贏：開始到現在模擬 ", "- 這週：模擬 ", "- 最大回撤（從最高點跌下來的幅度）：模擬 ", "試跑進度：至少要到 2027-03-28 才滿 3 個月", "| 每週到這天為止 | 現行版 | 新版（觀察） | 0050 | 現行版減 0050 | 新版減 0050 |", "| 開始到現在 | ", "| 2026-12-31 | ", "| 2027-01-04（這週還沒結束） | ", "最大回撤：", anchoredTitle, "目標：大公司 ", "大空頭保險現在", standingsTitle, "| 現行版（正式） | ", "| 原本的有保險版 | ", "| 新版，看多數股票減碼 | ", candidateName, originalsNote, "| "+candidateName+" | ", "同曝險 0050（把股票全部換成等額的 0050）的報酬：", "保險到現在", "到 2027-12-31 滿 12 個月後判斷，沒過再到 2028-12-31 判斷最後一次，條件中途不改", "決策封存：已在開盤前封存 0 天的決策", breadthTitle, "兩種做法結論不同的日子累計 ")
	if official := output(t, "paper"); strings.Contains(official, "另一次試算") {
		t.Errorf("official record is marked as a trial:\n%s", official)
	}
	requireAll(t, output(t, "paper", "-from", "2026-12-30"), "從 2026-12-30 才開始的另一次試算")
	if err := saveReport("reports", backupNote, 20270105); err != nil {
		t.Fatal(err)
	}
	if late, err := os.ReadFile("reports/2027-01-04.txt"); err != nil || !strings.HasPrefix(string(late), backupNote+"\n注意：還沒有 2027-01-05（週二）的行情，這份報告只算到 2027-01-04") {
		t.Errorf("the report hides that the latest day is missing: %v\n%s", err, late)
	}
	if err := saveReport("reports", "", 20270104); err != nil {
		t.Fatal(err)
	}
	if saved, err := os.ReadFile("reports/2027-01-04.txt"); err != nil || !strings.HasSuffix(output(t, "paper"), string(saved)) {
		t.Errorf("saved report differs: %v\n%s", err, saved)
	}
	save(20270329)
	requireAll(t, output(t, "paper"), "試跑進度：已滿 3 個月", "週平均：現行版 ", "%　新版 ")
	save(20270104)
	for line := range strings.Lines(output(t, "paper")) {
		if fields := strings.Fields(line); len(fields) > 2 && (fields[1] == "買進" || fields[1] == "賣出") && fields[0] != "2026-12-29" && fields[0] != "2027-01-04" {
			t.Errorf("traded outside the weekly schedule: %s", line)
		}
	}
}

func TestHaltedHoldingIsMarkedInThePaperReport(t *testing.T) {
	ds := syntheticMarket(20261201, 20261231)
	bars := ds.Instruments["1101"].Bars
	previous := bars[len(bars)-2].Close
	bars[len(bars)-1] = market.Bar{}
	result := backtest.Result{Next: map[string]float64{}, Holdings: []backtest.Holding{{Code: "1101", Units: 10, Price: previous, Cost: 100}, {Code: "1102", Units: 10, Price: 50, Cost: 100}}}
	var out strings.Builder
	printAccount(&out, ds, result, nil, false)
	printOrders(&out, ds, plannedOrders(ds, result, backtest.Config{MinTradeRate: minTradeRate}), 60)
	if got := strings.Count(out.String(), haltedNote); got != 2 {
		t.Fatalf("the halted stock should be marked once as a holding and once as an order, got %d\n%s", got, out.String())
	}
}

func TestUnfilledOrdersAndDelistingsAreExplained(t *testing.T) {
	ds := syntheticMarket(20261201, 20270108)
	result := backtest.Result{
		Unfilled: []backtest.Unfilled{
			{Date: 20261229, Code: "1101", AtLimit: true}, {Date: 20270104, Code: "1102", AtLimit: true},
			{Date: 20270105, Code: "1103", Selling: true, AtLimit: true}, {Date: 20270105, Code: "1104", Selling: true},
		},
		Settlements: []backtest.Settlement{{Date: 20270106, Code: "1105", Cash: 1234}},
	}
	var out strings.Builder
	printAccount(&out, ds, result, nil, false)
	requireAll(t, out.String(), "2027-01-04 買進 1102 測試1102　開盤就漲停", "2027-01-05 賣出 1103 測試1103　開盤就跌停", "賣出 1104 測試1104　當天沒有成交，可能停牌", "每個交易日開盤都會再試", "2027-01-06 下市結清 1105 測試1105　收回 1234 元")
	if strings.Contains(out.String(), "1101") {
		t.Errorf("an old unfilled order is still listed:\n%s", out.String())
	}
	result.Unfilled, result.Settlements = nil, nil
	out.Reset()
	printAccount(&out, ds, result, nil, false)
	if strings.Contains(out.String(), "沒成交") {
		t.Errorf("nothing was unfilled:\n%s", out.String())
	}
}

func TestLongPaperReportsKeepOnlyTheRecentPart(t *testing.T) {
	ds := syntheticMarket(20261228, 20270326)
	result := backtest.Result{Fills: []backtest.Fill{{Date: 20261229, Code: "1101", Units: 10, Price: 50}, {Date: 20270322, Code: "1102", Units: 10, Price: 50}}}
	for _, day := range ds.Days {
		result.Curve = append(result.Curve, backtest.Point{Date: day, Equity: 100})
	}
	report := func(all bool) string {
		var out strings.Builder
		printWeeks(&out, result, result, nil, all)
		printAccount(&out, ds, result, nil, all)
		return out.String()
	}
	short, full := report(false), report(true)
	requireAll(t, short, "| 2027-02-05 |", "| 2027-03-26 |", "| 開始到現在 |", "只列最近 8 週，更早的 5 週用 bin/stockbt paper -all 看", "成交紀錄：共 2 筆，只列最近 28 天的 1 筆，全部用 bin/stockbt paper -all 看", "2027-03-22 買進 1102")
	for _, old := range []string{"| 2027-01-29 |", "2026-12-29 買進 1101"} {
		if strings.Contains(short, old) {
			t.Errorf("%q should be left out of\n%s", old, short)
		}
		requireAll(t, full, old)
	}
	requireAll(t, full, "成交紀錄：2 筆\n")
	if strings.Contains(full, "只列最近") {
		t.Errorf("nothing is left out of the full report:\n%s", full)
	}
}

func tradedCodes(report string) []string {
	var codes []string
	for line := range strings.Lines(report) {
		fields := strings.Fields(line)
		if at := slices.Index(fields, "買進"); at >= 0 && at+1 < len(fields) && !slices.Contains(codes, fields[at+1]) {
			codes = append(codes, fields[at+1])
		}
	}
	slices.Sort(codes)
	return codes
}
