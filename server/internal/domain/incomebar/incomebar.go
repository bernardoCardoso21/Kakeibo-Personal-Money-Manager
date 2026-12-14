// Package incomebar implements the income bar of SPEC §4.4. Amounts are int64 cents.
package incomebar

import "github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"

type Bar struct {
	Month     budget.Month
	Received  int64
	Expected  int64
	Capacity  int64
	Spent     int64
	Remaining int64
	Percent   float64
	Status    budget.Status
}

// Compute builds the bar: capacity = received + expected, remaining = capacity − spent,
// percent and status as for budgets (capacity plays the budget's role).
func Compute(m budget.Month, receivedCents, expectedCents, spentCents int64) Bar {
	capacity := receivedCents + expectedCents
	return Bar{
		Month:     m,
		Received:  receivedCents,
		Expected:  expectedCents,
		Capacity:  capacity,
		Spent:     spentCents,
		Remaining: capacity - spentCents,
		Percent:   budget.Percent(spentCents, capacity),
		Status:    budget.StatusOf(spentCents, capacity),
	}
}
