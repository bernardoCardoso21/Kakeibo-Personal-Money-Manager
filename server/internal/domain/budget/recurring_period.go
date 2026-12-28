package budget

import (
	"errors"
	"time"
)

type PeriodKind string

const (
	PeriodWeeks PeriodKind = "weeks"
	PeriodMonth PeriodKind = "month"
	PeriodYear  PeriodKind = "year"
)

var ErrPeriodOutOfRange = errors.New("budget: period must fall within years 0001 to 9999")

// RecurringPeriod uses IntervalWeeks and StartWeek only for PeriodWeeks; StartWeek is a Monday.
type RecurringPeriod struct {
	Kind          PeriodKind
	IntervalWeeks int
	StartWeek     time.Time
}

// Containing returns the first and last day of the period that d falls in.
func (p RecurringPeriod) Containing(d time.Time) (from, to time.Time, err error) {
	switch p.Kind {
	case PeriodWeeks:
		from, to = p.weeksContaining(d)
	case PeriodMonth:
		m := MonthOf(d)
		from, to = m.First(), m.Last()
	case PeriodYear:
		from = time.Date(d.Year(), time.January, 1, 0, 0, 0, 0, time.UTC)
		to = from.AddDate(1, 0, -1)
	}
	if from.Year() < 1 || to.Year() > 9999 {
		return time.Time{}, time.Time{}, ErrPeriodOutOfRange
	}
	return from, to, nil
}

func (p RecurringPeriod) weeksContaining(d time.Time) (from, to time.Time) {
	const secondsPerDay = 24 * 60 * 60
	// Not d.Sub: a time.Duration overflows after about 292 years.
	days := int((d.Unix() - p.StartWeek.Unix()) / secondsPerDay)
	length := 7 * p.IntervalWeeks
	index := days / length
	if days%length < 0 {
		index--
	}
	from = p.StartWeek.AddDate(0, 0, index*length)
	return from, from.AddDate(0, 0, length-1)
}
