package incomebar_test

import (
	"math"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/incomebar"
)

func TestCompute(t *testing.T) {
	dec := budget.Month{Year: 2026, Month: time.December}
	tests := []struct {
		name                        string
		received, expected, spent   int64
		wantCapacity, wantRemaining int64
		wantPercent                 float64
		wantStatus                  budget.Status
	}{
		{"day 1 no income yet, salary expected", 0, 200000, 0, 200000, 200000, 0, budget.StatusOK},
		{"normal fill", 150000, 50000, 100000, 200000, 100000, 50, budget.StatusOK},
		{"all received", 200000, 0, 50000, 200000, 150000, 25, budget.StatusOK},
		{"just under warning", 100000, 0, 79999, 100000, 20001, 79.999, budget.StatusOK},
		{"warning boundary", 100000, 0, 80000, 100000, 20000, 80, budget.StatusWarning},
		{"just under over", 100000, 0, 99999, 100000, 1, 99.999, budget.StatusWarning},
		{"over boundary", 100000, 0, 100000, 100000, 0, 100, budget.StatusOver},
		{"overspent negative remaining", 100000, 0, 125000, 100000, -25000, 125, budget.StatusOver},
		{"zero capacity with spending", 0, 0, 5000, 0, -5000, 0, budget.StatusOver},
		{"zero capacity no spending", 0, 0, 0, 0, 0, 0, budget.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := incomebar.Compute(dec, tt.received, tt.expected, tt.spent)
			if got.Month != dec {
				t.Errorf("Month = %+v, want %+v", got.Month, dec)
			}
			if got.Received != tt.received {
				t.Errorf("Received = %d, want %d", got.Received, tt.received)
			}
			if got.Expected != tt.expected {
				t.Errorf("Expected = %d, want %d", got.Expected, tt.expected)
			}
			if got.Capacity != tt.wantCapacity {
				t.Errorf("Capacity = %d, want %d", got.Capacity, tt.wantCapacity)
			}
			if got.Spent != tt.spent {
				t.Errorf("Spent = %d, want %d", got.Spent, tt.spent)
			}
			if got.Remaining != tt.wantRemaining {
				t.Errorf("Remaining = %d, want %d", got.Remaining, tt.wantRemaining)
			}
			if math.Abs(got.Percent-tt.wantPercent) > 1e-6 {
				t.Errorf("Percent = %v, want %v", got.Percent, tt.wantPercent)
			}
			if got.Status != tt.wantStatus {
				t.Errorf("Status = %q, want %q", got.Status, tt.wantStatus)
			}
		})
	}
}
