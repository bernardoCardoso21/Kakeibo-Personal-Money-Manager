package budget_test

import (
	"math"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

func mo(y int, m time.Month) budget.Month { return budget.Month{Year: y, Month: m} }

func TestBaseBudget(t *testing.T) {
	jan26 := mo(2026, time.January)
	mar26 := mo(2026, time.March)
	dec25 := mo(2025, time.December)
	tests := []struct {
		name     string
		m        budget.Month
		set      []budget.SetBudget
		cents    int64
		source   budget.BaseSource
		inherits *budget.Month
	}{
		{
			name:   "own month",
			m:      mar26,
			set:    []budget.SetBudget{{Month: jan26, Cents: 100000}, {Month: mar26, Cents: 150000}},
			cents:  150000,
			source: budget.SourceSet,
		},
		{
			name:     "inherited from most recent earlier month",
			m:        mo(2026, time.May),
			set:      []budget.SetBudget{{Month: jan26, Cents: 100000}, {Month: mar26, Cents: 150000}},
			cents:    150000,
			source:   budget.SourceInherited,
			inherits: &mar26,
		},
		{
			name:     "inherited across years",
			m:        mo(2027, time.February),
			set:      []budget.SetBudget{{Month: dec25, Cents: 90000}},
			cents:    90000,
			source:   budget.SourceInherited,
			inherits: &dec25,
		},
		{
			name:     "ignores later months",
			m:        mar26,
			set:      []budget.SetBudget{{Month: jan26, Cents: 100000}, {Month: mo(2026, time.June), Cents: 999999}},
			cents:    100000,
			source:   budget.SourceInherited,
			inherits: &jan26,
		},
		{
			name:     "unordered input",
			m:        mo(2026, time.August),
			set:      []budget.SetBudget{{Month: mo(2026, time.June), Cents: 3}, {Month: mar26, Cents: 1}, {Month: mo(2026, time.July), Cents: 4}, {Month: jan26, Cents: 2}, {Month: mo(2026, time.October), Cents: 5}},
			cents:    4,
			source:   budget.SourceInherited,
			inherits: func() *budget.Month { v := mo(2026, time.July); return &v }(),
		},
		{
			name:   "only later months",
			m:      jan26,
			set:    []budget.SetBudget{{Month: mar26, Cents: 150000}},
			cents:  0,
			source: budget.SourceNone,
		},
		{
			name:   "empty",
			m:      jan26,
			set:    nil,
			cents:  0,
			source: budget.SourceNone,
		},
		{
			name:   "explicit zero own month",
			m:      mar26,
			set:    []budget.SetBudget{{Month: jan26, Cents: 100000}, {Month: mar26, Cents: 0}},
			cents:  0,
			source: budget.SourceSet,
		},
		{
			name:     "inherits an explicit zero",
			m:        mo(2026, time.April),
			set:      []budget.SetBudget{{Month: jan26, Cents: 100000}, {Month: mar26, Cents: 0}},
			cents:    0,
			source:   budget.SourceInherited,
			inherits: &mar26,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := budget.BaseBudget(tt.m, tt.set)
			if got.Cents != tt.cents {
				t.Errorf("Cents = %d, want %d", got.Cents, tt.cents)
			}
			if got.Source != tt.source {
				t.Errorf("Source = %q, want %q", got.Source, tt.source)
			}
			switch {
			case tt.inherits == nil && got.InheritedFrom != nil:
				t.Errorf("InheritedFrom = %+v, want nil", *got.InheritedFrom)
			case tt.inherits != nil && got.InheritedFrom == nil:
				t.Errorf("InheritedFrom = nil, want %+v", *tt.inherits)
			case tt.inherits != nil && *got.InheritedFrom != *tt.inherits:
				t.Errorf("InheritedFrom = %+v, want %+v", *got.InheritedFrom, *tt.inherits)
			}
		})
	}
}

func TestBaseBudgetDoesNotMutateInput(t *testing.T) {
	set := []budget.SetBudget{{Month: mo(2026, time.March), Cents: 1}, {Month: mo(2026, time.January), Cents: 2}}
	budget.BaseBudget(mo(2026, time.April), set)
	if set[0].Month != mo(2026, time.March) || set[1].Month != mo(2026, time.January) {
		t.Fatalf("input reordered: %+v", set)
	}
}

