package main

import (
	"crypto/sha256"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	currentModel    = "current"
	newerModel      = "newer"
	scoreLedger     = "index.csv"
	marketOpenHour  = 9
	ledgerColumns   = 7
	scoreColumns    = 5
	fingerprintSize = 12
)

var (
	ledgerHeader = []string{"day", "saved_at", "sha256", "current_model", "newer_model", "program", "candidates"}
	scoreHeader  = []string{"model", "rank", "code", "name", "score"}
)

type scorebook struct{ folder string }

type savedDay struct {
	day        market.Date
	savedAt    time.Time
	candidates int
	ranked     map[string][]string
}

type scoreSource struct {
	name, file string
	models     *model.WalkForward
	year       int
}

func nextTradingDay(day market.Date) market.Date {
	return market.DateOf(nearestTradingDay(market.DateOf(day.Time().AddDate(0, 0, 1)), 1))
}

func nextOpen(day market.Date) time.Time {
	next := nextTradingDay(day).Time()
	return time.Date(next.Year(), next.Month(), next.Day(), marketOpenHour, 0, 0, 0, taipei)
}

func (b scorebook) path(day market.Date) string {
	return filepath.Join(b.folder, day.String()+".csv")
}

func (b scorebook) save(ds *market.Dataset, sources []scoreSource, now time.Time) (string, error) {
	view := market.NewView(ds, len(ds.Days)-1)
	day := view.Date()
	saved, err := b.load()
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(saved, func(item savedDay) bool { return item.day == day }) {
		return fmt.Sprintf("%s 的評分之前已存檔，不覆蓋", day), nil
	}
	if !now.Before(nextOpen(day)) {
		return fmt.Sprintf("%s 的評分沒有存檔：下一個交易日已經開盤，事後補的不算事前評分。不用補救，每天晚上 8 點後執行就會存", day), nil
	}
	rows, candidates := [][]string{scoreHeader}, 0
	fingerprints := map[string]string{}
	for _, item := range sources {
		scores := item.models.ScoresOf(view, item.year)
		candidates = max(candidates, len(scores))
		for i, score := range scores {
			rows = append(rows, []string{item.name, strconv.Itoa(i + 1), score.Code, ds.Instruments[score.Code].Name, strconv.FormatFloat(score.Value, 'f', 6, 64)})
		}
		if fingerprints[item.name], err = fileFingerprint(item.file); err != nil {
			return "", err
		}
	}
	text, err := csvText(rows)
	if err != nil {
		return "", err
	}
	entry, err := csvText([][]string{{
		day.String(), now.In(taipei).Format(time.RFC3339), fingerprintOf([]byte(text)),
		fingerprints[currentModel], fingerprints[newerModel], programVersion(), strconv.Itoa(candidates),
	}})
	if err != nil {
		return "", err
	}
	if len(saved) == 0 {
		header, err := csvText([][]string{ledgerHeader})
		if err != nil {
			return "", err
		}
		entry = header + entry
	}
	if err := os.MkdirAll(b.folder, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(b.path(day), []byte(text), 0o644); err != nil {
		return "", fmt.Errorf("評分存檔失敗：%w", err)
	}
	if err := appendText(filepath.Join(b.folder, scoreLedger), entry); err != nil {
		return "", fmt.Errorf("評分存檔失敗：%w", err)
	}
	return fmt.Sprintf("%s 的評分已存檔，共 %d 檔候選股票", day, candidates), nil
}

func (b scorebook) load() ([]savedDay, error) {
	entries, err := readCSV(filepath.Join(b.folder, scoreLedger), ledgerColumns)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("讀取評分存檔的目錄失敗：%w", err)
	}
	var days []savedDay
	for _, entry := range entries {
		item, err := b.loadDay(entry)
		if err != nil {
			return nil, err
		}
		days = append(days, item)
	}
	return days, nil
}

func (b scorebook) loadDay(entry []string) (savedDay, error) {
	day, dayErr := market.ParseDate(entry[0])
	savedAt, timeErr := time.Parse(time.RFC3339, entry[1])
	candidates, countErr := strconv.Atoi(entry[6])
	if err := errors.Join(dayErr, timeErr, countErr); err != nil {
		return savedDay{}, fmt.Errorf("評分存檔的目錄有看不懂的內容：%w", err)
	}
	body, err := os.ReadFile(b.path(day))
	if err != nil {
		return savedDay{}, fmt.Errorf("讀取 %s 的評分失敗：%w", day, err)
	}
	if fingerprintOf(body) != entry[2] {
		return savedDay{}, fmt.Errorf("%s 的評分在存檔後被改過，請從備份還原", day)
	}
	rows, err := readCSV(b.path(day), scoreColumns)
	if err != nil {
		return savedDay{}, err
	}
	item := savedDay{day: day, savedAt: savedAt, candidates: candidates, ranked: map[string][]string{}}
	for _, row := range rows {
		item.ranked[row[0]] = append(item.ranked[row[0]], row[2])
	}
	return item, nil
}

type archivedRanker struct {
	saved map[market.Date][]string
	live  model.Ranker
}

func newArchivedRanker(days []savedDay, name string, live model.Ranker) archivedRanker {
	ranker := archivedRanker{map[market.Date][]string{}, live}
	for _, item := range days {
		ranker.saved[item.day] = item.ranked[name]
	}
	return ranker
}

func (r archivedRanker) Rank(view market.View) []string {
	if ranked := r.saved[view.Date()]; len(ranked) > 0 {
		return ranked
	}
	return r.live.Rank(view)
}

func fingerprintOf(body []byte) string { return fmt.Sprintf("%x", sha256.Sum256(body)) }

func fileFingerprint(file string) (string, error) {
	body, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	return fingerprintOf(body)[:fingerprintSize], nil
}

func programVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	version := ""
	for _, setting := range info.Settings {
		switch {
		case setting.Key == "vcs.revision":
			version = setting.Value[:min(fingerprintSize, len(setting.Value))]
		case setting.Key == "vcs.modified" && setting.Value == "true":
			version += "-modified"
		}
	}
	return version
}

func csvText(rows [][]string) (string, error) {
	var text strings.Builder
	writer := csv.NewWriter(&text)
	err := writer.WriteAll(rows)
	return text.String(), err
}

func readCSV(path string, columns int) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = columns
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s：%w", path, err)
	}
	return rows[min(1, len(rows)):], nil
}

func appendText(path, text string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = file.WriteString(text)
	return errors.Join(err, file.Close())
}
