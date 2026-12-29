package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/demo"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

const (
	DemoEmail = "demo@example.com"
	DemoSeed  = 1

	demoLockKey = 7411
)

var ErrNotDemoDatabase = errors.New("this database is not marked as the demo database")

// Demo owns the public demo's data. Every write is scoped to the demo user, and nothing runs
// unless the database carries the demo marker or holds no user besides the demo user.
type Demo struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewDemo(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *Demo {
	return &Demo{pool: pool, now: now, loc: loc}
}

// Reset replaces the demo user's data with a freshly generated dataset ending today.
func (d *Demo) Reset(ctx context.Context) error {
	local := d.now().In(d.loc)
	today := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC)
	data := demo.Generate(DemoSeed, today)

	tx, err := d.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", demoLockKey); err != nil {
		return err
	}

	var marked bool
	if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM demo_marker)").Scan(&marked); err != nil {
		return err
	}
	if !marked {
		var others int
		if err := tx.QueryRow(ctx, "SELECT count(*) FROM users WHERE lower(email) <> $1", DemoEmail).Scan(&others); err != nil {
			return err
		}
		if others > 0 {
			return ErrNotDemoDatabase
		}
		if _, err := tx.Exec(ctx, "INSERT INTO demo_marker DEFAULT VALUES"); err != nil {
			return err
		}
	}

	userID, err := demoUser(ctx, tx)
	if err != nil {
		return err
	}
	if err := clearDemoData(ctx, tx, userID); err != nil {
		return err
	}
	if err := insertDemoData(ctx, tx, userID, data); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func demoUser(ctx context.Context, tx pgx.Tx) (uuid.UUID, error) {
	var id uuid.UUID
	err := tx.QueryRow(ctx, "SELECT id FROM users WHERE lower(email) = $1", DemoEmail).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.Nil, err
	}
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return uuid.Nil, err
	}
	hash, err := auth.HashPassword(hex.EncodeToString(b))
	if err != nil {
		return uuid.Nil, err
	}
	err = tx.QueryRow(ctx, "INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id", DemoEmail, hash).Scan(&id)
	return id, err
}

func clearDemoData(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	for _, q := range []string{
		"DELETE FROM goal_contributions WHERE goal_id IN (SELECT id FROM savings_goals WHERE user_id = $1)",
		"DELETE FROM savings_goals WHERE user_id = $1",
		"DELETE FROM transactions WHERE user_id = $1",
		"DELETE FROM recurring_rules WHERE user_id = $1",
		"DELETE FROM monthly_budgets WHERE user_id = $1",
		"DELETE FROM named_budgets WHERE user_id = $1",
		"DELETE FROM sources WHERE user_id = $1",
		"DELETE FROM categories WHERE user_id = $1",
		"DELETE FROM refresh_tokens WHERE user_id = $1",
		"SELECT seed_system_categories($1)",
	} {
		if _, err := tx.Exec(ctx, q, userID); err != nil {
			return err
		}
	}
	return nil
}

