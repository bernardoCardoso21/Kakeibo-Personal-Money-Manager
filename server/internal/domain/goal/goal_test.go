package goal_test

import (
	"errors"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/goal"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func TestPercent(t *testing.T) {
	tests := []struct {
		name          string
		saved, target int64
		want          float64
	}{
		{"zero saved", 0, 500000, 0},
		{"twenty percent", 100000, 500000, 20},
		{"half", 250000, 500000, 50},
		{"exactly target", 500000, 500000, 100},
		{"over target is not capped", 750000, 500000, 150},
		{"fractional", 1, 3, 100.0 / 3.0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := goal.Percent(tc.saved, tc.target)
			if diff := got - tc.want; diff > 1e-9 || diff < -1e-9 {
				t.Fatalf("Percent(%d,%d) = %v, want %v", tc.saved, tc.target, got, tc.want)
			}
		})
	}
}

func TestRemaining(t *testing.T) {
	tests := []struct {
		name          string
		saved, target int64
		want          int64
	}{
		{"nothing saved", 0, 500000, 500000},
		{"partially saved", 100000, 500000, 400000},
		{"exactly reached", 500000, 500000, 0},
		{"over target floors at zero", 750000, 500000, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := goal.Remaining(tc.saved, tc.target); got != tc.want {
				t.Fatalf("Remaining(%d,%d) = %d, want %d", tc.saved, tc.target, got, tc.want)
			}
		})
	}
}

func TestRequiredPerMonth(t *testing.T) {
	tests := []struct {
		name          string
		today         time.Time
		deadline      time.Time
		saved, target int64
		want          int64
	}{
		{"japan move, current month inclusive", day(2026, time.December, 14), day(2027, time.April, 1), 100000, 500000, 80000},
		{"same month deadline pays full remaining", day(2026, time.March, 5), day(2026, time.March, 31), 100000, 500000, 400000},
		{"deadline in past pays full remaining", day(2026, time.June, 10), day(2026, time.January, 1), 100000, 500000, 400000},
		{"deadline in past year pays full remaining", day(2026, time.June, 10), day(2024, time.December, 31), 0, 90000, 90000},
		{"nothing remaining", day(2026, time.January, 1), day(2026, time.December, 31), 500000, 500000, 0},
		{"over target nothing remaining", day(2026, time.January, 1), day(2026, time.December, 31), 600000, 500000, 0},
		{"rounds up", day(2026, time.January, 1), day(2026, time.March, 31), 0, 100001, 33334},
		{"exact division does not round up", day(2026, time.January, 1), day(2026, time.March, 31), 0, 90000, 30000},
		{"year boundary", day(2026, time.November, 30), day(2027, time.February, 1), 0, 400000, 100000},
		{"twelve months within a year", day(2026, time.January, 31), day(2026, time.December, 1), 0, 120000, 10000},
		{"leap year february deadline", day(2027, time.December, 31), day(2028, time.February, 29), 0, 300000, 100000},
		{"day of month is irrelevant", day(2026, time.January, 31), day(2026, time.February, 1), 0, 100000, 50000},
		{"huge remaining over one month does not overflow", day(2026, time.May, 1), day(2026, time.May, 20), 0, 1_000_000_000_000_000, 1_000_000_000_000_000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := goal.RequiredPerMonth(tc.today, tc.deadline, tc.saved, tc.target)
			if got != tc.want {
				t.Fatalf("RequiredPerMonth = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestCheckContribution(t *testing.T) {
	tests := []struct {
		name     string
		current  int64
		delta    int64
		archived bool
		want     error
	}{
		{"deposit", 1000, 500, false, nil},
		{"deposit to empty goal", 0, 500, false, nil},
		{"partial withdrawal", 1000, -400, false, nil},
		{"withdraw exact balance", 1000, -1000, false, nil},
		{"withdraw more than saved", 1000, -1001, false, goal.ErrBelowZero},
		{"withdraw from empty goal", 0, -1, false, goal.ErrBelowZero},
		{"zero delta", 1000, 0, false, goal.ErrZeroAmount},
		{"zero delta on archived", 1000, 0, true, goal.ErrZeroAmount},
		{"zero delta checked before below zero", 0, 0, false, goal.ErrZeroAmount},
		{"deposit to archived", 1000, 500, true, goal.ErrArchived},
		{"withdraw from archived", 1000, -400, true, nil},
		{"withdraw full balance from archived", 1000, -1000, true, nil},
		{"withdraw too much from archived", 1000, -1001, true, goal.ErrBelowZero},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := goal.CheckContribution(tc.current, tc.delta, tc.archived)
			if tc.want == nil {
				if got != nil {
					t.Fatalf("got %v, want nil", got)
				}
				return
			}
			if !errors.Is(got, tc.want) {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
