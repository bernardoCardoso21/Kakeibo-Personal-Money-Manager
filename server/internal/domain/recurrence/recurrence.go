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

var (
	ErrInvalidFrequency = errors.New("recurrence: unknown frequency")
	ErrInvalidInterval  = errors.New("recurrence: interval must be at least 1")
	ErrInvalidDay       = errors.New("recurrence: dayOfMonth must be 1-31 and only on monthly or yearly rules")
	ErrInvalidWeekday   = errors.New("recurrence: weekday must be 1-7 and only on weekly rules")
	ErrEndBeforeStart   = errors.New("recurrence: endDate is before startDate")
)

// Rule is the schedule part of a recurring rule. DayOfMonth and Weekday are 0 when unset.
type Rule struct {
	Frequency  Frequency
	Interval   int
	DayOfMonth int
	Weekday    int
	Start      time.Time
	End        *time.Time
	Paused     bool
}

func (r Rule) Validate() error { return nil }

func NextOccurrence(r Rule, after time.Time) (time.Time, bool) { return time.Time{}, false }

func OccurrencesBetween(r Rule, from, to time.Time) []time.Time { return nil }
