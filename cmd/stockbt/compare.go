package main

import (
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/archive"
	"github.com/jyunlion/stock_analysis/internal/market"
	"github.com/jyunlion/stock_analysis/internal/model"
)

const (
	clearT          = 2.0
	fewWeeksForT    = 26
	usualRangeLabel = "平常範圍"
	quietRangeLabel = "冷門股"
)

type skillGap struct {
	mean, t float64
	weeks   int
}

type skillRow struct {
	name         string
	usual, quiet skillGap
}

func compare(args []string) error {
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	dataset := flags.String("data", defaultDataset, "資料檔")
	baseFiles := flags.String("base", defaultMarketAwareModels, "原本的模型檔，多批種子以逗號分隔")
	candidateFiles := flags.String("models", "", "要比較的模型檔，批數與順序要和 -base 相同，以逗號分隔")
	fromText := flags.String("from", "2016-01-01", "起始日期")
	toText := flags.String("to", "2021-12-31", "結束日期，20 日報酬也只算到這一天")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *candidateFiles == "" {
		return errors.New("請用 -models 指定要比較的模型檔")
	}
	bases, candidates := strings.Split(*baseFiles, ","), strings.Split(*candidateFiles, ",")
	if len(bases) != len(candidates) {
		return fmt.Errorf("-base 有 %d 個檔案，-models 有 %d 個，兩邊要一樣多才能一批一批對照", len(bases), len(candidates))
	}
	from, to, err := parseRange(*fromText, *toText)
	if err != nil {
		return err
	}
	if err := checkSeal(to, false); err != nil {
		return err
	}
	ds, err := archive.Load(*dataset)
	if err != nil {
		return unreadable("資料檔", "bin/stockbt build", err)
	}
	fmt.Fprintf(os.Stderr, "計算 %d 批模型中，六年約需 1 分鐘\n", len(bases))
	batches := make([][]model.RankingWeek, len(bases))
	for i := range bases {
		if batches[i], err = rankingGap(ds, bases[i], candidates[i], from, to); err != nil {
			return err
		}
	}
	if len(batches[0]) == 0 {
		return fmt.Errorf("%s ～ %s 之間沒有滿 %d 個交易日的換股週，請拉長期間", from, to, model.SelectionDays)
	}
	printSkillRows(skillRows(batches), from, to)
	return nil
}

func rankingGap(ds *market.Dataset, baseFile, candidateFile string, from, to market.Date) ([]model.RankingWeek, error) {
	var measured [2][]model.RankingWeek
	for i, file := range []string{baseFile, candidateFile} {
		models, err := readModels(file)
		if err != nil {
			return nil, err
		}
		if err := models.Covers(from, to); err != nil {
			return nil, fmt.Errorf("%s 沒有涵蓋 %s ～ %s 的每一年，請縮短期間或換模型檔：%w", file, from, to, err)
		}
		measured[i] = model.RankingSkill(ds, models, from, to)
	}
	gaps := measured[1]
	for i, base := range measured[0] {
		gaps[i].Usual -= base.Usual
		gaps[i].Quiet -= base.Quiet
	}
	return gaps, nil
}

func skillRows(batches [][]model.RankingWeek) []skillRow {
	pooled := make([]model.RankingWeek, len(batches[0]))
	for i := range pooled {
		pooled[i] = batches[0][i]
		pooled[i].Usual, pooled[i].Quiet = 0, 0
		for _, batch := range batches {
			pooled[i].Usual += batch[i].Usual / float64(len(batches))
			pooled[i].Quiet += batch[i].Quiet / float64(len(batches))
		}
	}
	rows := []skillRow{measureSkill("全部", pooled)}
	if len(batches) > 1 {
		for i, batch := range batches {
			rows = append(rows, measureSkill(fmt.Sprintf("第 %d 批種子", i+1), batch))
		}
	}
	for first := 0; first < len(pooled); {
		year, end := int(pooled[first].Decided)/10000, first
		for end < len(pooled) && int(pooled[end].Decided)/10000 == year {
			end++
		}
		rows = append(rows, measureSkill(fmt.Sprintf("%d 年", year), pooled[first:end]))
		first = end
	}
	return rows
}

func measureSkill(name string, weeks []model.RankingWeek) skillRow {
	var usual, quiet []float64
	for _, week := range weeks {
		if week.HasUsual {
			usual = append(usual, week.Usual*100)
		}
		if week.HasQuiet {
			quiet = append(quiet, week.Quiet*100)
		}
	}
	return skillRow{name: name, usual: gapOf(usual), quiet: gapOf(quiet)}
}

func gapOf(values []float64) skillGap {
	mean, t := model.MeanWithT(values)
	return skillGap{mean: mean, t: t, weeks: len(values)}
}

func (g skillGap) String() string {
	switch {
	case g.weeks == 0:
		return "沒有股票"
	case g.weeks < fewWeeksForT:
		return fmt.Sprintf("%+.2f", g.mean)
	default:
		return fmt.Sprintf("%+.2f（t %.1f）", g.mean, g.t)
	}
}

func printSkillRows(rows []skillRow, from, to market.Date) {
	fmt.Printf("每 %d 個交易日的報酬差（百分點），-models 減 -base，%s ～ %s，%d 週\n", model.SelectionDays, from, to, max(rows[0].usual.weeks, rows[0].quiet.weeks))
	fmt.Printf("名次越前面權重越大，只算前一半；冷門股是每天成交 500 萬～2,000 萬元的股票\n\n")
	fmt.Printf("| 期間 | %s | %s |\n|---|---|---|\n", usualRangeLabel, quietRangeLabel)
	for _, row := range rows {
		fmt.Printf("| %s | %s | %s |\n", row.name, row.usual, row.quiet)
	}
	fmt.Printf("\n結論：%s\n", skillVerdict(rows[0]))
	fmt.Println("這只回答評分有沒有變準，要不要採用仍看扣掉成本後的報酬與最大回撤")
}

func skillVerdict(all skillRow) string {
	var parts []string
	for _, item := range []struct {
		label string
		gap   skillGap
	}{{usualRangeLabel, all.usual}, {quietRangeLabel, all.quiet}} {
		parts = append(parts, item.label+describeGap(item.gap))
	}
	return strings.Join(parts, "，")
}

func describeGap(gap skillGap) string {
	switch {
	case gap.weeks < fewWeeksForT:
		return "資料太少，無法判斷"
	case math.Abs(gap.t) < clearT:
		return "分不出差別"
	case gap.t > 0:
		return "明顯變準"
	default:
		return "明顯變差"
	}
}
