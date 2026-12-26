package disposition

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jyunlion/stock_analysis/internal/market"
)

const mergeGap = 5

type Event struct {
	Code                   string
	Announced, Start, Last int
}

type notice struct {
	code                string
	announced, from, to market.Date
}

func Parse(body []byte) ([]notice, error) {
	var page struct {
		Fields []string
		Data   [][]any
	}
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, err
	}
	if len(page.Fields) < 7 || page.Fields[1] != "公布日期" || page.Fields[2] != "證券代號" || page.Fields[6] != "處置起迄時間" {
		return nil, fmt.Errorf("unexpected fields %v", page.Fields)
	}
	var notices []notice
	for _, row := range page.Data {
		code := strings.TrimSpace(fmt.Sprint(row[2]))
		if in := (&market.Instrument{Code: code}); !in.IsCommonStock() {
			continue
		}
		from, to, ok := strings.Cut(strings.NewReplacer("~", "～", " ", "").Replace(fmt.Sprint(row[6])), "～")
		if !ok {
			return nil, fmt.Errorf("%s has no period: %v", code, row[6])
		}
		item := notice{code: code}
		for _, field := range []struct {
			target *market.Date
			text   string
		}{{&item.announced, fmt.Sprint(row[1])}, {&item.from, from}, {&item.to, to}} {
			date, err := parseDate(field.text)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", code, err)
			}
			*field.target = date
		}
		notices = append(notices, item)
	}
	return notices, nil
}

func parseDate(text string) (market.Date, error) {
	var year, month, day int
	if _, err := fmt.Sscanf(text, "%d/%d/%d", &year, &month, &day); err != nil {
		return 0, fmt.Errorf("date %q: %w", text, err)
	}
	return market.Date((year+1911)*10000 + month*100 + day), nil
}

func Events(ds *market.Dataset, notices []notice) []Event {
	var events []Event
	latest := map[string]int{}
	slices.SortStableFunc(notices, func(a, b notice) int {
		if a.from != b.from {
			return int(a.from - b.from)
		}
		return strings.Compare(a.code, b.code)
	})
	for _, item := range notices {
		next := Event{Code: item.code, Announced: ds.IndexOnOrBefore(item.announced), Start: ds.IndexOnOrAfter(item.from), Last: ds.IndexOnOrBefore(item.to)}
		if next.Last < next.Start || next.Start >= len(ds.Days) || item.from < ds.Days[0] {
			continue
		}
		if i, seen := latest[item.code]; seen && next.Start-events[i].Last <= mergeGap {
			events[i].Last = max(events[i].Last, next.Last)
			continue
		}
		latest[item.code] = len(events)
		events = append(events, next)
	}
	return events
}

type Window struct {
	Name  string
	Enter func(Event) int
	Exit  func(Event) int
	Cost  float64
}

func Windows() []Window {
	after := func(days int) func(Event) int { return func(e Event) int { return e.Last + 1 + days } }
	return []Window{
		{Name: "甲：處置中回升", Enter: func(e Event) int { return e.Start + 3 }, Exit: after(0), Cost: 0.015},
		{Name: "乙：出關 10 天", Enter: after(0), Exit: after(10), Cost: 0.010},
		{Name: "丙：出關 20 天", Enter: after(0), Exit: after(20), Cost: 0.010},
	}
}

func Excess(ds *market.Dataset, benchmark string, event Event, window Window) (float64, bool) {
	enter, exit := window.Enter(event), window.Exit(event)
	if enter >= exit || exit >= len(ds.Days) {
		return 0, false
	}
	stock := ds.Instruments[event.Code]
	if stock == nil {
		return 0, false
	}
	if _, _, up, ok := quote(ds, stock, enter); !ok || opening(stock, enter) >= up-1e-6 {
		return 0, false
	}
	for ; exit < len(ds.Days); exit++ {
		if open, down, _, ok := quote(ds, stock, exit); ok && open > down+1e-6 {
			return growth(ds, stock, enter, exit) - growth(ds, ds.Instruments[benchmark], enter, exit) - window.Cost, true
		}
	}
	return 0, false
}

func opening(in *market.Instrument, day int) float64 {
	bar, _ := in.BarAt(day)
	return bar.Open
}

func quote(ds *market.Dataset, in *market.Instrument, day int) (open, down, up float64, ok bool) {
	bar, _ := in.BarAt(day)
	if !bar.Traded() {
		return 0, 0, 0, false
	}
	reference := 0.0
	if action, found := in.ActionOn(ds.Days[day]); found {
		reference = action.Reference
	}
	for d := day - 1; d >= in.FirstDay && reference == 0; d-- {
		if previous, _ := in.BarAt(d); previous.Traded() {
			reference = previous.Close
		}
	}
	if reference == 0 {
		return 0, 0, 0, false
	}
	down, up = market.PriceLimits(reference, ds.Days[day], in.IsETF())
	return bar.Open, down, up, true
}

func growth(ds *market.Dataset, in *market.Instrument, enter, exit int) float64 {
	units := 1.0
	for _, action := range in.Actions {
		if action.Date > ds.Days[enter] && action.Date <= ds.Days[exit] {
			units *= action.PrevClose / action.Reference
		}
	}
	return units*opening(in, exit)/opening(in, enter) - 1
}