func TestEffective(t *testing.T) {
	tests := []struct {
		name        string
		base, extra int64
		want        int64
	}{
		{"with extra", 150000, 20000, 170000},
		{"no extra", 150000, 0, 150000},
		{"no base", 0, 5000, 5000},
		{"both zero", 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.Effective(tt.base, tt.extra); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func sum(xs []int64) int64 {
	var s int64
	for _, x := range xs {
		s += x
	}
	return s
}

func TestDailyBudgets(t *testing.T) {
	tests := []struct {
		name      string
		m         budget.Month
		effective int64
		days      int
		each      int64
		last      int64
	}{
		{"remainder to last day, 31 days", mo(2026, time.January), 100, 31, 3, 10},
		{"zero effective", mo(2026, time.January), 0, 31, 0, 0},
		{"exact division 30 days", mo(2026, time.April), 30000, 30, 1000, 1000},
		{"feb 28 days", mo(2026, time.February), 100000, 28, 3571, 3571 + 100000 - 3571*28},
		{"leap feb 29 days", mo(2024, time.February), 100000, 29, 3448, 3448 + 100000 - 3448*29},
		{"dec 1500 euro", mo(2026, time.December), 150000, 31, 4838, 4838 + 22},
		{"less than days", mo(2026, time.March), 5, 31, 0, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := budget.DailyBudgets(tt.m, tt.effective)
			if len(got) != tt.days {
				t.Fatalf("len = %d, want %d", len(got), tt.days)
			}
			for i := 0; i < tt.days-1; i++ {
				if got[i] != tt.each {
					t.Fatalf("day %d = %d, want %d", i+1, got[i], tt.each)
				}
			}
			if got[tt.days-1] != tt.last {
				t.Errorf("last day = %d, want %d", got[tt.days-1], tt.last)
			}
			if s := sum(got); s != tt.effective {
				t.Errorf("sum = %d, want %d", s, tt.effective)
			}
		})
	}
}

func TestDailyBudgetsExtraIncomeRecomputed(t *testing.T) {
	m := mo(2026, time.November)
	eff := budget.Effective(150000, 20000)
	if eff != 170000 {
		t.Fatalf("Effective = %d, want 170000", eff)
	}
	got := budget.DailyBudgets(m, eff)
	if got[0] != 5666 {
		t.Errorf("daily = %d, want 5666", got[0])
	}
	if got[29] != 5666+170000-5666*30 {
		t.Errorf("last = %d, want %d", got[29], 5666+170000-5666*30)
	}
	if sum(got) != 170000 {
		t.Errorf("sum = %d", sum(got))
	}
}

func TestDailyBudget(t *testing.T) {
	tests := []struct {
		name      string
		d         time.Time
		effective int64
		want      int64
	}{
		{"first day", date(2026, 12, 1), 150000, 4838},
		{"mid month", date(2026, 12, 15), 150000, 4838},
		{"last day includes remainder", date(2026, 12, 31), 150000, 4860},
		{"100 over 31 first", date(2026, 1, 1), 100, 3},
		{"100 over 31 last", date(2026, 1, 31), 100, 10},
		{"feb last day", date(2026, 2, 28), 100000, 100000 - 3571*27},
		{"leap feb 28th not last", date(2024, 2, 28), 100000, 3448},
		{"leap feb last day", date(2024, 2, 29), 100000, 100000 - 3448*28},
		{"30-day month last", date(2026, 4, 30), 10001, 333 + 10001 - 333*30},
		{"zero", date(2026, 4, 30), 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.DailyBudget(tt.d, tt.effective); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRangeBudget(t *testing.T) {
	dec := mo(2026, time.December)
	jan := mo(2027, time.January)
	eff := func(m budget.Month) int64 {
		switch m {
		case dec:
			return 150000
		case jan:
			return 124000
		}
		return 0
	}
	tests := []struct {
		name     string
		from, to time.Time
		want     int64
	}{
		{"whole december equals effective", date(2026, 12, 1), date(2026, 12, 31), 150000},
		{"single day", date(2026, 12, 10), date(2026, 12, 10), 4838},
		{"single last day", date(2026, 12, 31), date(2026, 12, 31), 4860},
		{"crossing month boundary", date(2026, 12, 30), date(2027, 1, 2), 4838 + 4860 + 4000 + 4000},
		{"whole january", date(2027, 1, 1), date(2027, 1, 31), 124000},
		{"month without budget", date(2027, 2, 1), date(2027, 2, 28), 0},
		{"from after to", date(2026, 12, 10), date(2026, 12, 9), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.RangeBudget(tt.from, tt.to, eff); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWeeklyBudget(t *testing.T) {
	dec := mo(2026, time.December)
	jan := mo(2027, time.January)
	eff := func(m budget.Month) int64 {
		switch m {
		case dec:
			return 150000
		case jan:
			return 124000
		}
		return 0
	}
	tests := []struct {
		name string
		w    budget.Week
		want int64
	}{
		{"2026-W53 spans Dec and Jan", budget.Week{Year: 2026, Week: 53}, 3*4838 + 4860 + 3*4000},
		{"2026-W52 inside december", budget.Week{Year: 2026, Week: 52}, 7 * 4838},
		{"2027-W01 inside january", budget.Week{Year: 2027, Week: 1}, 7 * 4000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.WeeklyBudget(tt.w, eff); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
	if tests[0].want != 31374 {
		t.Fatalf("hand computed value drifted: %d", tests[0].want)
	}
}

func TestPercent(t *testing.T) {
	tests := []struct {
		name          string
		spent, budget int64
		want          float64
	}{
		{"half", 500, 1000, 50},
		{"zero spent", 0, 1000, 0},
		{"full", 1000, 1000, 100},
		{"over", 1500, 1000, 150},
		{"fraction", 1, 3, 100.0 / 3},
		{"zero budget", 500, 0, 0},
		{"negative budget", 500, -100, 0},
		{"zero budget zero spent", 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.Percent(tt.spent, tt.budget); math.Abs(got-tt.want) > 1e-9 {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusOf(t *testing.T) {
	tests := []struct {
		name          string
		spent, budget int64
		want          budget.Status
	}{
		{"nothing spent", 0, 1000, budget.StatusOK},
		{"799 of 1000", 799, 1000, budget.StatusOK},
		{"800 of 1000", 800, 1000, budget.StatusWarning},
		{"999 of 1000", 999, 1000, budget.StatusWarning},
		{"1000 of 1000", 1000, 1000, budget.StatusOver},
		{"1001 of 1000", 1001, 1000, budget.StatusOver},
		{"far over", 5000, 1000, budget.StatusOver},
		{"small budget 79 of 100", 79, 100, budget.StatusOK},
		{"small budget 80 of 100", 80, 100, budget.StatusWarning},
		{"zero budget nothing spent", 0, 0, budget.StatusOK},
		{"zero budget spent", 1, 0, budget.StatusOver},
		{"negative budget spent", 100, -50, budget.StatusOver},
		{"negative budget nothing spent", 0, -50, budget.StatusOK},
		{"huge warning does not overflow", 2_000_000_000_000_000_000, 2_400_000_000_000_000_000, budget.StatusWarning},
		{"huge ok does not overflow", 1_900_000_000_000_000_000, 2_400_000_000_000_000_000, budget.StatusOK},
		{"max budget just under", math.MaxInt64 - 1, math.MaxInt64, budget.StatusWarning},
		{"huge budget only, a third spent", 1_000_000_000_000_000_000, 3_000_000_000_000_000_000, budget.StatusOK},
		{"3 of 4 is ok", 3, 4, budget.StatusOK},
		{"6 of 7 is warning", 6, 7, budget.StatusWarning},
		{"5 of 7 is ok", 5, 7, budget.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := budget.StatusOf(tt.spent, tt.budget); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSafeToSpendToday(t *testing.T) {
	tests := []struct {
		name                string
		today               time.Time
		effective           int64
		spentBefore, spentT int64
		want                int64
	}{
		{"first day of 31-day month", date(2026, 12, 1), 310000, 0, 0, 10000},
		{"first day with spending today", date(2026, 12, 1), 310000, 0, 2500, 7500},
		{"mid month", date(2026, 12, 16), 310000, 150000, 0, 10000},
		{"last day uses whole remainder", date(2026, 12, 31), 150000, 140000, 3000, 7000},
		{"last day no spending today", date(2026, 12, 31), 150000, 140000, 0, 10000},
		{"floor division", date(2026, 2, 10), 100000, 0, 0, 5263},
		{"feb last day", date(2026, 2, 28), 5000, 1000, 500, 3500},
		{"leap feb first day", date(2024, 2, 1), 29000, 0, 0, 1000},
		{"30-day month first day", date(2026, 4, 1), 30000, 0, 0, 1000},
		{"overspent month", date(2026, 12, 10), 100000, 120000, 0, 0},
		{"overspent month and spent today", date(2026, 12, 10), 100000, 120000, 500, 0},
		{"today exceeds allowance", date(2026, 12, 1), 310000, 0, 12000, 0},
		{"today equals allowance", date(2026, 12, 1), 310000, 0, 10000, 0},
		{"no budget", date(2026, 12, 1), 0, 0, 0, 0},
		{"no budget spent today", date(2026, 12, 1), 0, 0, 100, 0},
		{"spent before exactly equals effective", date(2026, 12, 20), 100000, 100000, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := budget.SafeToSpendToday(tt.today, tt.effective, tt.spentBefore, tt.spentT)
			if got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}
