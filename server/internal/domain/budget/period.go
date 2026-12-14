package budget

import (
	"errors"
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

func ParseMonth(s string) (Month, error) { return Month{}, errors.New("not implemented") }

func MonthOf(d time.Time) Month { return Month{} }

func (m Month) String() string { return "" }

func (m Month) First() time.Time { return time.Time{} }

func (m Month) Last() time.Time { return time.Time{} }

func (m Month) Days() int { return 0 }

func (m Month) Prev() Month { return Month{} }

func (m Month) Next() Month { return Month{} }

func (m Month) Before(o Month) bool { return false }

// Week is an ISO 8601 week (Monday start).
type Week struct {
	Year int
	Week int
}

func ParseWeek(s string) (Week, error) { return Week{}, errors.New("not implemented") }

func WeekOf(d time.Time) Week { return Week{} }

func (w Week) String() string { return "" }

// Start is the Monday of the week.
func (w Week) Start() time.Time { return time.Time{} }

// End is the Sunday of the week (inclusive).
func (w Week) End() time.Time { return time.Time{} }
