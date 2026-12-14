// Package recurrence computes the occurrence dates of recurring rules (SPEC §4.5).
// Dates are calendar dates at 00:00 UTC.
package recurrence

import (
	"errors"
	"time"
)

type Frequency string

const (
	Daily   Frequency = "daily"
	Weekly  Frequency = "weekly"
	Monthly Frequency = "monthly"
	Yearly  Frequency = "yearly"
)

// MaxInterval keeps occurrences within PostgreSQL's date range and the interval within int32.
const MaxInterval = 1000

var (
	ErrInvalidFrequency = errors.New("recurrence: unknown frequency")
	ErrInvalidInterval  = errors.New("recurrence: interval must be between 1 and 1000")
	ErrInvalidDay       = errors.New("recurrence: dayOfMonth must be 1-31 and only on monthly or yearly rules")
	ErrInvalidWeekday   = errors.New("recurrence: weekday must be 1-7 and only on weekly rules")
	ErrEndBeforeStart   = errors.New("recurrence: endDate is before startDate")
)

// Rule is the schedule part of a recurring rule. DayOfMonth and Weekday are 0 when unset:
// monthly and yearly rules then use Start's day, weekly rules Start's weekday, and yearly rules always Start's month.
// Interval counts from the first occurrence on or after Start.
type Rule struct {
	Frequency  Frequency
	Interval   int
	DayOfMonth int
	Weekday    int
	Start      time.Time
	End        *time.Time
	Paused     bool
}

func (r Rule) Validate() error {
	switch r.Frequency {
	case Daily, Weekly, Monthly, Yearly:
	default:
		return ErrInvalidFrequency
	}
	if r.Interval < 1 || r.Interval > MaxInterval {
		return ErrInvalidInterval
	}
	if r.DayOfMonth != 0 && (r.DayOfMonth < 1 || r.DayOfMonth > 31 || r.Frequency == Daily || r.Frequency == Weekly) {
		return ErrInvalidDay
	}
	if r.Weekday != 0 && (r.Weekday < 1 || r.Weekday > 7 || r.Frequency != Weekly) {
		return ErrInvalidWeekday
	}
	if r.End != nil && r.End.Before(r.Start) {
		return ErrEndBeforeStart
	}
	return nil
}

// NextOccurrence returns the first occurrence strictly after after. ok is false when the rule is paused,
// invalid or has no occurrence left before its end date.
func NextOccurrence(r Rule, after time.Time) (time.Time, bool) {
	if r.Paused || r.Validate() != nil {
		return time.Time{}, false
	}
	first := r.first()
	k := 0
	if !after.Before(first) {
		k = r.periodsBetween(first, after) / r.Interval
	}
	d := r.nth(first, k)
	for !d.After(after) {
		k++
		d = r.nth(first, k)
	}
	if r.End != nil && d.After(*r.End) {
		return time.Time{}, false
	}
	return d, true
}

// OccurrencesBetween returns every occurrence in [from, to], ascending.
func OccurrencesBetween(r Rule, from, to time.Time) []time.Time {
	var out []time.Time
	d, ok := NextOccurrence(r, from.AddDate(0, 0, -1))
	for ok && !d.After(to) {
		out = append(out, d)
		d, ok = NextOccurrence(r, d)
	}
	return out
}

func (r Rule) day() int {
	if r.DayOfMonth != 0 {
		return r.DayOfMonth
	}
	return r.Start.Day()
}

func (r Rule) weekday() int {
	if r.Weekday != 0 {
		return r.Weekday
	}
	return isoWeekday(r.Start)
}

func (r Rule) first() time.Time {
	s := r.Start
	switch r.Frequency {
	case Weekly:
		return s.AddDate(0, 0, (r.weekday()-isoWeekday(s)+7)%7)
	case Monthly:
		if d := clamped(s.Year(), s.Month(), r.day()); !d.Before(s) {
			return d
		}
		return clamped(s.Year(), s.Month()+1, r.day())
	case Yearly:
		if d := clamped(s.Year(), s.Month(), r.day()); !d.Before(s) {
			return d
		}
		return clamped(s.Year()+1, s.Month(), r.day())
	default:
		return s
	}
}

// periodsBetween counts whole periods (days, weeks, months, years) from first to d, d not before first.
func (r Rule) periodsBetween(first, d time.Time) int {
	switch r.Frequency {
	case Weekly:
		return days(first, d) / 7
	case Monthly:
		return (d.Year()-first.Year())*12 + int(d.Month()) - int(first.Month())
	case Yearly:
		return d.Year() - first.Year()
	default:
		return days(first, d)
	}
}

func (r Rule) nth(first time.Time, k int) time.Time {
	n := k * r.Interval
	switch r.Frequency {
	case Weekly:
		return first.AddDate(0, 0, 7*n)
	case Monthly:
		return clamped(first.Year(), first.Month()+time.Month(n), r.day())
	case Yearly:
		return clamped(first.Year()+n, first.Month(), r.day())
	default:
		return first.AddDate(0, 0, n)
	}
}

// clamped is day d of month m (normalised, so month 13 is next January), or the month's last day if shorter.
func clamped(y int, m time.Month, d int) time.Time {
	firstOfMonth := time.Date(y, m, 1, 0, 0, 0, 0, time.UTC)
	last := firstOfMonth.AddDate(0, 1, -1).Day()
	return firstOfMonth.AddDate(0, 0, min(d, last)-1)
}

func isoWeekday(d time.Time) int {
	if w := int(d.Weekday()); w != 0 {
		return w
	}
	return 7
}

func days(a, b time.Time) int { return int(b.Sub(a).Hours() / 24) }
