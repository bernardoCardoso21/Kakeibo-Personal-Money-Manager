package budget

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

var (
	ErrInvalidMonth = errors.New("budget: month must be YYYY-MM")
	ErrInvalidWeek  = errors.New("budget: week must be an existing ISO week YYYY-Www")
)

// Month is a calendar month. Dates in this package are calendar dates at 00:00 UTC.
type Month struct {
	Year  int
	Month time.Month
}

func ParseMonth(s string) (Month, error) {
	if len(s) != 7 || s[4] != '-' {
		return Month{}, ErrInvalidMonth
	}
	y, okY := digits(s[:4])
	m, okM := digits(s[5:])
	if !okY || !okM || m < 1 || m > 12 {
		return Month{}, ErrInvalidMonth
	}
	return Month{Year: y, Month: time.Month(m)}, nil
}

func MonthOf(d time.Time) Month { return Month{Year: d.Year(), Month: d.Month()} }

func (m Month) String() string { return fmt.Sprintf("%04d-%02d", m.Year, int(m.Month)) }

func (m Month) First() time.Time { return time.Date(m.Year, m.Month, 1, 0, 0, 0, 0, time.UTC) }

func (m Month) Last() time.Time { return m.First().AddDate(0, 1, -1) }

func (m Month) Days() int { return m.Last().Day() }

func (m Month) Prev() Month { return MonthOf(m.First().AddDate(0, -1, 0)) }

func (m Month) Next() Month { return MonthOf(m.First().AddDate(0, 1, 0)) }

func (m Month) Before(o Month) bool {
	return m.Year < o.Year || (m.Year == o.Year && m.Month < o.Month)
}

// Week is an ISO 8601 week (Monday start).
type Week struct {
	Year int
	Week int
}

func ParseWeek(s string) (Week, error) {
	if len(s) != 8 || s[4] != '-' || s[5] != 'W' {
		return Week{}, ErrInvalidWeek
	}
	y, okY := digits(s[:4])
	n, okN := digits(s[6:])
	if !okY || !okN || n < 1 {
		return Week{}, ErrInvalidWeek
	}
	w := Week{Year: y, Week: n}
	if WeekOf(w.Start()) != w {
		return Week{}, ErrInvalidWeek
	}
	return w, nil
}

func WeekOf(d time.Time) Week {
	y, w := d.ISOWeek()
	return Week{Year: y, Week: w}
}

func (w Week) String() string { return fmt.Sprintf("%04d-W%02d", w.Year, w.Week) }

// Start is the Monday of the week. January 4 is always in ISO week 1.
func (w Week) Start() time.Time {
	jan4 := time.Date(w.Year, time.January, 4, 0, 0, 0, 0, time.UTC)
	offset := (int(jan4.Weekday()) + 6) % 7
	return jan4.AddDate(0, 0, -offset+7*(w.Week-1))
}

// End is the Sunday of the week (inclusive).
func (w Week) End() time.Time { return w.Start().AddDate(0, 0, 6) }

func digits(s string) (int, bool) {
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, false
		}
	}
	n, err := strconv.Atoi(s)
	return n, err == nil
}
