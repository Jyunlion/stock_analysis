package market

import (
	"fmt"
	"time"
)

type Date int

func DateOf(t time.Time) Date {
	return Date(t.Year()*10000 + int(t.Month())*100 + t.Day())
}

func ParseDate(text string) (Date, error) {
	t, err := time.Parse("2006-01-02", text)
	if err != nil {
		return 0, fmt.Errorf("parse date %q: %w", text, err)
	}
	return DateOf(t), nil
}

func (d Date) Time() time.Time {
	n := int(d)
	return time.Date(n/10000, time.Month(n/100%100), n%100, 0, 0, 0, 0, time.UTC)
}

func (d Date) String() string { return d.Time().Format("2006-01-02") }

func (d Date) Compact() string { return d.Time().Format("20060102") }

func (d Date) SameWeek(other Date) bool {
	y1, w1 := d.Time().ISOWeek()
	y2, w2 := other.Time().ISOWeek()
	return y1 == y2 && w1 == w2
}
