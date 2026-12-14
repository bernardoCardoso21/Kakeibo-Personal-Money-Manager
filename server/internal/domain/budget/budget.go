// Package budget implements the budget formulas of SPEC §4.3. Amounts are int64 cents.
package budget

import "time"

type BaseSource string

const (
	SourceSet       BaseSource = "set"
	SourceInherited BaseSource = "inherited"
	SourceNone      BaseSource = "none"
)

// SetBudget is a MonthlyBudget row: a base budget explicitly set for a month. 0 is a real value.
type SetBudget struct {
	Month Month
	Cents int64
}

type Base struct {
	Cents         int64
	Source        BaseSource
	InheritedFrom *Month // set only when Source is SourceInherited
}

// BaseBudget resolves base_budget(m): the month's own budget, else the most recent earlier one, else 0.
// set may be in any order and may contain months after m.
func BaseBudget(m Month, set []SetBudget) Base {
	var best *SetBudget
	for i := range set {
		s := &set[i]
		if m.Before(s.Month) {
			continue
		}
		if best == nil || best.Month.Before(s.Month) {
			best = s
		}
	}
	switch {
	case best == nil:
		return Base{Source: SourceNone}
	case best.Month == m:
		return Base{Cents: best.Cents, Source: SourceSet}
	default:
		from := best.Month
		return Base{Cents: best.Cents, Source: SourceInherited, InheritedFrom: &from}
	}
}

// Effective is base + extra.
func Effective(baseCents, extraCents int64) int64 { return baseCents + extraCents }

// DailyBudgets splits a month's effective budget over its days with integer division;
// the remainder goes to the last day so the days sum exactly to the month.
func DailyBudgets(m Month, effectiveCents int64) []int64 {
	n := m.Days()
	each := effectiveCents / int64(n)
	out := make([]int64, n)
	for i := range out {
		out[i] = each
	}
	out[n-1] += effectiveCents - each*int64(n)
	return out
}

// DailyBudget is daily_budget(d), given the effective budget of d's month.
func DailyBudget(d time.Time, effectiveCents int64) int64 {
	m := MonthOf(d)
	n := int64(m.Days())
	each := effectiveCents / n
	if d.Day() == int(n) {
		return effectiveCents - each*(n-1)
	}
	return each
}

// RangeBudget sums daily_budget(d) for every d in [from, to] inclusive, using each day's own month.
func RangeBudget(from, to time.Time, effective func(Month) int64) int64 {
	var total int64
	for m := MonthOf(from); !MonthOf(to).Before(m); m = m.Next() {
		start, end := m.First(), m.Last()
		if start.Before(from) {
			start = from
		}
		if end.After(to) {
			end = to
		}
		if end.Before(start) {
			continue
		}
		daily := DailyBudgets(m, effective(m))
		for d := start.Day(); d <= end.Day(); d++ {
			total += daily[d-1]
		}
	}
	return total
}

// WeeklyBudget is weekly_budget(W): RangeBudget over the ISO week.
func WeeklyBudget(w Week, effective func(Month) int64) int64 {
	return RangeBudget(w.Start(), w.End(), effective)
}

type Status string

const (
	StatusOK      Status = "ok"
	StatusWarning Status = "warning"
	StatusOver    Status = "over"
)

// Percent is spent ÷ budget × 100, or 0 when budget ≤ 0.
func Percent(spentCents, budgetCents int64) float64 {
	if budgetCents <= 0 {
		return 0
	}
	return float64(spentCents) * 100 / float64(budgetCents)
}

// StatusOf: ok under 80%, warning from 80% to under 100%, over at 100% or more.
// With no budget (≤ 0) it is over when anything was spent, else ok.
// spent ≥ 80% of budget ⇔ spent ≥ ⌈4·budget/5⌉ = budget − ⌊budget/5⌋: exact and free of overflow,
// since period sums are not bounded the way single amounts are.
func StatusOf(spentCents, budgetCents int64) Status {
	switch {
	case budgetCents <= 0 && spentCents > 0:
		return StatusOver
	case budgetCents <= 0:
		return StatusOK
	case spentCents >= budgetCents:
		return StatusOver
	case spentCents >= budgetCents-budgetCents/5:
		return StatusWarning
	default:
		return StatusOK
	}
}

// SafeToSpendToday = max(0, max(0, effective − spentOtherDays) ÷ days_remaining_including_today − spentToday).
// spentOtherDays is every other day of the month, so bills entered ahead of time lower today's allowance (ADR-0006).
func SafeToSpendToday(today time.Time, effectiveCents, spentOtherDaysCents, spentTodayCents int64) int64 {
	left := max(0, effectiveCents-spentOtherDaysCents)
	days := int64(MonthOf(today).Days() - today.Day() + 1)
	return max(0, left/days-spentTodayCents)
}
