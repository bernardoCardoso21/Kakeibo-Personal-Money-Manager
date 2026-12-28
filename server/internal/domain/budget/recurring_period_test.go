package budget_test

import (
	"errors"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

func weeks(n int, start time.Time) budget.RecurringPeriod {
	return budget.RecurringPeriod{Kind: budget.PeriodWeeks, IntervalWeeks: n, StartWeek: start}
}

func TestRecurringPeriodContaining(t *testing.T) {
	two := weeks(2, date(2026, 12, 21))
	month := budget.RecurringPeriod{Kind: budget.PeriodMonth}
	year := budget.RecurringPeriod{Kind: budget.PeriodYear}

	tests := []struct {
		name     string
		period   budget.RecurringPeriod
		date     time.Time
		from, to time.Time
	}{
		{"2w first day", two, date(2026, 12, 21), date(2026, 12, 21), date(2027, 1, 3)},
		{"2w last day across the year end", two, date(2027, 1, 3), date(2026, 12, 21), date(2027, 1, 3)},
		{"2w next period", two, date(2027, 1, 4), date(2027, 1, 4), date(2027, 1, 17)},
		{"2w day before the start", two, date(2026, 12, 20), date(2026, 12, 7), date(2026, 12, 20)},
		{"2w exactly one period before", two, date(2026, 12, 7), date(2026, 12, 7), date(2026, 12, 20)},
		{"2w spring clock change", two, date(2027, 3, 28), date(2027, 3, 15), date(2027, 3, 28)},
		{"2w first representable day", two, date(1, 1, 1), date(1, 1, 1), date(1, 1, 14)},
		{"1 week", weeks(1, date(2026, 12, 21)), date(2026, 12, 30), date(2026, 12, 28), date(2027, 1, 3)},
		{"52 weeks", weeks(52, date(2026, 1, 5)), date(2027, 1, 3), date(2026, 1, 5), date(2027, 1, 3)},
		{"month leap February", month, date(2028, 2, 10), date(2028, 2, 1), date(2028, 2, 29)},
		{"month February", month, date(2027, 2, 28), date(2027, 2, 1), date(2027, 2, 28)},
		{"year", year, date(2026, 12, 31), date(2026, 1, 1), date(2026, 12, 31)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, err := tt.period.Containing(tt.date)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !from.Equal(tt.from) || !to.Equal(tt.to) {
				t.Fatalf("got %s to %s, want %s to %s",
					from.Format(time.DateOnly), to.Format(time.DateOnly),
					tt.from.Format(time.DateOnly), tt.to.Format(time.DateOnly))
			}
		})
	}
}

func TestRecurringPeriodContainingOutOfRange(t *testing.T) {
	tests := []struct {
		name   string
		period budget.RecurringPeriod
		date   time.Time
	}{
		{"ends after year 9999", weeks(2, date(2026, 12, 21)), date(9999, 12, 31)},
		{"starts before year 1", weeks(3, date(2026, 12, 21)), date(1, 1, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, _, err := tt.period.Containing(tt.date); !errors.Is(err, budget.ErrPeriodOutOfRange) {
				t.Fatalf("err = %v, want ErrPeriodOutOfRange", err)
			}
		})
	}
}
