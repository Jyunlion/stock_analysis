package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"html/template"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jyunlion/stock_analysis/internal/backtest"
	"github.com/jyunlion/stock_analysis/internal/market"
)

//go:embed daily.html
var dailyTemplate string

type pageData struct {
	Headline, Day, Updated, Late string
	Start                        string
	Figures                      []figure
	Chart                        []chartDay
	Groups                       []groupRow
	Average                      groupRow
	Holdings                     []holdingRow
	Cash                         string
	Skills                       []pageSkill
	SavedDays, Candidates        int
	SavedAt                      string
}

type figure struct {
	Label, Value, Detail string
	Sign                 string
}

type chartDay struct {
	Day      string  `json:"day"`
	Official float64 `json:"official"`
	Index    float64 `json:"index"`
	Low      float64 `json:"low"`
	High     float64 `json:"high"`
}

type groupRow struct{ Name, Return, Sign, Drawdown, Next string }

type holdingRow struct{ Name, Code, Price, Today, TodaySign, Profit, ProfitSign string }

type pageSkill struct{ Label, Current, Newer, Days string }

func percent(value float64) string { return fmt.Sprintf("%+.2f%%", value*100) }

func signOf(value float64) string {
	switch rounded := math.Round(value * 10_000); {
	case rounded > 0:
		return "up"
	case rounded < 0:
		return "down"
	}
	return "flat"
}

func thousands(value float64) string {
	digits := fmt.Sprintf("%.0f", math.Abs(value))
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	text := strings.Join(append([]string{digits}, parts...), ",")
	if value <= -0.5 {
		return "-" + text
	}
	return text
}

func headline(mine, reference float64) string {
	gap := shownGap(mine, reference)
	switch {
	case gap > 0:
		return fmt.Sprintf("目前贏 0050，多 %.2f 個百分點", gap)
	case gap < 0:
		return fmt.Sprintf("目前輸 0050，差 %.2f 個百分點", -gap)
	}
	return "目前和 0050 一樣"
}

func newPageData(ds *market.Dataset, record dailyRecord, now time.Time, target market.Date) pageData {
	curve := record.official.Curve
	last := len(curve) - 1
	mine, reference := backtest.Measure(record.official), backtest.Measure(record.baseline)
	today := 0.0
	if last > 0 {
		today = curve[last].Equity/curve[last-1].Equity - 1
	}
	data := pageData{
		Headline: headline(mine.TotalReturn, reference.TotalReturn),
		Day:      dayWithWeekday(curve[last].Date.Time()),
		Updated:  now.In(taipei).Format("2006-01-02 15:04"),
		Late:     strings.TrimSpace(latePageNote(curve[last].Date, target)),
		Figures: []figure{
			{"模擬資產", thousands(curve[last].Equity) + " 元", "從 " + thousands(record.official.InitialCash) + " 元開始", ""},
			{"最近一天", percent(today), fmt.Sprintf("%s 元", thousands(curve[last].Equity-curve[max(0, last-1)].Equity)), signOf(today)},
			{"開始到現在", percent(mine.TotalReturn), "0050 " + percent(reference.TotalReturn), signOf(mine.TotalReturn)},
			{"最大回撤", fmt.Sprintf("%.2f%%", mine.MaxDrawdown*100), fmt.Sprintf("0050 %.2f%%", reference.MaxDrawdown*100), ""},
		},
		Cash: thousands(record.official.Cash),
	}
	if len(record.official.Holdings) == 0 && record.official.Cash == record.official.InitialCash {
		data.Headline = "還沒開始買"
		data.Start = fmt.Sprintf("%s 開盤第一次成交，那天之後才有輸贏。", nextTradingDay(curve[last].Date))
	}
	for day, point := range curve {
		low, high := math.Inf(1), math.Inf(-1)
		for _, item := range record.groups {
			low, high = min(low, growth(item.result, day)), max(high, growth(item.result, day))
		}
		data.Chart = append(data.Chart, chartDay{point.Date.String(), growth(record.official, day), growth(record.baseline, day), low, high})
	}
	drawdowns := 0.0
	for _, item := range record.groups {
		value, drawdown := growth(item.result, last), backtest.Measure(item.result).MaxDrawdown
		drawdowns += drawdown / float64(len(record.groups))
		data.Groups = append(data.Groups, groupRow{item.name, percent(value), signOf(value), fmt.Sprintf("%.2f%%", drawdown*100), nextTrade(curve[last].Date, item.weekday).String()})
	}
	average := record.groupAverage(last)
	data.Average = groupRow{"五組平均", percent(average), signOf(average), fmt.Sprintf("%.2f%%", drawdowns*100), ""}
	view := market.NewView(ds, len(ds.Days)-1)
	for _, held := range record.official.Holdings {
		change, profit := 0.0, held.Units*held.Price/held.Cost-1
		if closes, ok := view.AdjustedCloses(held.Code, 2); ok {
			change = closes[1]/closes[0] - 1
		}
		data.Holdings = append(data.Holdings, holdingRow{ds.Instruments[held.Code].Name, held.Code, fmt.Sprintf("%.2f", held.Price), percent(change), signOf(change),
			fmt.Sprintf("%s 元（%s）", thousands(held.Units*held.Price-held.Cost), percent(profit)), signOf(profit)})
	}
	for _, skill := range record.skills {
		data.Skills = append(data.Skills, describeSkill(skill))
	}
	if count := len(record.saved); count > 0 {
		latest := record.saved[count-1]
		data.SavedDays, data.Candidates, data.SavedAt = count, latest.candidates, latest.savedAt.In(taipei).Format("2006-01-02 15:04")
	}
	return data
}

func latePageNote(latest, target market.Date) string {
	if day, missing := missingDay(latest, target); missing {
		return fmt.Sprintf("還沒有 %s的行情，以下只算到 %s", day, latest)
	}
	return ""
}

func describeSkill(skill skillRecord) pageSkill {
	row := pageSkill{Label: fmt.Sprintf("之後 %d 個交易日", skill.horizon), Current: "還沒有", Newer: "還沒有"}
	if skill.days == 0 {
		row.Days = "還沒有評分存檔"
		if skill.firstKnown > 0 {
			row.Days = fmt.Sprintf("第一個結果在 %s", skill.firstKnown)
		}
		return row
	}
	row.Current = percent(skill.current)
	if skill.hasNewer {
		row.Newer = percent(skill.newer)
	}
	row.Days = fmt.Sprintf("%d 天，約等於 %d 段不重疊的期間", skill.days, 1+(skill.days-1)/skill.horizon)
	return row
}

func writeDailyPage(path string, data pageData) error {
	page, err := template.New("daily").Parse(dailyTemplate)
	if err != nil {
		return err
	}
	var body bytes.Buffer
	if err := page.Execute(&body, data); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body.Bytes(), 0o644)
}
