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
func BaseBudget(m Month, set []SetBudget) Base { return Base{} }

// Effective is base + extra.
func Effective(baseCents, extraCents int64) int64 { return 0 }

// DailyBudgets splits a month's effective budget over its days with integer division;
// the remainder goes to the last day so the days sum exactly to the month.
func DailyBudgets(m Month, effectiveCents int64) []int64 { return nil }

// DailyBudget is daily_budget(d), given the effective budget of d's month.
func DailyBudget(d time.Time, effectiveCents int64) int64 { return 0 }

// RangeBudget sums daily_budget(d) for every d in [from, to] inclusive, using each day's own month.
func RangeBudget(from, to time.Time, effective func(Month) int64) int64 { return 0 }

// WeeklyBudget is weekly_budget(W): RangeBudget over the ISO week.
func WeeklyBudget(w Week, effective func(Month) int64) int64 { return 0 }

type Status string

const (
	StatusOK      Status = "ok"
	StatusWarning Status = "warning"
	StatusOver    Status = "over"
)

// Percent is spent ÷ budget × 100, or 0 when budget ≤ 0.
func Percent(spentCents, budgetCents int64) float64 { return 0 }

// StatusOf: ok under 80%, warning from 80% to under 100%, over at 100% or more.
// With no budget (≤ 0) it is over when anything was spent, else ok.
func StatusOf(spentCents, budgetCents int64) Status { return "" }

// SafeToSpendToday = max(0, max(0, effective − spentBeforeToday) ÷ days_remaining_including_today − spentToday).
func SafeToSpendToday(today time.Time, effectiveCents, spentBeforeTodayCents, spentTodayCents int64) int64 {
	return 0
}
