package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	decisionFolder    = "data/paper/decisions"
	decisionLedger    = "index.csv"
	decisionColumns   = 8
	noticeableWeight  = 0.005
	officialStrategy  = "official"
	newerStrategy     = "newer"
	candidateStrategy = "candidate"
	insuredStrategy   = "insured-original"
	plainStrategy     = "uninsured-original"
)

var (
	decisionHeader = []string{"day", "saved_at", "sha256", "previous_entry", "dataset", "current_model", "newer_model", "program"}
	strategyNames  = map[string]string{
		officialStrategy: "現行版（正式）", newerStrategy: "新版", candidateStrategy: candidateName,
		insuredStrategy: insuredName, plainStrategy: plainName,
	}
)

type decision struct {
	Strategy string             `json:"strategy"`
	Targets  map[string]float64 `json:"targets"`
	Orders   []sealedOrder      `json:"orders"`
	Holdings []sealedHolding    `json:"holdings"`
	Cash     float64            `json:"cash"`
	Held     []string           `json:"held"`
}

type sealedOrder struct {
	Code  string  `json:"code"`
	Units float64 `json:"units"`
	Price float64 `json:"price"`
}

type sealedHolding struct {
	Code  string  `json:"code"`
	Units float64 `json:"units"`
	Price float64 `json:"price"`
}

type decisionBook struct{ folder string }

type decisionRecord struct {
	days      map[market.Date]map[string]decision
	lastEntry string
	revisions map[string]string
}

func (b decisionBook) path(day market.Date) string {
	return filepath.Join(b.folder, day.String()+".json")
}

func (b decisionBook) load() (*decisionRecord, error) {
	record := &decisionRecord{days: map[market.Date]map[string]decision{}, revisions: map[string]string{}}
	entries, err := readCSV(filepath.Join(b.folder, decisionLedger), decisionColumns)
	if errors.Is(err, fs.ErrNotExist) {
		return record, nil
	}
	if err != nil {
		return nil, fmt.Errorf("讀取決策封存的目錄失敗：%w", err)
	}
	for _, entry := range entries {
		day, err := market.ParseDate(entry[0])
		if err != nil {
			return nil, fmt.Errorf("決策封存的目錄有看不懂的內容：%w", err)
		}
		if entry[3] != record.lastEntry {
			return nil, fmt.Errorf("決策封存的目錄在 %s 之前被改過，請從備份還原", day)
		}
		body, err := os.ReadFile(b.path(day))
		if err != nil {
			return nil, fmt.Errorf("讀取 %s 的決策失敗：%w", day, err)
		}
		if fingerprintOf(body) != entry[2] {
			return nil, fmt.Errorf("%s 的決策在封存後被改過，請從備份還原", day)
		}
		var decisions []decision
		if err := json.Unmarshal(body, &decisions); err != nil {
			return nil, fmt.Errorf("%s 的決策格式不對：%w", day, err)
		}
		record.days[day] = map[string]decision{}
		for _, item := range decisions {
			record.days[day][item.Strategy] = item
		}
		record.lastEntry = entryFingerprint(entry)
	}
	return record, nil
}

func entryFingerprint(entry []string) string { return fingerprintOf([]byte(strings.Join(entry, ","))) }

