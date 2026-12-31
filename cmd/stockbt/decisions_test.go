package main

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

func sealingWorkspace(t *testing.T) func(day market.Date) *market.Dataset {
	t.Helper()
	t.Chdir(t.TempDir())
	dataUntil := func(day market.Date) *market.Dataset { return syntheticMarket(20230102, day, 20261225, 20270101) }
	if err := archive.Save(defaultDataset, dataUntil(20261231)); err != nil {
		t.Fatal(err)
	}
	output(t, "train", "-from-year", "2025", "-to-year", "2025")
	output(t, "train", "-market-aware", "-from-year", "2025", "-to-year", "2025")
	return dataUntil
}

func seal(t *testing.T, ds *market.Dataset, now market.Date) string {
	t.Helper()
	outcome, err := sealDecisions(ds, decisionFolder, evening(now))
	if err != nil {
		t.Fatal(err)
	}
	return outcome
}

func TestDecisionsAreSealedOnceBeforeTheNextOpen(t *testing.T) {
	dataUntil := sealingWorkspace(t)
	requireAll(t, seal(t, dataUntil(20261230), 20261231), "2026-12-30 的決策沒有封存")
	requireAll(t, seal(t, dataUntil(20261231), 20270101), "2026-12-31 的決策已封存，共 5 種做法")
	body, err := os.ReadFile(decisionBook{decisionFolder}.path(20261231))
	if err != nil {
		t.Fatal(err)
	}
	requireAll(t, seal(t, dataUntil(20261231), 20270101), "之前已封存，不覆蓋")
	var decisions []decision
	if err := json.Unmarshal(body, &decisions); err != nil {
		t.Fatal(err)
	}
	at := slices.IndexFunc(decisions, func(d decision) bool { return d.Strategy == candidateStrategy })
	if at < 0 || len(decisions[at].Orders) == 0 || len(decisions[at].Targets) == 0 || decisions[at].Cash != initialCash {
		t.Fatalf("the main candidate was not sealed with its first orders: %+v", decisions)
	}
	requireAll(t, seal(t, dataUntil(20270104), 20270104), "2027-01-04 的決策已封存")
	if record, err := (decisionBook{decisionFolder}).load(); err != nil || len(record.days) != 2 {
		t.Errorf("loaded %v: %v", record, err)
	}
	if err := os.WriteFile(decisionBook{decisionFolder}.path(20261231), append(body, ' '), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := (decisionBook{decisionFolder}).load(); err == nil || !strings.Contains(err.Error(), "2026-12-31 的決策在封存後被改過") {
		t.Errorf("a changed decision was accepted: %v", err)
	}
}

func TestRemovingALedgerEntryIsNoticed(t *testing.T) {
	folder := t.TempDir()
	book := decisionBook{folder}
	for _, day := range []market.Date{20261231, 20270104, 20270105} {
		record, err := book.load()
		if err != nil {
			t.Fatal(err)
		}
		if err := book.save(day, []decision{{Strategy: officialStrategy}}, record, evening(day), []string{"a", "b", "c", "d"}); err != nil {
			t.Fatal(err)
		}
	}
	path := folder + "/" + decisionLedger
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitAfter(string(text), "\n")
	if err := os.WriteFile(path, []byte(strings.Join(slices.Delete(lines, 2, 3), "")), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := book.load(); err == nil || !strings.Contains(err.Error(), "在 2027-01-05 之前被改過") {
		t.Errorf("a missing entry was accepted: %v", err)
	}
}

type fixedTargets map[string]float64

func (f fixedTargets) Targets(market.View) map[string]float64 { return f }

func TestSealedTargetsWinOverRecomputedOnes(t *testing.T) {
	ds := syntheticMarket(20261201, 20261231)
	record := &decisionRecord{
		days:      map[market.Date]map[string]decision{20261231: {officialStrategy: {Targets: map[string]float64{"1101": 0.5}}}},
		revisions: map[string]string{},
	}
	strategy := record.follow(officialStrategy, fixedTargets{"1102": 0.5})
	last := len(ds.Days) - 1
	if got := strategy.Targets(market.NewView(ds, last)); got["1101"] != 0.5 || len(got) != 1 {
		t.Errorf("traded %v", got)
	}
	if got := strategy.Targets(market.NewView(ds, last-1)); got["1102"] != 0.5 {
		t.Errorf("a day without a sealed decision used %v", got)
	}
	var out strings.Builder
	record.print(&out)
	requireAll(t, out.String(), "2026-12-31 現行版（正式）：1101 封存 50.0%、重算 0.0%，1102 封存 0.0%、重算 50.0%", "紀錄仍照封存的計算")
}

func TestCandidateMustAlsoBeatTheMatchedIndexAndShowSkill(t *testing.T) {
	index, better := versionOf(0, 100, 90, 110).result, versionOf(0, 100, 95, 120).result
	passing := observation{better, index, better, index}
	skilled := func(value float64) []model.SelectionWeek {
		return []model.SelectionWeek{{Known: 20270201, Excess: value}}
	}
	for name, test := range map[string]struct {
		trial candidateTrial
		want  string
	}{
		"passes":         {candidateTrial{passing, index, skilled(0.01)}, "2027-12-28 的判斷：符合全部條件"},
		"only defensive": {candidateTrial{passing, versionOf(0, 100, 95, 130).result, skilled(0.01)}, "不符合，因為沒有贏過同曝險的 0050"},
		"no skill":       {candidateTrial{passing, index, skilled(-0.01)}, "不符合，因為新版的選股能力沒有大於 0"},
	} {
		if got := judgeTwice(better, candidateRule, test.trial.failuresOn); !strings.Contains(got, test.want) {
			t.Errorf("%s: %s", name, got)
		}
	}
}

func TestNextDecisionStartsFromTheSealedHoldings(t *testing.T) {
	ds := syntheticMarket(20261201, 20270108, 20261225, 20270101)
	first, last := ds.IndexOnOrAfter(20261231), len(ds.Days)-1
	revised := fixedRanker{"1102", "1101", "1103"}
	for name, build := range map[string]func() backtest.Strategy{
		"official": func() backtest.Strategy {
			return &model.Portfolio{Ranker: revised, Positions: 1, KeepRank: 3, Exposure: 0.8}
		},
		"candidate": func() backtest.Strategy {
			return &model.AnchoredPortfolio{Ranker: revised, IndexSize: 50, GiantShare: 1, Positions: 1, KeepRank: 3, SwingDays: 5, MaxSwingRatio: 0.9}
		},
	} {
		record := &decisionRecord{
			days:      map[market.Date]map[string]decision{20261231: {officialStrategy: {Targets: map[string]float64{"1101": 0.5}, Held: []string{"1101"}}}},
			revisions: map[string]string{},
		}
		strategy := record.follow(officialStrategy, build())
		strategy.Targets(market.NewView(ds, first))
		if got := strategy.Targets(market.NewView(ds, last)); got["1101"] == 0 || got["1102"] != 0 {
			t.Errorf("%s: a holding still ranked high enough was replaced: %v", name, got)
		}
	}
}

func TestSealedDecisionKeepsTheHeldPicks(t *testing.T) {
	dataUntil := sealingWorkspace(t)
	seal(t, dataUntil(20261231), 20270101)
	record, err := (decisionBook{decisionFolder}).load()
	if err != nil {
		t.Fatal(err)
	}
	for name, made := range record.days[20261231] {
		if len(made.Held) == 0 {
			t.Errorf("%s was sealed without its picks", name)
		}
		for _, code := range made.Held {
			if made.Targets[code] == 0 {
				t.Errorf("%s holds %s without a target", name, code)
			}
		}
	}
}

func TestFailedDecisionLeavesTheLedgerReadable(t *testing.T) {
	book := decisionBook{t.TempDir()}
	record, err := book.load()
	if err != nil {
		t.Fatal(err)
	}
	blocker := book.path(20261231)
	if err := os.Mkdir(blocker, 0o755); err != nil {
		t.Fatal(err)
	}
	save := func() error {
		return book.save(20261231, []decision{{Strategy: officialStrategy}}, record, evening(20261231), []string{"a", "b", "c", "d"})
	}
	if save() == nil {
		t.Fatal("writing over a folder succeeded")
	}
	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	if record, err = book.load(); err != nil || len(record.days) != 0 {
		t.Fatalf("the ledger lists a decision that was never written: %v", err)
	}
	if err := save(); err != nil {
		t.Fatal(err)
	}
	if record, err = book.load(); err != nil || len(record.days) != 1 {
		t.Errorf("retrying did not work: %v", err)
	}
}
