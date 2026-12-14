package goal

import (
	"errors"
	"time"
)

var (
	ErrZeroAmount = errors.New("contribution amount must not be zero")
	ErrBelowZero  = errors.New("goal total would go below zero")
	ErrArchived   = errors.New("archived goals only accept withdrawals")
)

func Percent(savedCents, targetCents int64) float64 {
	return float64(savedCents) / float64(targetCents) * 100
}

func Remaining(savedCents, targetCents int64) int64 {
	return max(0, targetCents-savedCents)
}

// RequiredPerMonth spreads the remaining amount over the calendar months from today's month
// through the deadline's month inclusive (ADR-0008). A deadline in the past counts as one month.
func RequiredPerMonth(today, deadline time.Time, savedCents, targetCents int64) int64 {
	remaining := Remaining(savedCents, targetCents)
	months := int64((deadline.Year()-today.Year())*12 + int(deadline.Month()) - int(today.Month()) + 1)
	if months < 1 {
		months = 1
	}
	q, r := remaining/months, remaining%months
	if r > 0 {
		q++
	}
	return q
}

func CheckContribution(currentCents, deltaCents int64, archived bool) error {
	switch {
	case deltaCents == 0:
		return ErrZeroAmount
	case archived && deltaCents > 0:
		return ErrArchived
	case deltaCents < 0 && currentCents+deltaCents < 0:
		return ErrBelowZero
	}
	return nil
}
