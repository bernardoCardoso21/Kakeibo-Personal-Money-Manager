// Package forecast projects balances for the coming months (SPEC §4.10). Committed amounts and projected
// ones are always kept apart.
package forecast

import (
	"errors"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

const (
	// AveragedMonths is how many complete months the averages look back on.
	AveragedMonths = 3
	maxCents       = 1_000_000_000_000_000_000
)

// ErrTooLarge stops a balance that would pass 10^18 cents, far below where int64 wraps.
var ErrTooLarge = errors.New("forecast: a balance exceeds 10^18 cents")

type Flow struct{ IncomeCents, ExpenseCents int64 }

// Input amounts must be from 0 to 10^18 cents.
type Input struct {
	Current      budget.Month
	Months       int // full months after Current
	OpeningCents int64
	Committed    map[budget.Month]Flow
	Manual       map[budget.Month]Flow // entered outside a rule, in past and forecast months
	FirstManual  *time.Time
}

type Month struct {
	Month                 budget.Month
	Committed             Flow
	Projected             Flow
	BalanceCents          int64
	CommittedBalanceCents int64
}

type Result struct {
	AveragedMonths int // 0 means there is no projection
	Average        Flow
	Months         []Month
}

func Compute(in Input) (Result, error) {
	var out Result
	out.Average, out.AveragedMonths = average(in)
	if !within(in.OpeningCents) {
		return Result{}, ErrTooLarge
	}
	balance, committed := in.OpeningCents, in.OpeningCents
	m := in.Current
	for range in.Months + 1 {
		c, manual := in.Committed[m], in.Manual[m]
		p := Flow{
			IncomeCents:  max(0, out.Average.IncomeCents-manual.IncomeCents),
			ExpenseCents: max(0, out.Average.ExpenseCents-manual.ExpenseCents),
		}
		committed += c.IncomeCents - c.ExpenseCents
		balance += c.IncomeCents - c.ExpenseCents + p.IncomeCents - p.ExpenseCents
		if !within(committed) || !within(balance) {
			return Result{}, ErrTooLarge
		}
		out.Months = append(out.Months, Month{
			Month: m, Committed: c, Projected: p, BalanceCents: balance, CommittedBalanceCents: committed,
		})
		m = m.Next()
	}
	return out, nil
}

// average covers up to 3 complete months. The month of the first entry only counts when it started on the 1st.
func average(in Input) (Flow, int) {
	if in.FirstManual == nil {
		return Flow{}, 0
	}
	start := budget.MonthOf(*in.FirstManual)
	if in.FirstManual.Day() > 1 {
		start = start.Next()
	}
	var total Flow
	n := int64(0)
	for m := in.Current.Prev(); n < AveragedMonths && !m.Before(start); m = m.Prev() {
		total.IncomeCents += in.Manual[m].IncomeCents
		total.ExpenseCents += in.Manual[m].ExpenseCents
		n++
	}
	if n == 0 {
		return Flow{}, 0
	}
	return Flow{roundedDiv(total.IncomeCents, n), roundedDiv(total.ExpenseCents, n)}, int(n)
}

func roundedDiv(total, n int64) int64 { return (2*total + n) / (2 * n) }

func within(cents int64) bool { return cents >= -maxCents && cents <= maxCents }
