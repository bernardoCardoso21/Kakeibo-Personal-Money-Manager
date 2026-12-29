package migrations_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/BernardoCardoso/kakeibo/server/migrations"
)

func startPostgres(t *testing.T) *sql.DB {
	t.Helper()
	if testing.Short() {
		t.Skip("needs Docker")
	}
	ctx := context.Background()
	ctr, err := postgres.Run(ctx, "postgres:16-alpine", postgres.BasicWaitStrategies())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ctr.Terminate(context.Background()) })
	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestUpDownUp(t *testing.T) {
	db := startPostgres(t)
	ctx := context.Background()
	p, err := migrations.NewProvider(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	if n := countUserTables(t, db); n < 9 {
		t.Fatalf("after up: %d tables, want at least 9", n)
	}
	if _, err := p.DownTo(ctx, 0); err != nil {
		t.Fatalf("down: %v", err)
	}
	if n := countUserTables(t, db); n != 0 {
		t.Fatalf("after down: %d tables left", n)
	}
	var fns int
	if err := db.QueryRow(`SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace
		WHERE n.nspname = 'public'`).Scan(&fns); err != nil {
		t.Fatal(err)
	}
	if fns != 0 {
		t.Fatalf("after down: %d functions left", fns)
	}
	if _, err := p.Up(ctx); err != nil {
		t.Fatalf("up again: %v", err)
	}
}

func countUserTables(t *testing.T, db *sql.DB) int {
	t.Helper()
	var n int
	err := db.QueryRow(`SELECT count(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_name <> 'goose_db_version'`).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	return n
}

type fixture struct {
	db                 *sql.DB
	user, bank1, bank2 string
	food, salary       string
}

func setup(t *testing.T) fixture {
	t.Helper()
	db := startPostgres(t)
	p, err := migrations.NewProvider(db)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Up(context.Background()); err != nil {
		t.Fatal(err)
	}
	f := fixture{db: db}
	f.user = scalar(t, db, `INSERT INTO users (email, password_hash) VALUES ('a@example.com', 'x') RETURNING id`)
	f.bank1 = scalar(t, db, `INSERT INTO sources (user_id, name, kind, opening_balance_cents) VALUES ($1, 'Bank 1', 'bank', 100000) RETURNING id`, f.user)
	f.bank2 = scalar(t, db, `INSERT INTO sources (user_id, name, kind) VALUES ($1, 'Bank 2', 'bank') RETURNING id`, f.user)
	f.food = scalar(t, db, `SELECT id FROM categories WHERE user_id = $1 AND name = 'Food'`, f.user)
	f.salary = scalar(t, db, `SELECT id FROM categories WHERE user_id = $1 AND name = 'Salary'`, f.user)
	return f
}

func scalar(t *testing.T, db *sql.DB, q string, args ...any) string {
	t.Helper()
	var s string
	if err := db.QueryRow(q, args...).Scan(&s); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return s
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func mustFail(t *testing.T, db *sql.DB, name, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err == nil {
		t.Errorf("%s: expected a constraint violation, got none", name)
	}
}

func TestSchema(t *testing.T) {
	f := setup(t)
	db := f.db

	t.Run("system categories seeded on user insert", func(t *testing.T) {
		var expense, income int
		err := db.QueryRow(`SELECT
			count(*) FILTER (WHERE kind = 'expense'), count(*) FILTER (WHERE kind = 'income')
			FROM categories WHERE user_id = $1 AND is_system`, f.user).Scan(&expense, &income)
		if err != nil {
			t.Fatal(err)
		}
		if expense != 7 || income != 4 {
			t.Fatalf("seeded expense=%d income=%d, want 7 and 4", expense, income)
		}
		for _, name := range []string{"Food", "TCGs", "Trips", "Subscriptions", "Health", "Utilities", "Other", "Salary", "Cardmarket sales", "Metafy", "Other income"} {
			scalar(t, db, `SELECT id FROM categories WHERE user_id = $1 AND name = $2`, f.user, name)
		}
	})

	t.Run("balances follow ADR-0003 sign rules", func(t *testing.T) {
		const ins = `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id, category_id, income_kind, direction)
			VALUES ($1, $2, $3, '2026-12-10', $4, $5, $6, $7, $8)`
		mustExec(t, db, ins, f.user, "expense", 1250, f.bank1, nil, f.food, nil, nil)
		mustExec(t, db, ins, f.user, "income", 5000, f.bank1, nil, f.salary, "regular", nil)
		mustExec(t, db, ins, f.user, "transfer", 10000, f.bank1, f.bank2, nil, nil, nil)
		mustExec(t, db, ins, f.user, "adjustment", 500, f.bank1, nil, nil, nil, "decrease")
		mustExec(t, db, ins, f.user, "adjustment", 300, f.bank2, nil, nil, nil, "increase")

		got := map[string]int64{}
		rows, err := db.Query(`SELECT source_id, balance_cents FROM source_balances WHERE user_id = $1`, f.user)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var id string
			var bal int64
			if err := rows.Scan(&id, &bal); err != nil {
				t.Fatal(err)
			}
			got[id] = bal
		}
		if want := int64(100000 - 1250 + 5000 - 10000 - 500); got[f.bank1] != want {
			t.Errorf("bank1 = %d, want %d", got[f.bank1], want)
		}
		if want := int64(10000 + 300); got[f.bank2] != want {
			t.Errorf("bank2 = %d, want %d", got[f.bank2], want)
		}
	})

	t.Run("transaction constraints", func(t *testing.T) {
		const ins = `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id, category_id, income_kind, direction, adds_to_budget)
			VALUES ($1, $2, $3, '2026-12-10', $4, $5, $6, $7, $8, $9)`
		mustFail(t, db, "zero amount", ins, f.user, "expense", 0, f.bank1, nil, f.food, nil, nil, false)
		mustFail(t, db, "negative amount", ins, f.user, "expense", -1, f.bank1, nil, f.food, nil, nil, false)
		mustFail(t, db, "unknown type", ins, f.user, "refund", 1, f.bank1, nil, f.food, nil, nil, false)
		mustFail(t, db, "transfer to same source", ins, f.user, "transfer", 1, f.bank1, f.bank1, nil, nil, nil, false)
		mustFail(t, db, "transfer without target", ins, f.user, "transfer", 1, f.bank1, nil, nil, nil, nil, false)
		mustFail(t, db, "transfer with category", ins, f.user, "transfer", 1, f.bank1, f.bank2, f.food, nil, nil, false)
		mustFail(t, db, "expense with target", ins, f.user, "expense", 1, f.bank1, f.bank2, f.food, nil, nil, false)
		mustFail(t, db, "expense without category", ins, f.user, "expense", 1, f.bank1, nil, nil, nil, nil, false)
		mustFail(t, db, "income without kind", ins, f.user, "income", 1, f.bank1, nil, f.salary, nil, nil, false)
		mustFail(t, db, "expense with income kind", ins, f.user, "expense", 1, f.bank1, nil, f.food, "extra", nil, false)
		mustFail(t, db, "adjustment without direction", ins, f.user, "adjustment", 1, f.bank1, nil, nil, nil, nil, false)
		mustFail(t, db, "expense with direction", ins, f.user, "expense", 1, f.bank1, nil, f.food, nil, "increase", false)
		mustFail(t, db, "adds_to_budget on regular income", ins, f.user, "income", 1, f.bank1, nil, f.salary, "regular", nil, true)
		mustExec(t, db, ins, f.user, "income", 1, f.bank1, nil, f.salary, "extra", nil, true)
	})

	t.Run("cross-user references are rejected", func(t *testing.T) {
		other := scalar(t, db, `INSERT INTO users (email, password_hash) VALUES ('b@example.com', 'x') RETURNING id`)
		mustFail(t, db, "other user's source", `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
			SELECT $1, 'expense', 1, '2026-12-10', $2, id FROM categories WHERE user_id = $1 AND name = 'Food'`, other, f.bank1)
		mustFail(t, db, "other user's category", `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
			VALUES ($1, 'expense', 1, '2026-12-10', $2, $3)`, other, scalar(t, db, `INSERT INTO sources (user_id, name, kind) VALUES ($1, 'B', 'cash') RETURNING id`, other), f.food)
	})

	t.Run("email is unique case-insensitively", func(t *testing.T) {
		mustFail(t, db, "duplicate email", `INSERT INTO users (email, password_hash) VALUES ('A@Example.com', 'x')`)
	})

	t.Run("recurring occurrence is unique and survives rule deletion", func(t *testing.T) {
		rule := scalar(t, db, `INSERT INTO recurring_rules (user_id, type, amount_cents, source_id, category_id, frequency, day_of_month, start_date, next_run_date)
			VALUES ($1, 'expense', 1399, $2, $3, 'monthly', 15, '2026-12-15', '2026-12-15') RETURNING id`, f.user, f.bank1, f.food)
		const post = `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, recurring_rule_id, occurrence_date)
			VALUES ($1, 'expense', 1399, '2026-12-15', $2, $3, $4, '2026-12-15')`
		mustExec(t, db, post, f.user, f.bank1, f.food, rule)
		mustFail(t, db, "duplicate occurrence", post, f.user, f.bank1, f.food, rule)

		res, err := db.Exec(post+` ON CONFLICT (recurring_rule_id, occurrence_date) DO NOTHING`, f.user, f.bank1, f.food, rule)
		if err != nil {
			t.Fatal(err)
		}
		if n, _ := res.RowsAffected(); n != 0 {
			t.Fatalf("ON CONFLICT DO NOTHING inserted %d rows", n)
		}
		mustFail(t, db, "rule without occurrence date", `INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, recurring_rule_id)
			VALUES ($1, 'expense', 1, '2026-12-15', $2, $3, $4)`, f.user, f.bank1, f.food, rule)

		mustExec(t, db, `DELETE FROM recurring_rules WHERE id = $1`, rule)
		var n int
		if err := db.QueryRow(`SELECT count(*) FROM transactions WHERE occurrence_date = '2026-12-15' AND recurring_rule_id IS NULL AND amount_cents = 1399`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 1 {
			t.Fatalf("posted occurrences after rule delete = %d, want 1", n)
		}
	})

	t.Run("recurring rule constraints", func(t *testing.T) {
		const ins = `INSERT INTO recurring_rules (user_id, type, amount_cents, source_id, category_id, income_kind, frequency, interval_count, day_of_month, weekday, start_date, end_date, next_run_date)
			VALUES ($1, $2, 100, $3, $4, $5, $6, $7, $8, $9, '2026-12-01', $10, '2026-12-01')`
		mustFail(t, db, "zero interval", ins, f.user, "expense", f.bank1, f.food, nil, "daily", 0, nil, nil, nil)
		mustFail(t, db, "day 32", ins, f.user, "expense", f.bank1, f.food, nil, "monthly", 1, 32, nil, nil)
		mustFail(t, db, "weekday 8", ins, f.user, "expense", f.bank1, f.food, nil, "weekly", 1, nil, 8, nil)
		mustFail(t, db, "transfer rule", ins, f.user, "transfer", f.bank1, f.food, nil, "daily", 1, nil, nil, nil)
		mustFail(t, db, "income rule without kind", ins, f.user, "income", f.bank1, f.salary, nil, "monthly", 1, 25, nil, nil)
		mustFail(t, db, "end before start", ins, f.user, "expense", f.bank1, f.food, nil, "daily", 1, nil, nil, "2026-11-30")
		mustExec(t, db, ins, f.user, "income", f.bank1, f.salary, "regular", "monthly", 1, 25, nil, nil)
	})

	t.Run("monthly budget", func(t *testing.T) {
		mustExec(t, db, `INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, '2026-12-01', 150000)`, f.user)
		mustFail(t, db, "duplicate month", `INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, '2026-12-01', 1)`, f.user)
		mustFail(t, db, "not first of month", `INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, '2027-01-02', 1)`, f.user)
		mustFail(t, db, "negative budget", `INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, '2027-02-01', -1)`, f.user)
	})

	t.Run("named budget constraints", func(t *testing.T) {
		const ins = `INSERT INTO named_budgets (user_id, name, amount_cents, period, interval_weeks, start_week) VALUES ($1, $2, $3, $4, $5, $6)`
		mustFail(t, db, "zero amount", ins, f.user, "zero amount", 0, "month", nil, nil)
		mustFail(t, db, "unknown period", ins, f.user, "unknown period", 1, "day", nil, nil)
		mustFail(t, db, "interval 0", ins, f.user, "interval 0", 1, "weeks", 0, "2026-12-07")
		mustFail(t, db, "interval 53", ins, f.user, "interval 53", 1, "weeks", 53, "2026-12-07")
		mustFail(t, db, "Tuesday start week", ins, f.user, "Tuesday start week", 1, "weeks", 2, "2026-12-08")
		mustFail(t, db, "weeks without interval", ins, f.user, "weeks without interval", 1, "weeks", nil, "2026-12-07")
		mustFail(t, db, "weeks without start week", ins, f.user, "weeks without start week", 1, "weeks", 2, nil)
		mustFail(t, db, "weeks without either field", ins, f.user, "weeks without either field", 1, "weeks", nil, nil)
		mustFail(t, db, "month with interval", ins, f.user, "month with interval", 1, "month", 2, nil)
		mustFail(t, db, "year with start week", ins, f.user, "year with start week", 1, "year", nil, "2026-12-07")
		mustExec(t, db, ins, f.user, "weeks", 1, "weeks", 52, "2026-12-07")
		mustExec(t, db, ins, f.user, "month", 1, "month", nil, nil)
	})

	t.Run("category tax constraints", func(t *testing.T) {
		const upd = `UPDATE categories SET tax_rate_bps = $2, tax_payments = $3, tax_from = $4 WHERE id = $1`
		mustFail(t, db, "zero rate", upd, f.salary, 0, false, "2026-01-01")
		mustFail(t, db, "rate over 100%", upd, f.salary, 10001, false, "2026-01-01")
		mustFail(t, db, "rate without date", upd, f.salary, 2500, false, nil)
		mustFail(t, db, "date without rate", upd, f.salary, nil, false, "2026-01-01")
		mustFail(t, db, "payments on income", upd, f.salary, nil, true, "2026-01-01")
		mustFail(t, db, "rate on expense", upd, f.food, 2500, false, "2026-01-01")
		mustFail(t, db, "payments without date", upd, f.food, nil, true, nil)
		mustExec(t, db, upd, f.salary, 10000, false, "2026-01-01")
		mustExec(t, db, upd, f.food, nil, true, "2026-01-01")
	})

	t.Run("goals and contributions", func(t *testing.T) {
		goal := scalar(t, db, `INSERT INTO savings_goals (user_id, name, target_cents, deadline) VALUES ($1, 'Japan move', 500000, '2027-04-01') RETURNING id`, f.user)
		mustExec(t, db, `INSERT INTO goal_contributions (goal_id, amount_cents, date) VALUES ($1, 100000, '2026-12-10')`, goal)
		mustExec(t, db, `INSERT INTO goal_contributions (goal_id, amount_cents, date) VALUES ($1, -5000, '2026-12-11')`, goal)
		mustFail(t, db, "zero contribution", `INSERT INTO goal_contributions (goal_id, amount_cents, date) VALUES ($1, 0, '2026-12-11')`, goal)
		mustFail(t, db, "zero target", `INSERT INTO savings_goals (user_id, name, target_cents) VALUES ($1, 'x', 0)`, f.user)
	})

	t.Run("indexes from the phase 1 tasks exist", func(t *testing.T) {
		for _, name := range []string{
			"transactions_user_date_idx", "transactions_user_category_date_idx",
			"transactions_source_idx", "transactions_to_source_idx", "recurring_rules_due_idx",
		} {
			scalar(t, db, `SELECT indexname FROM pg_indexes WHERE schemaname = 'public' AND indexname = $1`, name)
		}
	})

	t.Run("unused source balance equals opening balance", func(t *testing.T) {
		src := scalar(t, db, `INSERT INTO sources (user_id, name, kind, opening_balance_cents) VALUES ($1, 'Cash', 'cash', 4200) RETURNING id`, f.user)
		if got := scalar(t, db, `SELECT balance_cents::text FROM source_balances WHERE source_id = $1`, src); got != "4200" {
			t.Fatalf("balance = %s, want 4200", got)
		}
	})

	t.Run("category with transactions cannot be deleted", func(t *testing.T) {
		mustFail(t, db, "delete used category", `DELETE FROM categories WHERE id = $1`, f.food)
	})

	t.Run("source with transactions cannot be deleted", func(t *testing.T) {
		mustFail(t, db, "delete used source", `DELETE FROM sources WHERE id = $1`, f.bank1)
		unused := scalar(t, db, `INSERT INTO sources (user_id, name, kind) VALUES ($1, 'Metafy', 'platform') RETURNING id`, f.user)
		mustExec(t, db, `DELETE FROM sources WHERE id = $1`, unused)
	})

	t.Run("refresh tokens", func(t *testing.T) {
		const ins = `INSERT INTO refresh_tokens (user_id, family_id, token_hash, expires_at) VALUES ($1, gen_random_uuid(), 'h1', $2)`
		mustExec(t, db, ins, f.user, time.Now().Add(time.Hour))
		mustFail(t, db, "duplicate hash", ins, f.user, time.Now().Add(time.Hour))
	})

	t.Run("deleting a user cascades", func(t *testing.T) {
		mustExec(t, db, `DELETE FROM users WHERE id = $1`, f.user)
		var n int
		if err := db.QueryRow(`SELECT (SELECT count(*) FROM transactions) + (SELECT count(*) FROM sources WHERE user_id = $1)`, f.user).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != 0 {
			t.Fatalf("%d rows left after user delete", n)
		}
	})
}
