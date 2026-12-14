package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/incomebar"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Summaries struct {
	pool     *pgxpool.Pool
	now      func() time.Time
	loc      *time.Location
	expected ExpectedIncome
}

func NewSummaries(pool *pgxpool.Pool, now func() time.Time, loc *time.Location, expected ExpectedIncome) *Summaries {
	return &Summaries{pool: pool, now: now, loc: loc, expected: expected}
}

type MonthBudget struct {
	Month          budget.Month
	Base           budget.Base
	ExtraCents     int64
	EffectiveCents int64
}

type CategoryAmount struct {
	ID          uuid.UUID
	Name        string
	Color       string
	Icon        string
	AmountCents int64
	Percent     float64
}

type DayPoint struct {
	Date         time.Time
	IncomeCents  int64
	ExpenseCents int64
	BudgetCents  int64
}

type PeriodKind string

const (
	PeriodDay   PeriodKind = "day"
	PeriodWeek  PeriodKind = "week"
	PeriodMonth PeriodKind = "month"
)

type PeriodSummary struct {
	Kind           PeriodKind
	Key            string
	Start, End     time.Time
	IncomeCents    int64
	ExpenseCents   int64
	NetCents       int64
	BudgetCents    int64
	RemainingCents int64
	Percent        float64
	Status         budget.Status
	ByCategory     []CategoryAmount
	ByDay          []DayPoint
}

type MonthBudgetStatus struct {
	EffectiveCents int64
	SpentCents     int64
	RemainingCents int64
	Percent        float64
	Status         budget.Status
}

type Dashboard struct {
	Today            time.Time
	IncomeBar        incomebar.Bar
	SafeToSpendCents int64
	NetWorthCents    int64
	AllocatedCents   int64
	FreeCents        int64
	MonthBudget      MonthBudgetStatus
	Upcoming         []Upcoming // today through today+6
}

