package forecast

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

func mon(t *testing.T, s string) budget.Month {
	t.Helper()
	m, err := budget.ParseMonth(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func day(t *testing.T, s string) *time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}
	return &d
}

func flows(t *testing.T, in map[string]Flow) map[budget.Month]Flow {
	t.Helper()
	out := map[budget.Month]Flow{}
	for k, v := range in {
		out[mon(t, k)] = v
	}
	return out
}

func compute(t *testing.T, in Input) Result {
	t.Helper()
	r, err := Compute(in)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestAverage(t *testing.T) {
	t.Parallel()
	history := map[string]Flow{
		"2026-08": {9999, 9999},
		"2026-09": {300, 90},
		"2026-10": {0, 60},
		"2026-11": {600, 30},
		"2026-12": {5555, 5555},
	}
	tests := []struct {
		name   string
		first  string
		manual map[string]Flow
		months int
		want   Flow
	}{
		{"three months, older ones ignored", "2025-01-15", history, 3, Flow{300, 60}},
		{"started on the 1st", "2026-09-01", history, 3, Flow{300, 60}},
		{"started mid-month, that month is skipped", "2026-09-02", history, 2, Flow{300, 45}},
		{"one complete month", "2026-10-31", history, 1, Flow{600, 30}},
		{"started last month, mid-month", "2026-11-10", history, 0, Flow{}},
		{"started this month", "2026-12-01", history, 0, Flow{}},
		{"only future entries", "2027-02-01", nil, 0, Flow{}},
		{"nothing entered", "", nil, 0, Flow{}},
		{"months without entries count as 0", "2025-01-15", map[string]Flow{"2026-10": {300, 0}}, 3, Flow{100, 0}},
		{"rounds half up", "2026-10-01", map[string]Flow{"2026-10": {1, 2}, "2026-11": {0, 0}}, 2, Flow{1, 1}},
		{"rounds down below half", "2026-09-01", map[string]Flow{"2026-10": {1, 2}}, 3, Flow{0, 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			in := Input{Current: mon(t, "2026-12"), Months: 1, Manual: flows(t, tt.manual)}
			if tt.first != "" {
				in.FirstManual = day(t, tt.first)
			}
			r := compute(t, in)
			if r.AveragedMonths != tt.months || r.Average != tt.want {
				t.Errorf("got %d months, %+v; want %d, %+v", r.AveragedMonths, r.Average, tt.months, tt.want)
			}
		})
	}
}

func TestMonths(t *testing.T) {
	t.Parallel()
	r := compute(t, Input{
		Current: mon(t, "2026-12"), Months: 2, OpeningCents: 1000,
		Committed: flows(t, map[string]Flow{"2026-12": {0, 50}, "2027-01": {500, 200}, "2027-03": {9, 9}}),
		Manual: flows(t, map[string]Flow{
			"2026-09": {100, 300}, "2026-10": {100, 300}, "2026-11": {100, 300},
			"2026-12": {40, 400}, "2027-02": {250, 100},
		}),
		FirstManual: day(t, "2026-01-01"),
	})
	want := []Month{
		{mon(t, "2026-12"), Flow{0, 50}, Flow{60, 0}, 1010, 950},
		{mon(t, "2027-01"), Flow{500, 200}, Flow{100, 300}, 1110, 1250},
		{mon(t, "2027-02"), Flow{}, Flow{0, 200}, 910, 1250},
	}
	if !reflect.DeepEqual(r.Months, want) {
		t.Errorf("months =\n%+v\nwant\n%+v", r.Months, want)
	}
}

func TestWithoutProjectionBothBalancesAgree(t *testing.T) {
	t.Parallel()
	r := compute(t, Input{
		Current: mon(t, "2026-12"), Months: 1, OpeningCents: 100,
		Committed: flows(t, map[string]Flow{"2026-12": {0, 250}, "2027-01": {0, 50}}),
	})
	for i, want := range []int64{-150, -200} {
		m := r.Months[i]
		if m.Projected != (Flow{}) || m.BalanceCents != want || m.CommittedBalanceCents != want {
			t.Errorf("month %d = %+v, want both balances %d", i, m, want)
		}
	}
}

func TestTooLarge(t *testing.T) {
	t.Parallel()
	const big = 1_000_000_000_000_000_000
	for name, in := range map[string]Input{
		"balance above": {OpeningCents: big, Committed: flows(t, map[string]Flow{"2027-01": {1, 0}})},
		"balance below": {OpeningCents: -big, Committed: flows(t, map[string]Flow{"2027-01": {0, 1}})},
		"opening":       {OpeningCents: big + 1},
		"projection": {
			OpeningCents: big, FirstManual: day(t, "2026-09-01"),
			Manual: flows(t, map[string]Flow{"2026-09": {big, 0}, "2026-10": {big, 0}, "2026-11": {big, 0}}),
		},
	} {
		in.Current, in.Months = mon(t, "2026-12"), 12
		if _, err := Compute(in); !errors.Is(err, ErrTooLarge) {
			t.Errorf("%s: err = %v, want ErrTooLarge", name, err)
		}
	}
}
