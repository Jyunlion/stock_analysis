package market

import "sort"

type View struct {
	dataset *Dataset
	day     int
}

func NewView(ds *Dataset, day int) View { return View{dataset: ds, day: day} }

func (v View) Date() Date { return v.dataset.Days[v.day] }

type UniverseRule struct {
	MaxRank           int
	MinMedianTurnover float64
	TurnoverDays      int
	MinHistoryDays    int
}

func DefaultUniverse() UniverseRule {
	return UniverseRule{MinMedianTurnover: 20_000_000, TurnoverDays: 20, MinHistoryDays: 250}
}

func (v View) MarketCap(code string) (float64, bool) {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return 0, false
	}
	bar, ok := in.BarAt(v.day)
	if !ok || !bar.Traded() {
		return 0, false
	}
	issued, ok := v.IssuedShares(code)
	return issued * bar.Close, ok
}

func (v View) Industry(code string) string {
	if in := v.dataset.Instruments[code]; in != nil {
		return in.Industry
	}
	return ""
}

func (v View) IssuedShares(code string) (float64, bool) {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return 0, false
	}
	issued := in.IssuedOn(v.Date())
	return issued, issued > 0
}

func (v View) Universe(rule UniverseRule) []string {
	type ranked struct {
		code string
		cap  float64
	}
	var all []ranked
	for code, in := range v.dataset.Instruments {
		if !in.IsCommonStock() {
			continue
		}
		if value, ok := v.MarketCap(code); ok {
			all = append(all, ranked{code, value})
		}
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].cap != all[j].cap {
			return all[i].cap > all[j].cap
		}
		return all[i].code < all[j].code
	})
	if rule.MaxRank > 0 && len(all) > rule.MaxRank {
		all = all[:rule.MaxRank]
	}
	var codes []string
	for _, item := range all {
		if v.day-v.dataset.Instruments[item.code].FirstDay+1 < rule.MinHistoryDays {
			continue
		}
		if v.MedianTurnover(item.code, rule.TurnoverDays) >= rule.MinMedianTurnover {
			codes = append(codes, item.code)
		}
	}
	return codes
}

func (v View) MedianTurnover(code string, days int) float64 {
	if _, ok := v.dataset.Instruments[code]; !ok || days <= 0 {
		return 0
	}
	values := v.Turnovers(code, days)
	sort.Float64s(values)
	middle := len(values) / 2
	if len(values)%2 == 1 {
		return values[middle]
	}
	return (values[middle-1] + values[middle]) / 2
}

func (v View) Turnovers(code string, days int) []float64 {
	in, ok := v.dataset.Instruments[code]
	if !ok || days <= 0 {
		return nil
	}
	values := make([]float64, days)
	for i := range values {
		bar, _ := in.BarAt(v.day - days + 1 + i)
		values[i] = bar.Turnover
	}
	return values
}

func (v View) DateBefore(tradingDays int) Date { return v.dataset.Days[max(0, v.day-tradingDays)] }

func (v View) AdjustedCloses(code string, count int) ([]float64, bool) {
	in, ok := v.dataset.Instruments[code]
	first := v.day - count + 1
	if !ok || count <= 0 || first < in.FirstDay || v.day >= in.FirstDay+len(in.Bars) {
		return nil, false
	}
	closes := make([]float64, count)
	last := 0.0
	for d := first; d >= in.FirstDay && last == 0; d-- {
		if bar, _ := in.BarAt(d); bar.Traded() {
			last = bar.Close
		}
	}
	if last == 0 {
		return nil, false
	}
	for i := range closes {
		day := first + i
		if i > 0 {
			if action, found := in.ActionOn(v.dataset.Days[day]); found {
				ratio := action.Reference / action.PrevClose
				for j := range i {
					closes[j] *= ratio
				}
				last *= ratio
			}
		}
		if bar, _ := in.BarAt(day); bar.Traded() {
			last = bar.Close
		}
		closes[i] = last
	}
	return closes, true
}

func (v View) Revenues(code string) []Revenue {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return nil
	}
	today := v.Date()
	var available []Revenue
	for _, revenue := range in.Revenues {
		if revenue.AvailableOn <= today {
			available = append(available, revenue)
		}
	}
	return available
}

func (v View) Flows(code string, count int) []Flow {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return nil
	}
	today := v.Date()
	end := sort.Search(len(in.Flows), func(i int) bool { return in.Flows[i].Date > today })
	start := max(0, end-count)
	return append([]Flow(nil), in.Flows[start:end]...)
}

func (v View) ValuationsBeforeToday(code string) []Valuation {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return nil
	}
	today := v.Date()
	end := sort.Search(len(in.Valuations), func(i int) bool { return in.Valuations[i].Date >= today })
	return append([]Valuation(nil), in.Valuations[:end]...)
}

func (v View) MarginsBeforeToday(code string, count int) []Margin {
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return nil
	}
	today := v.Date()
	end := sort.Search(len(in.Margins), func(i int) bool { return in.Margins[i].Date >= today })
	return append([]Margin(nil), in.Margins[max(0, end-count):end]...)
}

func (v View) RecentBars(code string, days int) []Bar {
	bars := make([]Bar, days)
	in, ok := v.dataset.Instruments[code]
	if !ok {
		return bars
	}
	for i := range bars {
		bars[i], _ = in.BarAt(v.day - days + 1 + i)
	}
	return bars
}