func insertDemoData(ctx context.Context, tx pgx.Tx, userID uuid.UUID, data demo.Dataset) error {
	sources := map[string]uuid.UUID{}
	for _, s := range data.Sources {
		var id uuid.UUID
		if err := tx.QueryRow(ctx,
			`INSERT INTO sources (user_id, name, kind, opening_balance_cents, color, icon)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			userID, s.Name, s.Kind, s.OpeningCents, s.Color, s.Icon).Scan(&id); err != nil {
			return err
		}
		sources[s.Key] = id
	}

	categories := map[string]uuid.UUID{}
	rows, err := tx.Query(ctx, "SELECT id, kind, name FROM categories WHERE user_id = $1", userID)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id uuid.UUID
		var kind, name string
		if err := rows.Scan(&id, &kind, &name); err != nil {
			rows.Close()
			return err
		}
		categories[kind+"/"+name] = id
	}
	if err := rows.Err(); err != nil {
		return err
	}
	category := func(kind, name string) (*uuid.UUID, error) {
		if name == "" {
			return nil, nil
		}
		id, ok := categories[kind+"/"+name]
		if !ok {
			return nil, fmt.Errorf("demo data uses unknown %s category %q", kind, name)
		}
		return &id, nil
	}

	rules := map[string]uuid.UUID{}
	for _, r := range data.Rules {
		cat, err := category(r.Type, r.Category)
		if err != nil {
			return err
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx,
			`INSERT INTO recurring_rules (user_id, type, amount_cents, source_id, category_id, income_kind, note,
			     frequency, day_of_month, start_date, next_run_date)
			 VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), $7, $8, $9, $10, $11) RETURNING id`,
			userID, r.Type, r.AmountCents, sources[r.Source], cat, r.IncomeKind, r.Note,
			r.Frequency, r.DayOfMonth, r.StartDate, r.NextRunDate).Scan(&id); err != nil {
			return err
		}
		rules[r.Key] = id
	}

	batch := &pgx.Batch{}
	for _, t := range data.Transactions {
		cat, err := category(t.Type, t.Category)
		if err != nil {
			return err
		}
		var to, rule *uuid.UUID
		var occurrence *time.Time
		if t.ToSource != "" {
			id := sources[t.ToSource]
			to = &id
		}
		if t.Rule != "" {
			id := rules[t.Rule]
			rule, occurrence = &id, &t.OccurrenceDay
		}
		batch.Queue(
			`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id, category_id,
			     income_kind, adds_to_budget, note, recurring_rule_id, occurrence_date)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, NULLIF($8, ''), $9, $10, $11, $12)`,
			userID, t.Type, t.AmountCents, t.Date, sources[t.Source], to, cat, t.IncomeKind, t.AddsToBudget, t.Note, rule, occurrence)
	}
	for _, b := range data.Budgets {
		batch.Queue("INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, $2, $3)", userID, b.Month, b.AmountCents)
	}
	for _, r := range data.TaxRates {
		cat, err := category("income", r.Category)
		if err != nil {
			return err
		}
		batch.Queue("UPDATE categories SET tax_rate_bps = $3, tax_from = $4 WHERE user_id = $1 AND id = $2", userID, cat, r.RateBps, r.From)
	}
	for _, b := range data.NamedBudgets {
		var startWeek *time.Time
		if !b.StartWeek.IsZero() {
			startWeek = &b.StartWeek
		}
		var id uuid.UUID
		if err := tx.QueryRow(ctx,
			`INSERT INTO named_budgets (user_id, name, amount_cents, period, interval_weeks, start_week)
			 VALUES ($1, $2, $3, $4, NULLIF($5, 0), $6) RETURNING id`,
			userID, b.Name, b.AmountCents, b.Period, b.IntervalWeeks, startWeek).Scan(&id); err != nil {
			return err
		}
		for _, name := range b.Categories {
			cat, err := category("expense", name)
			if err != nil {
				return err
			}
			batch.Queue("INSERT INTO named_budget_categories (user_id, budget_id, category_id) VALUES ($1, $2, $3)", userID, id, cat)
		}
	}
	for _, g := range data.Goals {
		var id uuid.UUID
		if err := tx.QueryRow(ctx,
			`INSERT INTO savings_goals (user_id, name, target_cents, deadline, color, icon)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			userID, g.Name, g.TargetCents, g.Deadline, g.Color, g.Icon).Scan(&id); err != nil {
			return err
		}
		for _, c := range g.Contributions {
			batch.Queue("INSERT INTO goal_contributions (goal_id, amount_cents, date, note) VALUES ($1, $2, $3, $4)",
				id, c.AmountCents, c.Date, c.Note)
		}
	}
	res := tx.SendBatch(ctx, batch)
	for i := 0; i < batch.Len(); i++ {
		if _, err := res.Exec(); err != nil {
			_ = res.Close()
			return err
		}
	}
	return res.Close()
}

// CheckDemoIsolation proves, on the database actually connected, that demo mode and the demo
// marker agree: demo mode needs the marker, and normal mode must not have it.
func CheckDemoIsolation(ctx context.Context, pool *pgxpool.Pool, demoMode bool) error {
	var hasTable, marked bool
	if err := pool.QueryRow(ctx, "SELECT to_regclass('demo_marker') IS NOT NULL").Scan(&hasTable); err != nil {
		return err
	}
	if hasTable {
		if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM demo_marker)").Scan(&marked); err != nil {
			return err
		}
	}
	switch {
	case demoMode && !marked:
		return ErrNotDemoDatabase
	case !demoMode && marked:
		return errors.New("DEMO_MODE is off but this database is marked as the demo database")
	}
	return nil
}

// DemoLogin opens a session for the demo user without a password. It only works on the demo database.
func (a *Auth) DemoLogin(ctx context.Context) (Session, error) {
	var marked bool
	if err := a.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM demo_marker)").Scan(&marked); err != nil {
		return Session{}, err
	}
	if !marked {
		return Session{}, ErrNotDemoDatabase
	}
	u, err := db.New(a.pool).GetUserByEmail(ctx, DemoEmail)
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, err
	}
	return a.issue(ctx, db.New(a.pool), u.ID, uuid.New())
}
