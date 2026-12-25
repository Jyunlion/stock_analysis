package market

import (
	"fmt"
	"sort"
)

type Bar struct {
	Open, High, Low, Close float64
	Turnover               float64
	Trades                 float64
	BidVolume, AskVolume   float64
}

func (b Bar) Traded() bool { return b.Open > 0 && b.Close > 0 }

type Action struct {
	Date      Date
	PrevClose float64
	Reference float64
}

func (a Action) UnitMultiplier() float64 { return a.PrevClose / a.Reference }

type ShareCount struct {
	Date   Date
	Issued float64
}

type Flow struct {
	Date                   Date
	Foreign, Trust, Dealer float64
}

type Valuation struct {
	Date           Date
	Book, Earnings float64
}

type Margin struct {
	Date               Date
	Long, Short, Limit float64
}

type Revenue struct {
	Month       int
	Amount      float64
	YearAgo     float64
	AvailableOn Date
}

type Instrument struct {
	Code       string
	Name       string
	Industry   string
	FirstDay   int
	Bars       []Bar
	Actions    []Action
	Shares     []ShareCount
	Flows      []Flow
	Margins    []Margin
	Revenues   []Revenue
	Valuations []Valuation
	DelistedOn Date
}

func (in *Instrument) BarAt(day int) (Bar, bool) {
	i := day - in.FirstDay
	if i < 0 || i >= len(in.Bars) {
		return Bar{}, false
	}
	return in.Bars[i], true
}

func (in *Instrument) IsCommonStock() bool {
	return len(in.Code) == 4 && in.Code[0] != '0' && in.Code[:2] != "91"
}

func (in *Instrument) IsETF() bool { return len(in.Code) >= 4 && in.Code[:2] == "00" }

func (in *Instrument) ActionOn(date Date) (Action, bool) {
	i := sort.Search(len(in.Actions), func(i int) bool { return in.Actions[i].Date >= date })
	if i < len(in.Actions) && in.Actions[i].Date == date {
		return in.Actions[i], true
	}
	return Action{}, false
}

func (in *Instrument) IssuedOn(date Date) float64 {
	i := sort.Search(len(in.Shares), func(i int) bool { return in.Shares[i].Date > date }) - 1
	if i < 0 {
		return 0
	}
	return in.Shares[i].Issued
}

type Dataset struct {
	Days        []Date
	Instruments map[string]*Instrument
}

func (ds *Dataset) IndexOnOrAfter(date Date) int {
	return sort.Search(len(ds.Days), func(i int) bool { return ds.Days[i] >= date })
}

func (ds *Dataset) IndexOnOrBefore(date Date) int {
	return sort.Search(len(ds.Days), func(i int) bool { return ds.Days[i] > date }) - 1
}

func (ds *Dataset) Validate() error {
	for i := 1; i < len(ds.Days); i++ {
		if ds.Days[i] <= ds.Days[i-1] {
			return fmt.Errorf("days not strictly increasing at %s", ds.Days[i])
		}
	}
	for code, in := range ds.Instruments {
		for i, action := range in.Actions {
			if action.PrevClose <= 0 || action.Reference <= 0 {
				return fmt.Errorf("%s has invalid action on %s", code, action.Date)
			}
			if i > 0 && action.Date <= in.Actions[i-1].Date {
				return fmt.Errorf("%s actions not strictly increasing at %s", code, action.Date)
			}
		}
		if in.FirstDay < 0 || in.FirstDay+len(in.Bars) > len(ds.Days) {
			return fmt.Errorf("%s bars exceed calendar", code)
		}
	}
	return nil
}

func RevenueAvailableOn(days []Date, month int) (Date, bool) {
	year, m := month/100, month%100+1
	if m == 13 {
		year, m = year+1, 1
	}
	deadline := Date(year*10000 + m*100 + 10)
	i := sort.Search(len(days), func(i int) bool { return days[i] >= deadline })
	if i+1 >= len(days) {
		return 0, false
	}
	return days[i+1], true
}
