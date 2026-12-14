package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/goal"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Goals struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewGoals(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *Goals {
	return &Goals{pool: pool, now: now, loc: loc}
}

type GoalView struct {
	Goal                  db.SavingsGoal
	SavedCents            int64
	RemainingCents        int64
	Percent               float64
	RequiredPerMonthCents *int64
}

type GoalDetail struct {
	GoalView
	Contributions []db.GoalContribution
}

type GoalFields struct {
	Name        *string
	Target      *money.Money
	SetDeadline bool
	Deadline    *time.Time
	Color       *string
	Icon        *string
	Archived    *bool
}

func (f *GoalFields) validate() error {
	if f.Name != nil {
		n := strings.TrimSpace(*f.Name)
		if n == "" || utf8.RuneCountInString(n) > 100 {
			return &ValidationError{"name", "must be 1 to 100 characters"}
		}
		f.Name = &n
	}
	if f.Target != nil {
		if err := validAmount("target", *f.Target); err != nil {
			return err
		}
		if !f.Target.IsPositive() {
			return &ValidationError{"target.amountCents", "must be greater than zero"}
		}
	}
	if f.Deadline != nil {
		if err := validYear("deadline", *f.Deadline); err != nil {
			return err
		}
	}
	if f.Color != nil && (*f.Color == "" || utf8.RuneCountInString(*f.Color) > 32) {
		return &ValidationError{"color", "must be 1 to 32 characters"}
	}
	if f.Icon != nil && (*f.Icon == "" || utf8.RuneCountInString(*f.Icon) > 64) {
		return &ValidationError{"icon", "must be 1 to 64 characters"}
	}
	return nil
}

