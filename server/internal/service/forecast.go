package service

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/forecast"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/recurrence"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

// ForecastItem is one committed amount: an entry dated in the future, or an unposted occurrence of RuleID.
type ForecastItem struct {
	Date        time.Time
	Type        txn.Type
	AmountCents int64
	SourceID    uuid.UUID
	CategoryID  uuid.UUID
	Note        *string
	RuleID      *uuid.UUID
}

type Forecast struct {
	Today        time.Time
	OpeningCents int64
	Result       forecast.Result
	Items        map[budget.Month][]ForecastItem
}

// Forecast covers the rest of the current month and the given number of months after it (SPEC §4.10).
func (s *Summaries) Forecast(ctx context.Context, userID uuid.UUID, months int) (Forecast, error) {
	if months < 1 || months > 12 {
		return Forecast{}, &ValidationError{"months", "must be 1 to 12"}
	}
	today := s.today()
	current := budget.MonthOf(today)
	last := budget.MonthOf(current.First().AddDate(0, months, 0)).Last()
	out := Forecast{Today: today, Items: map[budget.Month][]ForecastItem{}}
	in := forecast.Input{Current: current, Months: months}
	err := inSnapshot(ctx, s.pool, func(q *db.Queries) error {
		var err error
		if in.OpeningCents, err = q.BalanceAsOf(ctx, db.BalanceAsOfParams{UserID: userID, Today: pgDate(today)}); err != nil {
			return err
		}
		first, err := q.FirstManualDate(ctx, userID)
		if err != nil {
			return err
		}
		if first.Valid {
			in.FirstManual = &first.Time
		}
		if in.Manual, err = manualTotals(ctx, q, userID, today, last); err != nil {
			return err
		}
		items, err := committedItems(ctx, q, userID, today, last)
		if err != nil {
			return err
		}
		in.Committed = map[budget.Month]forecast.Flow{}
		for _, it := range items {
			m := budget.MonthOf(it.Date)
			if m.Before(current) {
				m = current
			}
			f := in.Committed[m]
			side := &f.ExpenseCents
			if it.Type == txn.Income {
				side = &f.IncomeCents
			}
			var ok bool
			if *side, ok = addBounded(*side, it.AmountCents); !ok {
				return errTotalsTooLarge
			}
			in.Committed[m] = f
			out.Items[m] = append(out.Items[m], it)
		}
		return nil
	})
	if err != nil {
		return Forecast{}, err
	}
	out.OpeningCents = in.OpeningCents
	out.Result, err = forecast.Compute(in)
	return out, err
}

func manualTotals(ctx context.Context, q *db.Queries, userID uuid.UUID, today, to time.Time) (map[budget.Month]forecast.Flow, error) {
	from := budget.MonthOf(today).First().AddDate(0, -forecast.AveragedMonths, 0)
	rows, err := q.ManualTotalsByMonth(ctx, db.ManualTotalsByMonthParams{
		UserID: userID, FromDate: pgDate(from), ToDate: pgDate(to), Today: pgDate(today),
	})
	if err != nil {
		return nil, err
	}
	out := make(map[budget.Month]forecast.Flow, len(rows))
	for _, r := range rows {
		if r.IncomeCents > maxMonthTotalCents || r.ExpenseCents > maxMonthTotalCents {
			return nil, errTotalsTooLarge
		}
		out[budget.MonthOf(r.Month.Time)] = forecast.Flow{IncomeCents: r.IncomeCents, ExpenseCents: r.ExpenseCents}
	}
	return out, nil
}

// committedItems lists entries after today and unposted occurrences through to, by date. Occurrences start at
// each rule's nextRunDate, so one that is due but not posted yet isn't lost.
func committedItems(ctx context.Context, q *db.Queries, userID uuid.UUID, today, to time.Time) ([]ForecastItem, error) {
	entries, err := q.ListFutureEntries(ctx, db.ListFutureEntriesParams{
		UserID: userID, Today: pgDate(today), ToDate: pgDate(to),
	})
	if err != nil {
		return nil, err
	}
	rules, err := q.ListPostableRecurringRules(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []ForecastItem
	for _, t := range entries {
		it := ForecastItem{
			Date: t.Date.Time, Type: txn.Type(t.Type), AmountCents: t.AmountCents,
			SourceID: t.SourceID, CategoryID: t.CategoryID.UUID,
		}
		if t.Note.Valid {
			it.Note = &t.Note.String
		}
		out = append(out, it)
	}
	for _, row := range rules {
		r := ruleFromRow(row.RecurringRule)
		for _, d := range recurrence.OccurrencesBetween(r.Sched, r.NextRun, to) {
			out = append(out, ForecastItem{
				Date: d, Type: r.Type, AmountCents: r.Amount.Cents(),
				SourceID: r.SourceID, CategoryID: r.CategoryID, Note: r.Note, RuleID: &row.RecurringRule.ID,
			})
		}
	}
	slices.SortStableFunc(out, func(a, b ForecastItem) int { return a.Date.Compare(b.Date) })
	return out, nil
}