func (s *Summaries) today() time.Time {
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Summaries) PutBudget(ctx context.Context, userID uuid.UUID, m budget.Month, amount money.Money) (MonthBudget, error) {
	if err := validAmount("amount", amount); err != nil {
		return MonthBudget{}, err
	}
	if amount.IsNegative() {
		return MonthBudget{}, &ValidationError{"amount.amountCents", "must not be negative"}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return MonthBudget{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	if _, err := q.UpsertMonthlyBudget(ctx, db.UpsertMonthlyBudgetParams{
		UserID: userID, Month: pgDate(m.First()), AmountCents: amount.Cents(),
	}); err != nil {
		return MonthBudget{}, err
	}
	l, err := loadLedger(ctx, q, userID, m.First(), m.Last())
	if err != nil {
		return MonthBudget{}, err
	}
	return l.monthBudget(m), tx.Commit(ctx)
}

func (s *Summaries) GetBudget(ctx context.Context, userID uuid.UUID, m budget.Month) (MonthBudget, error) {
	var out MonthBudget
	err := s.read(ctx, func(q *db.Queries) error {
		l, err := loadLedger(ctx, q, userID, m.First(), m.Last())
		if err != nil {
			return err
		}
		out = l.monthBudget(m)
		return nil
	})
	return out, err
}

func (s *Summaries) Day(ctx context.Context, userID uuid.UUID, d time.Time) (PeriodSummary, error) {
	if y := d.Year(); y < 1 || y > 9999 {
		return PeriodSummary{}, &ValidationError{"date", "year must be 0001 to 9999"}
	}
	return s.period(ctx, userID, PeriodDay, d.Format(time.DateOnly), d, d)
}

func (s *Summaries) Week(ctx context.Context, userID uuid.UUID, w budget.Week) (PeriodSummary, error) {
	return s.period(ctx, userID, PeriodWeek, w.String(), w.Start(), w.End())
}

func (s *Summaries) Month(ctx context.Context, userID uuid.UUID, m budget.Month) (PeriodSummary, error) {
	return s.period(ctx, userID, PeriodMonth, m.String(), m.First(), m.Last())
}

func (s *Summaries) period(ctx context.Context, userID uuid.UUID, kind PeriodKind, key string, from, to time.Time) (PeriodSummary, error) {
	out := PeriodSummary{Kind: kind, Key: key, Start: from, End: to}
	err := s.read(ctx, func(q *db.Queries) error {
		l, err := loadLedger(ctx, q, userID, from, to)
		if err != nil {
			return err
		}
		cats, err := q.ExpenseByCategory(ctx, db.ExpenseByCategoryParams{
			UserID: userID, FromDate: pgDate(from), ToDate: pgDate(to),
		})
		if err != nil {
			return err
		}
		daily := map[budget.Month][]int64{}
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			m := budget.MonthOf(d)
			if daily[m] == nil {
				daily[m] = budget.DailyBudgets(m, l.effective(m))
			}
			t := l.days[dayKey(d)]
			out.IncomeCents += t.IncomeCents
			out.ExpenseCents += t.ExpenseCents
			out.ByDay = append(out.ByDay, DayPoint{
				Date: d, IncomeCents: t.IncomeCents, ExpenseCents: t.ExpenseCents, BudgetCents: daily[m][d.Day()-1],
			})
		}
		out.BudgetCents = budget.RangeBudget(from, to, l.effective)
		out.ByCategory = make([]CategoryAmount, len(cats))
		for i, c := range cats {
			out.ByCategory[i] = CategoryAmount{
				ID: c.ID, Name: c.Name, Color: c.Color, Icon: c.Icon, AmountCents: c.AmountCents,
				Percent: budget.Percent(c.AmountCents, out.ExpenseCents),
			}
		}
		return nil
	})
	out.NetCents = out.IncomeCents - out.ExpenseCents
	out.RemainingCents = out.BudgetCents - out.ExpenseCents
	out.Percent = budget.Percent(out.ExpenseCents, out.BudgetCents)
	out.Status = budget.StatusOf(out.ExpenseCents, out.BudgetCents)
	return out, err
}

func (s *Summaries) Dashboard(ctx context.Context, userID uuid.UUID) (Dashboard, error) {
	today := s.today()
	m := budget.MonthOf(today)
	out := Dashboard{Today: today}
	err := s.read(ctx, func(q *db.Queries) error {
		l, err := loadLedger(ctx, q, userID, m.First(), m.Last())
		if err != nil {
			return err
		}
		if out.NetWorthCents, err = q.NetWorth(ctx, userID); err != nil {
			return err
		}
		if out.AllocatedCents, err = q.AllocatedToGoals(ctx, userID); err != nil {
			return err
		}
		expected, err := s.expected.ExpectedIncome(ctx, q, userID, m, today)
		if err != nil {
			return err
		}
		received, spent := l.months[m].income, l.months[m].expense
		spentToday := l.days[dayKey(today)].ExpenseCents
		effective := l.effective(m)
		if out.Upcoming, err = upcoming(ctx, q, userID, today, today.AddDate(0, 0, 6)); err != nil {
			return err
		}
		out.IncomeBar = incomebar.Compute(m, received, expected, spent)
		out.SafeToSpendCents = budget.SafeToSpendToday(today, effective, spent-spentToday, spentToday)
		out.MonthBudget = MonthBudgetStatus{
			EffectiveCents: effective,
			SpentCents:     spent,
			RemainingCents: effective - spent,
			Percent:        budget.Percent(spent, effective),
			Status:         budget.StatusOf(spent, effective),
		}
		return nil
	})
	out.FreeCents = out.NetWorthCents - out.AllocatedCents
	return out, err
}

// read runs fn in one read-only snapshot so every figure in a response agrees.
func (s *Summaries) read(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(db.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// errTotalsTooLarge stops a month whose totals pass 10^18 cents. Single amounts are capped at 10^15,
// but their sums are not; below this bound every sum and difference over a period (at most two
// months) fits in int64, so figures fail loudly instead of wrapping.
var errTotalsTooLarge = errors.New("summaries: a month's totals exceed 10^18 cents")

const maxMonthTotalCents = 1_000_000_000_000_000_000

type monthTotals struct{ income, expense, extra int64 }

// ledger holds the totals of every whole month touching a period,
// because a month's effective budget depends on all of that month's extra income.
type ledger struct {
	set    []budget.SetBudget
	days   map[string]db.DailyTotalsRow
	months map[budget.Month]monthTotals
}

func loadLedger(ctx context.Context, q *db.Queries, userID uuid.UUID, from, to time.Time) (ledger, error) {
	first, last := budget.MonthOf(from).First(), budget.MonthOf(to).Last()
	rows, err := q.ListMonthlyBudgetsThrough(ctx, db.ListMonthlyBudgetsThroughParams{UserID: userID, Through: pgDate(last)})
	if err != nil {
		return ledger{}, err
	}
	l := ledger{
		set:    make([]budget.SetBudget, len(rows)),
		days:   map[string]db.DailyTotalsRow{},
		months: map[budget.Month]monthTotals{},
	}
	for i, r := range rows {
		l.set[i] = budget.SetBudget{Month: budget.MonthOf(r.Month.Time), Cents: r.AmountCents}
	}
	totals, err := q.DailyTotals(ctx, db.DailyTotalsParams{UserID: userID, FromDate: pgDate(first), ToDate: pgDate(last)})
	if err != nil {
		return ledger{}, err
	}
	for _, t := range totals {
		m := budget.MonthOf(t.Date.Time)
		mt := l.months[m]
		var ok1, ok2, ok3 bool
		mt.income, ok1 = addBounded(mt.income, t.IncomeCents)
		mt.expense, ok2 = addBounded(mt.expense, t.ExpenseCents)
		mt.extra, ok3 = addBounded(mt.extra, t.ExtraBudgetCents)
		if !ok1 || !ok2 || !ok3 {
			return ledger{}, errTotalsTooLarge
		}
		l.months[m] = mt
		if !t.Date.Time.Before(from) && !t.Date.Time.After(to) {
			l.days[dayKey(t.Date.Time)] = t
		}
	}
	return l, nil
}

func (l ledger) monthBudget(m budget.Month) MonthBudget {
	base := budget.BaseBudget(m, l.set)
	extra := l.months[m].extra
	return MonthBudget{Month: m, Base: base, ExtraCents: extra, EffectiveCents: budget.Effective(base.Cents, extra)}
}

func addBounded(a, b int64) (int64, bool) {
	if b > maxMonthTotalCents-a {
		return 0, false
	}
	return a + b, true
}

func (l ledger) effective(m budget.Month) int64 { return l.monthBudget(m).EffectiveCents }

func pgDate(t time.Time) pgtype.Date { return pgtype.Date{Time: t, Valid: true} }

func dayKey(t time.Time) string { return t.Format(time.DateOnly) }