func (s *Goals) today() time.Time {
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func (s *Goals) view(g db.SavingsGoal, saved int64) GoalView {
	v := GoalView{
		Goal:           g,
		SavedCents:     saved,
		RemainingCents: goal.Remaining(saved, g.TargetCents),
		Percent:        goal.Percent(saved, g.TargetCents),
	}
	if g.Deadline.Valid {
		r := goal.RequiredPerMonth(s.today(), g.Deadline.Time, saved, g.TargetCents)
		v.RequiredPerMonthCents = &r
	}
	return v
}

func (s *Goals) List(ctx context.Context, userID uuid.UUID, includeArchived bool) ([]GoalView, error) {
	rows, err := db.New(s.pool).ListGoals(ctx, db.ListGoalsParams{UserID: userID, IncludeArchived: includeArchived})
	if err != nil {
		return nil, err
	}
	out := make([]GoalView, len(rows))
	for i, r := range rows {
		out[i] = s.view(r.SavingsGoal, r.SavedCents)
	}
	return out, nil
}

func (s *Goals) Get(ctx context.Context, userID, id uuid.UUID) (GoalDetail, error) {
	var out GoalDetail
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return out, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	row, err := q.GetGoal(ctx, db.GetGoalParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return out, ErrNotFound
	}
	if err != nil {
		return out, err
	}
	cs, err := q.ListContributions(ctx, id)
	if err != nil {
		return out, err
	}
	return GoalDetail{GoalView: s.view(row.SavingsGoal, row.SavedCents), Contributions: cs}, tx.Commit(ctx)
}

func validYear(field string, d time.Time) error {
	if y := d.Year(); y < 1 || y > 9999 {
		return &ValidationError{field, "year must be 0001 to 9999"}
	}
	return nil
}

func (s *Goals) Create(ctx context.Context, userID uuid.UUID, f GoalFields) (GoalView, error) {
	if f.Name == nil {
		return GoalView{}, &ValidationError{"name", "is required"}
	}
	if f.Target == nil {
		return GoalView{}, &ValidationError{"target", "is required"}
	}
	if err := f.validate(); err != nil {
		return GoalView{}, err
	}
	q := db.New(s.pool)
	id, err := q.CreateGoal(ctx, db.CreateGoalParams{
		UserID: userID, Name: *f.Name, TargetCents: f.Target.Cents(),
		Deadline: optDate(f.Deadline), Color: text(f.Color), Icon: text(f.Icon),
	})
	if err != nil {
		return GoalView{}, err
	}
	return s.getView(ctx, q, userID, id)
}

func (s *Goals) Update(ctx context.Context, userID, id uuid.UUID, f GoalFields) (GoalView, error) {
	if f.Name == nil && f.Target == nil && !f.SetDeadline && f.Color == nil && f.Icon == nil && f.Archived == nil {
		return GoalView{}, &ValidationError{"body", "must set at least one field"}
	}
	if err := f.validate(); err != nil {
		return GoalView{}, err
	}
	p := db.UpdateGoalParams{
		UserID: userID, ID: id, Name: text(f.Name), Color: text(f.Color), Icon: text(f.Icon),
		SetDeadline: f.SetDeadline, Deadline: optDate(f.Deadline),
	}
	if f.Target != nil {
		p.TargetCents = pgtype.Int8{Int64: f.Target.Cents(), Valid: true}
	}
	if f.Archived != nil {
		p.Archived = pgtype.Bool{Bool: *f.Archived, Valid: true}
	}
	q := db.New(s.pool)
	n, err := q.UpdateGoal(ctx, p)
	if err != nil {
		return GoalView{}, err
	}
	if n == 0 {
		return GoalView{}, ErrNotFound
	}
	return s.getView(ctx, q, userID, id)
}

func (s *Goals) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := db.New(s.pool).DeleteGoal(ctx, db.DeleteGoalParams{UserID: userID, ID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type ContributionInput struct {
	Amount money.Money
	Date   *time.Time
	Note   *string
}

func (s *Goals) Contribute(ctx context.Context, userID, id uuid.UUID, in ContributionInput) (db.GoalContribution, error) {
	if err := validAmount("amount", in.Amount); err != nil {
		return db.GoalContribution{}, err
	}
	if in.Note != nil && utf8.RuneCountInString(*in.Note) > 500 {
		return db.GoalContribution{}, &ValidationError{"note", "must be at most 500 characters"}
	}
	d := s.today()
	if in.Date != nil {
		d = *in.Date
		if err := validYear("date", d); err != nil {
			return db.GoalContribution{}, err
		}
	}
	var out db.GoalContribution
	err := s.withLockedGoal(ctx, userID, id, func(q *db.Queries, g db.SavingsGoal, saved int64) error {
		if err := checkContribution(saved, in.Amount.Cents(), g.ArchivedAt.Valid); err != nil {
			return err
		}
		if saved+in.Amount.Cents() > MaxAbsCents {
			return &ConflictError{"The goal's saved total cannot exceed 1000000000000000 cents."}
		}
		c, err := q.CreateContribution(ctx, db.CreateContributionParams{
			GoalID: id, AmountCents: in.Amount.Cents(), Date: optDate(&d), Note: text(in.Note),
		})
		out = c
		return err
	})
	return out, err
}

func (s *Goals) DeleteContribution(ctx context.Context, userID, id, cid uuid.UUID) error {
	return s.withLockedGoal(ctx, userID, id, func(q *db.Queries, g db.SavingsGoal, saved int64) error {
		c, err := q.GetContribution(ctx, db.GetContributionParams{GoalID: id, ID: cid})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := checkContribution(saved, -c.AmountCents, g.ArchivedAt.Valid); err != nil {
			return err
		}
		_, err = q.DeleteContribution(ctx, db.DeleteContributionParams{GoalID: id, ID: cid})
		return err
	})
}

// withLockedGoal runs fn in a transaction holding the goal row lock, so concurrent
// contributions and withdrawals cannot both pass the withdrawal guard.
func (s *Goals) withLockedGoal(ctx context.Context, userID, id uuid.UUID, fn func(*db.Queries, db.SavingsGoal, int64) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	g, err := q.LockGoal(ctx, db.LockGoalParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	saved, err := q.GoalSaved(ctx, id)
	if err != nil {
		return err
	}
	if err := fn(q, g, saved); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func checkContribution(saved, delta int64, archived bool) error {
	err := goal.CheckContribution(saved, delta, archived)
	switch {
	case errors.Is(err, goal.ErrZeroAmount):
		return &ValidationError{"amount.amountCents", "must not be zero"}
	case errors.Is(err, goal.ErrArchived):
		return &ConflictError{"The goal is archived; unarchive it before adding money."}
	case errors.Is(err, goal.ErrBelowZero):
		return &ConflictError{"The goal's saved total cannot go below zero."}
	}
	return err
}

func (s *Goals) getView(ctx context.Context, q *db.Queries, userID, id uuid.UUID) (GoalView, error) {
	row, err := q.GetGoal(ctx, db.GetGoalParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return GoalView{}, ErrNotFound
	}
	if err != nil {
		return GoalView{}, err
	}
	return s.view(row.SavingsGoal, row.SavedCents), nil
}
