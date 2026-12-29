package trend

import (
	"slices"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

func month(t *testing.T, s string) budget.Month {
	t.Helper()
	m, err := budget.ParseMonth(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func ptr[T any](v T) *T { return &v }

func TestWindow(t *testing.T) {
	got := Window(budget.Month{Year: 2026, Month: time.February}, 3)
	want := []budget.Month{month(t, "2025-12"), month(t, "2026-01"), month(t, "2026-02")}
	if !slices.Equal(got, want) {
		t.Fatalf("Window = %v, want %v", got, want)
	}
}

func TestCompute(t *testing.T) {
	const big = 1_000_000_000_000_000_000
	repeat := func(v int64, n int) []int64 { return slices.Repeat([]int64{v}, n) }
	for _, c := range []struct {
		name   string
		end    string
		cents  []int64
		avg    *int64
		change *float64
	}{
		{"current month ignored", "2026-12", []int64{100, 100, 100, 150, 150, 150, 999}, ptr[int64](125), ptr(50.0)},
		{"shrinking", "2026-11", []int64{200, 200, 200, 100, 100, 100}, ptr[int64](150), ptr(-50.0)},
		{"missing months are 0", "2026-11", []int64{300, 0, 0, 0, 0, 600}, ptr[int64](150), ptr(100.0)},
		{"income stopped", "2026-11", []int64{100, 100, 100, 0, 0, 0}, ptr[int64](50), ptr(-100.0)},
		{"new stream has nothing to compare", "2026-11", []int64{0, 0, 0, 10, 10, 10}, ptr[int64](5), nil},
		{"only the last six complete months are compared", "2026-11", []int64{900, 100, 100, 100, 200, 200, 200}, ptr[int64](257), ptr(100.0)},
		{"five complete months", "2026-12", repeat(1, 6), ptr[int64](1), nil},
		{"past window is all complete", "2025-06", []int64{100, 100, 100, 200, 200, 200}, ptr[int64](150), ptr(100.0)},
		{"window ending in the future", "2027-06", repeat(100, 12), ptr[int64](100), nil},
		{"window wholly in the future", "2027-03", repeat(100, 3), nil, nil},
		{"rounds down", "2026-11", []int64{1, 0, 0}, ptr[int64](0), nil},
		{"rounds up", "2026-11", []int64{1, 1, 0}, ptr[int64](1), nil},
		{"rounds half up", "2026-11", []int64{1, 0, 1, 0}, ptr[int64](1), nil},
		{"24 very large months", "2026-11", repeat(big, 24), ptr[int64](big), ptr(0.0)},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := Compute(Window(month(t, c.end), len(c.cents)), c.cents, month(t, "2026-12"))
			if (got.AverageCents == nil) != (c.avg == nil) || (c.avg != nil && *got.AverageCents != *c.avg) {
				t.Errorf("average = %v, want %v", deref(got.AverageCents), deref(c.avg))
			}
			if (got.ChangePercent == nil) != (c.change == nil) || (c.change != nil && *got.ChangePercent != *c.change) {
				t.Errorf("change = %v, want %v", deref(got.ChangePercent), deref(c.change))
			}
		})
	}
}

func deref[T any](p *T) any {
	if p == nil {
		return nil
	}
	return *p
}
