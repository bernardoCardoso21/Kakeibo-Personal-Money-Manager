package service

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type NamedBudgets struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewNamedBudgets(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *NamedBudgets {
	return &NamedBudgets{pool: pool, now: now, loc: loc}
}

// NamedBudgetView is a budget with its progress over the period From to To, inclusive.
type NamedBudgetView struct {
	Budget         db.NamedBudget
	CategoryIDs    []uuid.UUID
	From, To       time.Time
	SpentCents     int64
	RemainingCents int64
	Percent        float64
	Status         budget.Status
}

// NamedBudgetFields carries a create or a partial update; nil fields are left unchanged.
type NamedBudgetFields struct {
	Name          *string
	Amount        *money.Money
	CategoryIDs   *[]uuid.UUID
	Period        *string
	IntervalWeeks *int
	StartWeek     *time.Time
	Archived      *bool
}

func (f *NamedBudgetFields) validate() error {
	if f.Name != nil {
		n := strings.TrimSpace(*f.Name)
		if n == "" || utf8.RuneCountInString(n) > 100 {
			return &ValidationError{"name", "must be 1 to 100 characters"}
		}
		f.Name = &n
	}
	if f.Amount != nil {
		if err := validAmount("amount", *f.Amount); err != nil {
			return err
		}
		if !f.Amount.IsPositive() {
			return &ValidationError{"amount.amountCents", "must be greater than zero"}
		}
	}
	if f.CategoryIDs != nil {
		if len(*f.CategoryIDs) == 0 {
			return &ValidationError{"categoryIds", "must have at least one category"}
		}
		ids := slices.Clone(*f.CategoryIDs)
		slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
		ids = slices.Compact(ids)
		f.CategoryIDs = &ids
	}
	return f.validatePeriod()
}

func (f *NamedBudgetFields) validatePeriod() error {
	kinds := []budget.PeriodKind{budget.PeriodWeeks, budget.PeriodMonth, budget.PeriodYear}
	if f.Period != nil && !slices.Contains(kinds, budget.PeriodKind(*f.Period)) {
		return &ValidationError{"period", "must be weeks, month or year"}
	}
	if f.Period == nil || *f.Period != string(budget.PeriodWeeks) {
		if f.IntervalWeeks != nil {
			return &ValidationError{"intervalWeeks", "is only allowed with period weeks"}
		}
		if f.StartWeek != nil {
			return &ValidationError{"startWeek", "is only allowed with period weeks"}
		}
		return nil
	}
	if f.IntervalWeeks == nil {
		return &ValidationError{"intervalWeeks", "is required with period weeks"}
	}
	if *f.IntervalWeeks < 1 || *f.IntervalWeeks > 52 {
		return &ValidationError{"intervalWeeks", "must be 1 to 52"}
	}
	if f.StartWeek == nil {
		return &ValidationError{"startWeek", "is required with period weeks"}
	}
	if err := validYear("startWeek", *f.StartWeek); err != nil {
		return err
	}
	if f.StartWeek.Weekday() != time.Monday {
		return &ValidationError{"startWeek", "must be a Monday"}
	}
	return nil
}

// List returns each budget with its progress over the period containing date, or today when date is nil.
func (s *NamedBudgets) List(ctx context.Context, userID uuid.UUID, date *time.Time, includeArchived bool) ([]NamedBudgetView, error) {
	var out []NamedBudgetView
	err := s.inSnapshot(ctx, func(q *db.Queries) error {
		rows, err := q.ListNamedBudgets(ctx, db.ListNamedBudgetsParams{UserID: userID, IncludeArchived: includeArchived})
		if err != nil {
			return err
		}
		day := s.dateOrToday(date)
		out = make([]NamedBudgetView, len(rows))
		for i, b := range rows {
			if out[i], err = namedBudgetView(ctx, q, b, day); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

func (s *NamedBudgets) Get(ctx context.Context, userID, id uuid.UUID, date *time.Time) (NamedBudgetView, error) {
	var out NamedBudgetView
	err := s.inSnapshot(ctx, func(q *db.Queries) error {
		b, err := q.GetNamedBudget(ctx, db.GetNamedBudgetParams{UserID: userID, ID: id})
		if err != nil {
			return namedBudgetError(err)
		}
		out, err = namedBudgetView(ctx, q, b, s.dateOrToday(date))
		return err
	})
	return out, err
}

func (s *NamedBudgets) Create(ctx context.Context, userID uuid.UUID, f NamedBudgetFields) (NamedBudgetView, error) {
	switch {
	case f.Name == nil:
		return NamedBudgetView{}, &ValidationError{"name", "is required"}
	case f.Amount == nil:
		return NamedBudgetView{}, &ValidationError{"amount", "is required"}
	case f.CategoryIDs == nil:
		return NamedBudgetView{}, &ValidationError{"categoryIds", "is required"}
	case f.Period == nil:
		return NamedBudgetView{}, &ValidationError{"period", "is required"}
	}
	if err := f.validate(); err != nil {
		return NamedBudgetView{}, err
	}
	var out NamedBudgetView
	err := inTx(ctx, s.pool, func(q *db.Queries) error {
		if err := checkBudgetCategories(ctx, q, userID, nil, *f.CategoryIDs); err != nil {
			return err
		}
		b, err := q.CreateNamedBudget(ctx, db.CreateNamedBudgetParams{
			UserID: userID, Name: *f.Name, AmountCents: f.Amount.Cents(), Period: *f.Period,
			IntervalWeeks: int2(deref(f.IntervalWeeks)), StartWeek: optDate(f.StartWeek),
		})
		if err != nil {
			return namedBudgetError(err)
		}
		if err := q.AddNamedBudgetCategories(ctx, db.AddNamedBudgetCategoriesParams{
			UserID: userID, BudgetID: b.ID, CategoryIds: *f.CategoryIDs,
		}); err != nil {
			return err
		}
		out, err = namedBudgetView(ctx, q, b, s.dateOrToday(nil))
		return err
	})
	return out, err
}

func (s *NamedBudgets) Update(ctx context.Context, userID, id uuid.UUID, f NamedBudgetFields) (NamedBudgetView, error) {
	if f == (NamedBudgetFields{}) {
		return NamedBudgetView{}, &ValidationError{"body", "must set at least one field"}
	}
	if err := f.validate(); err != nil {
		return NamedBudgetView{}, err
	}
	p := db.UpdateNamedBudgetParams{
		UserID: userID, ID: id, Name: text(f.Name), Period: text(f.Period),
		IntervalWeeks: int2(deref(f.IntervalWeeks)), StartWeek: optDate(f.StartWeek),
	}
	if f.Amount != nil {
		p.AmountCents = pgtype.Int8{Int64: f.Amount.Cents(), Valid: true}
	}
	if f.Archived != nil {
		p.Archived = pgtype.Bool{Bool: *f.Archived, Valid: true}
	}
	var out NamedBudgetView
	err := inTx(ctx, s.pool, func(q *db.Queries) error {
		if _, err := q.LockNamedBudget(ctx, db.LockNamedBudgetParams{UserID: userID, ID: id}); err != nil {
			return namedBudgetError(err)
		}
		if f.CategoryIDs != nil {
			if err := replaceBudgetCategories(ctx, q, userID, id, *f.CategoryIDs); err != nil {
				return err
			}
		}
		b, err := q.UpdateNamedBudget(ctx, p)
		if err != nil {
			return namedBudgetError(err)
		}
		out, err = namedBudgetView(ctx, q, b, s.dateOrToday(nil))
		return err
	})
	return out, err
}

func (s *NamedBudgets) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := db.New(s.pool).DeleteNamedBudget(ctx, db.DeleteNamedBudgetParams{UserID: userID, ID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *NamedBudgets) dateOrToday(date *time.Time) time.Time {
	if date != nil {
		return *date
	}
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *NamedBudgets) inSnapshot(ctx context.Context, fn func(*db.Queries) error) error {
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

func namedBudgetView(ctx context.Context, q *db.Queries, b db.NamedBudget, day time.Time) (NamedBudgetView, error) {
	from, to, err := budget.RecurringPeriod{
		Kind: budget.PeriodKind(b.Period), IntervalWeeks: int(b.IntervalWeeks.Int16), StartWeek: b.StartWeek.Time,
	}.Containing(day)
	if errors.Is(err, budget.ErrPeriodOutOfRange) {
		return NamedBudgetView{}, &ValidationError{"date", "the period must fall within years 0001 to 9999"}
	}
	if err != nil {
		return NamedBudgetView{}, err
	}
	ids, err := q.ListNamedBudgetCategoryIDs(ctx, db.ListNamedBudgetCategoryIDsParams{UserID: b.UserID, BudgetID: b.ID})
	if err != nil {
		return NamedBudgetView{}, err
	}
	spent, err := q.NamedBudgetSpent(ctx, db.NamedBudgetSpentParams{
		UserID: b.UserID, BudgetID: b.ID, FromDate: optDate(&from), ToDate: optDate(&to),
	})
	if err != nil {
		return NamedBudgetView{}, err
	}
	return NamedBudgetView{
		Budget: b, CategoryIDs: ids, From: from, To: to, SpentCents: spent, RemainingCents: b.AmountCents - spent,
		Percent: budget.Percent(spent, b.AmountCents), Status: budget.StatusOf(spent, b.AmountCents),
	}, nil
}

func replaceBudgetCategories(ctx context.Context, q *db.Queries, userID, budgetID uuid.UUID, ids []uuid.UUID) error {
	held, err := q.ListNamedBudgetCategoryIDs(ctx, db.ListNamedBudgetCategoryIDsParams{UserID: userID, BudgetID: budgetID})
	if err != nil {
		return err
	}
	if err := checkBudgetCategories(ctx, q, userID, held, ids); err != nil {
		return err
	}
	if err := q.DeleteNamedBudgetCategories(ctx, db.DeleteNamedBudgetCategoriesParams{UserID: userID, BudgetID: budgetID}); err != nil {
		return err
	}
	return q.AddNamedBudgetCategories(ctx, db.AddNamedBudgetCategoriesParams{UserID: userID, BudgetID: budgetID, CategoryIds: ids})
}

// checkBudgetCategories skips the categories the budget already holds, so one archived since then can stay.
func checkBudgetCategories(ctx context.Context, q *db.Queries, userID uuid.UUID, held, ids []uuid.UUID) error {
	for _, id := range ids {
		if slices.Contains(held, id) {
			continue
		}
		c, err := q.LockCategoryShare(ctx, db.LockCategoryShareParams{UserID: userID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{"categoryIds", "must be existing categories"}
		}
		if err != nil {
			return err
		}
		if c.Kind != "expense" {
			return &ValidationError{"categoryIds", "must be expense categories"}
		}
		if c.ArchivedAt.Valid {
			return &ValidationError{"categoryIds", "must not add an archived category"}
		}
	}
	return nil
}

func namedBudgetError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "named_budgets_active_name_key" {
		return &ConflictError{"A budget with that name already exists."}
	}
	return err
}