func (b decisionBook) save(day market.Date, decisions []decision, record *decisionRecord, now time.Time, fingerprints []string) error {
	body, err := json.MarshalIndent(decisions, "", " ")
	if err != nil {
		return err
	}
	entry := append([]string{day.String(), now.In(taipei).Format(time.RFC3339), fingerprintOf(body), record.lastEntry}, fingerprints...)
	rows := [][]string{entry}
	if len(record.days) == 0 {
		rows = [][]string{decisionHeader, entry}
	}
	text, err := csvText(rows)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(b.folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(b.path(day), body, 0o644); err != nil {
		return err
	}
	return appendText(filepath.Join(b.folder, decisionLedger), text)
}

type paperPlan struct {
	name   string
	config backtest.Config
	build  func() backtest.Strategy
}

func paperPlans(latest market.Date, official, newer model.Ranker) []paperPlan {
	config := paperConfig(paperFrom, latest)
	plans := []paperPlan{{officialStrategy, config, func() backtest.Strategy { return model.NewPortfolio(official) }}}
	if newer == nil {
		return plans
	}
	plans = append(plans, paperPlan{newerStrategy, config, func() backtest.Strategy { return model.NewPortfolio(newer) }})
	if latest >= candidateFrom {
		plans = append(plans, paperPlan{candidateStrategy, candidateConfig(config), func() backtest.Strategy { return model.NewInsuredPortfolio(newer) }})
	}
	config.Limits = anchoredLimits()
	return append(plans,
		paperPlan{insuredStrategy, config, func() backtest.Strategy { return model.NewInsuredPortfolio(newer) }},
		paperPlan{plainStrategy, config, func() backtest.Strategy { return model.NewAnchoredPortfolio(newer) }})
}

func sealDecisions(ds *market.Dataset, folder string, now time.Time) (string, error) {
	latest := ds.Days[len(ds.Days)-1]
	if latest < paperFrom {
		return "", nil
	}
	book := decisionBook{folder}
	record, err := book.load()
	if err != nil {
		return "", err
	}
	if _, sealed := record.days[latest]; sealed {
		return fmt.Sprintf("%s 的決策之前已封存，不覆蓋", latest), nil
	}
	if !now.Before(nextOpen(latest)) {
		return fmt.Sprintf("%s 的決策沒有封存：下一個交易日已經開盤，事後補的不算事前決策", latest), nil
	}
	_, official, _, err := loadOfficial(defaultModels)
	if err != nil {
		return "", err
	}
	newer, err := loadNewer(defaultMarketAwareModels)
	if err != nil {
		return "", err
	}
	var decisions []decision
	for _, plan := range paperPlans(latest, model.Memoize(official), newer.memoized()) {
		strategy := plan.build()
		result, err := backtest.Run(ds, record.follow(plan.name, strategy), plan.config)
		if err != nil {
			return "", err
		}
		decisions = append(decisions, decisionOf(ds, plan, result, strategy))
	}
	fingerprints, err := inputFingerprints(ds, newer != nil)
	if err != nil {
		return "", err
	}
	if err := book.save(latest, decisions, record, now, fingerprints); err != nil {
		return "", fmt.Errorf("決策封存失敗：%w", err)
	}
	return fmt.Sprintf("%s 的決策已封存，共 %d 種做法", latest, len(decisions)), nil
}

func inputFingerprints(ds *market.Dataset, hasNewer bool) ([]string, error) {
	content, err := archive.Fingerprint(ds)
	if err != nil {
		return nil, err
	}
	files := []string{defaultModels, defaultMarketAwareModels}
	if !hasNewer {
		files = files[:1]
	}
	values := []string{content[:fingerprintSize], "", ""}
	for i, file := range files {
		if values[i+1], err = fileFingerprint(file); err != nil {
			return nil, err
		}
	}
	return append(values, programVersion()), nil
}

func decisionOf(ds *market.Dataset, plan paperPlan, result backtest.Result, strategy backtest.Strategy) decision {
	made := decision{Strategy: plan.name, Targets: result.Next, Cash: result.Cash}
	for _, item := range plannedOrders(ds, result, plan.config) {
		made.Orders = append(made.Orders, sealedOrder{item.code, item.units, item.price})
	}
	for _, held := range result.Holdings {
		made.Holdings = append(made.Holdings, sealedHolding{held.Code, held.Units, held.Price})
	}
	if keeper, ok := strategy.(holdingKeeper); ok {
		made.Held = keeper.Held()
	}
	return made
}

type holdingKeeper interface {
	Held() []string
	Hold(codes []string)
}

type sealedStrategy struct {
	name   string
	inner  backtest.Strategy
	record *decisionRecord
}

func (r *decisionRecord) follow(name string, inner backtest.Strategy) backtest.Strategy {
	return sealedStrategy{name, inner, r}
}

func (s sealedStrategy) Targets(view market.View) map[string]float64 {
	recomputed := s.inner.Targets(view)
	sealed, ok := s.record.days[view.Date()][s.name]
	if !ok {
		return recomputed
	}
	if change := describeRevision(sealed.Targets, recomputed); change != "" {
		s.record.revisions[view.Date().String()+" "+strategyNames[s.name]] = change
	}
	if keeper, ok := s.inner.(holdingKeeper); ok && sealed.Held != nil {
		keeper.Hold(sealed.Held)
	}
	return sealed.Targets
}

func describeRevision(sealed, recomputed map[string]float64) string {
	codes := maps.Clone(sealed)
	if codes == nil {
		codes = map[string]float64{}
	}
	maps.Copy(codes, recomputed)
	var changes []string
	for _, code := range slices.Sorted(maps.Keys(codes)) {
		if (sealed[code] > 0) != (recomputed[code] > 0) || math.Abs(sealed[code]-recomputed[code]) > noticeableWeight {
			changes = append(changes, fmt.Sprintf("%s 封存 %.1f%%、重算 %.1f%%", code, sealed[code]*100, recomputed[code]*100))
		}
	}
	return strings.Join(changes, "，")
}

func (r *decisionRecord) print(out io.Writer) {
	write := func(format string, values ...any) { _, _ = fmt.Fprintf(out, format, values...) }
	write("\n決策封存：已在開盤前封存 %d 天的決策，模擬在換股日照封存的目標買賣\n", len(r.days))
	if len(r.days) == 0 {
		return
	}
	if len(r.revisions) == 0 {
		write("  用最新資料重算，目標都和封存時相同\n")
		return
	}
	write("  資料後來有修正，用最新資料重算的目標和封存時不同，紀錄仍照封存的計算：\n")
	for _, key := range slices.Sorted(maps.Keys(r.revisions)) {
		write("  %s：%s\n", key, r.revisions[key])
	}
}
