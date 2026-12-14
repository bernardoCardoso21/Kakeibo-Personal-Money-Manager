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

func Percent(savedCents, targetCents int64) float64 { return 0 }

func Remaining(savedCents, targetCents int64) int64 { return 0 }

func RequiredPerMonth(today, deadline time.Time, savedCents, targetCents int64) int64 { return 0 }

func CheckContribution(currentCents, deltaCents int64, archived bool) error { return nil }
