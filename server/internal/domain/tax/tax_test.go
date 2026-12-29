package tax_test

import (
	"errors"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/tax"
)

const maxTotal = 1_000_000_000_000_000_000

func TestSetAside(t *testing.T) {
	tests := []struct {
		name   string
		income int64
		bps    int
		want   int64
	}{
		{"no income", 0, 2500, 0},
		{"one cent rounds up", 1, 1, 1},
		{"exact", 120000, 2500, 30000},
		{"rounds up", 101, 2500, 26},
		{"just above a cent", 10001, 1, 2},
		{"smallest rate, exact", 10000, 1, 1},
		{"two decimals", 100000, 1150, 11500},
		{"whole income", 12345, 10000, 12345},
		{"largest total at 100%", maxTotal, 10000, maxTotal},
		{"largest total at 99.99%", maxTotal, 9999, 999_900_000_000_000_000},
		{"large total rounds up", maxTotal - 1, 9999, 999_900_000_000_000_000},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tax.SetAside(tc.income, tc.bps); got != tc.want {
				t.Fatalf("SetAside(%d, %d) = %d, want %d", tc.income, tc.bps, got, tc.want)
			}
		})
	}
}

func TestCompute(t *testing.T) {
	tests := []struct {
		name      string
		setAsides []int64
		payments  int64
		want      tax.Reserve
	}{
		{"nothing", nil, 0, tax.Reserve{}},
		{"sums the categories", []int64{30000, 21250}, 0, tax.Reserve{SetAsideCents: 51250, ReserveCents: 51250}},
		{"payments lower it", []int64{30000, 21250}, 10000, tax.Reserve{SetAsideCents: 51250, PaymentsCents: 10000, ReserveCents: 41250}},
		{"paid in full", []int64{30000}, 30000, tax.Reserve{SetAsideCents: 30000, PaymentsCents: 30000}},
		{"overpaid stops at zero", []int64{30000}, 30001, tax.Reserve{SetAsideCents: 30000, PaymentsCents: 30001}},
		{"at the limit", []int64{maxTotal - 1, 1}, 0, tax.Reserve{SetAsideCents: maxTotal, ReserveCents: maxTotal}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tax.Compute(tc.setAsides, tc.payments)
			if err != nil || got != tc.want {
				t.Fatalf("Compute = %+v, %v; want %+v", got, err, tc.want)
			}
		})
	}
}

func TestComputeTooLarge(t *testing.T) {
	for name, tc := range map[string]struct {
		setAsides []int64
		payments  int64
	}{
		"sum of set-asides": {[]int64{maxTotal, 1}, 0},
		"payments":          {nil, maxTotal + 1},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := tax.Compute(tc.setAsides, tc.payments); !errors.Is(err, tax.ErrTooLarge) {
				t.Fatalf("err = %v, want ErrTooLarge", err)
			}
		})
	}
}
