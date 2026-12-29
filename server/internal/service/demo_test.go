package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/demo"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

var lisbon = func() *time.Location {
	l, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		panic(err)
	}
	return l
}()

type clock struct{ t time.Time }

func (c *clock) Now() time.Time { return c.t }

func newDemo(t *testing.T) (*pgxpool.Pool, *clock, *service.Demo) {
	t.Helper()
	pool := testdb.New(t)
	c := &clock{t: time.Date(2026, 12, 16, 10, 0, 0, 0, lisbon)}
	return pool, c, service.NewDemo(pool, c.Now, lisbon)
}

func count(t *testing.T, pool *pgxpool.Pool, query string, args ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDemoResetLoadsTheGeneratedDataset(t *testing.T) {
	pool, _, d := newDemo(t)
	if err := d.Reset(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := demo.Generate(service.DemoSeed, time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC))
	if got := count(t, pool, "SELECT count(*) FROM transactions"); got != len(want.Transactions) {
		t.Errorf("transactions = %d, want %d", got, len(want.Transactions))
	}
	for table, n := range map[string]int{"sources": 4, "savings_goals": 2, "recurring_rules": len(want.Rules), "monthly_budgets": len(want.Budgets)} {
		if got := count(t, pool, "SELECT count(*) FROM "+table); got != n {
			t.Errorf("%s = %d, want %d", table, got, n)
		}
	}
	if got := count(t, pool, "SELECT count(*) FROM users WHERE email = $1", service.DemoEmail); got != 1 {
		t.Errorf("demo users = %d, want 1", got)
	}
	if got := count(t, pool, "SELECT count(*) FROM source_balances WHERE balance_cents < 0"); got != 0 {
		t.Errorf("%d sources have a negative balance", got)
	}
}

func TestDemoResetIsIdempotent(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	snapshot := func() [6]int {
		return [6]int{
			count(t, pool, "SELECT count(*) FROM transactions"),
			count(t, pool, "SELECT count(*) FROM sources"),
			count(t, pool, "SELECT count(*) FROM categories"),
			count(t, pool, "SELECT count(*) FROM goal_contributions"),
			count(t, pool, "SELECT count(*) FROM users"),
			count(t, pool, "SELECT coalesce(sum(balance_cents), 0)::int FROM source_balances"),
		}
	}
	first := snapshot()
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if second := snapshot(); second != first {
		t.Fatalf("second reset changed the data: %v then %v", first, second)
	}
	if got := count(t, pool, "SELECT count(*) FROM demo_marker"); got != 1 {
		t.Fatalf("markers = %d, want 1", got)
	}
}

func TestDemoResetMovesTheDataToToday(t *testing.T) {
	pool, c, d := newDemo(t)
	ctx := context.Background()
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	c.t = c.t.AddDate(0, 0, 3)
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if got := count(t, pool, "SELECT count(*) FROM transactions WHERE date = '2026-12-19'"); got == 0 {
		t.Fatal("no transactions on the new today")
	}
	if got := count(t, pool, "SELECT count(*) FROM transactions WHERE date > '2026-12-19'"); got != 0 {
		t.Fatalf("%d transactions after today", got)
	}
}

func TestDemoResetRefusesADatabaseWithRealUsers(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	q := db.New(pool)
	owner, err := q.CreateUser(ctx, db.CreateUserParams{Email: "owner@example.com", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO sources (user_id, name, kind) VALUES ($1, 'Real bank', 'bank')", owner.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.Reset(ctx); !errors.Is(err, service.ErrNotDemoDatabase) {
		t.Fatalf("Reset error = %v, want ErrNotDemoDatabase", err)
	}
	if got := count(t, pool, "SELECT count(*) FROM sources WHERE name = 'Real bank'"); got != 1 {
		t.Fatal("the real user's source was touched")
	}
	if got := count(t, pool, "SELECT count(*) FROM demo_marker"); got != 0 {
		t.Fatal("a marker was written to a database with real users")
	}
}

func TestDemoResetLeavesOtherUsersAlone(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	other, err := db.New(pool).CreateUser(ctx, db.CreateUserParams{Email: "other@example.com", PasswordHash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO sources (user_id, name, kind) VALUES ($1, 'Other bank', 'bank')", other.ID); err != nil {
		t.Fatal(err)
	}
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if got := count(t, pool, "SELECT count(*) FROM sources WHERE user_id = $1", other.ID); got != 1 {
		t.Fatalf("other user's sources = %d, want 1", got)
	}
}

func TestCheckDemoIsolation(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	if err := service.CheckDemoIsolation(ctx, pool, false); err != nil {
		t.Fatalf("normal mode on an unmarked database: %v", err)
	}
	if err := service.CheckDemoIsolation(ctx, pool, true); !errors.Is(err, service.ErrNotDemoDatabase) {
		t.Fatalf("demo mode on an unmarked database: %v, want ErrNotDemoDatabase", err)
	}
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if err := service.CheckDemoIsolation(ctx, pool, true); err != nil {
		t.Fatalf("demo mode on the demo database: %v", err)
	}
	if err := service.CheckDemoIsolation(ctx, pool, false); err == nil {
		t.Fatal("normal mode on the demo database was allowed")
	}
}

func TestDemoLogin(t *testing.T) {
	pool, c, d := newDemo(t)
	ctx := context.Background()
	tokens, err := auth.NewTokenIssuer([]byte("0123456789abcdef0123456789abcdef"), 15*time.Minute, c.Now)
	if err != nil {
		t.Fatal(err)
	}
	a := service.NewAuth(pool, tokens, time.Hour, c.Now)

	if _, err := a.DemoLogin(ctx); !errors.Is(err, service.ErrNotDemoDatabase) {
		t.Fatalf("DemoLogin before reset: %v, want ErrNotDemoDatabase", err)
	}
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	s, err := a.DemoLogin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.Refresh(ctx, s.RefreshToken); err != nil {
		t.Fatalf("the demo session cannot refresh: %v", err)
	}
	if _, err := a.Login(ctx, service.DemoEmail, "password"); !errors.Is(err, service.ErrUnauthorized) {
		t.Fatalf("password login as the demo user: %v, want ErrUnauthorized", err)
	}
}

func TestCheckDemoIsolationBeforeMigrations(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "DROP TABLE demo_marker"); err != nil {
		t.Fatal(err)
	}
	if err := service.CheckDemoIsolation(ctx, pool, true); !errors.Is(err, service.ErrNotDemoDatabase) {
		t.Fatalf("demo mode before migrations: %v, want ErrNotDemoDatabase", err)
	}
	if err := service.CheckDemoIsolation(ctx, pool, false); err != nil {
		t.Fatalf("normal mode before migrations: %v", err)
	}
}

func TestDemoResetReplacesNamedBudgets(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		WITH b AS (
			INSERT INTO named_budgets (user_id, name, amount_cents, period)
			SELECT id, 'Visitor budget', 1000, 'month' FROM users WHERE email = $1
			RETURNING id, user_id
		)
		INSERT INTO named_budget_categories (user_id, budget_id, category_id)
		SELECT b.user_id, b.id, c.id FROM b JOIN categories c ON c.user_id = b.user_id AND c.kind = 'expense' AND c.name = 'Food'`,
		service.DemoEmail); err != nil {
		t.Fatal(err)
	}
	if err := d.Reset(ctx); err != nil {
		t.Fatal(err)
	}

	var got string
	if err := pool.QueryRow(ctx, `
		SELECT string_agg(concat_ws(' ', b.name, b.amount_cents, b.period, b.interval_weeks, b.start_week, c.name), ', ' ORDER BY b.name, c.name)
		FROM named_budgets b
		JOIN named_budget_categories bc ON bc.budget_id = b.id
		JOIN categories c ON c.id = bc.category_id`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	want := "Groceries 15000 weeks 2 2026-06-01 Food, Hobbies 150000 year TCGs, Hobbies 150000 year Trips"
	if got != want {
		t.Errorf("named budgets = %q, want %q", got, want)
	}
	if n := count(t, pool, "SELECT count(*) FROM named_budgets"); n != 2 {
		t.Errorf("named budgets = %d, want 2", n)
	}
}

func TestDemoResetRestoresTaxRates(t *testing.T) {
	pool, _, d := newDemo(t)
	ctx := context.Background()
	for range 2 {
		if err := d.Reset(ctx); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := pool.QueryRow(ctx, `
			SELECT string_agg(concat_ws(' ', name, tax_rate_bps, tax_from), ', ' ORDER BY name)
			FROM categories WHERE tax_from IS NOT NULL`).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if want := "Cardmarket sales 2000 2026-06-01, Metafy 2500 2026-06-01"; got != want {
			t.Errorf("tax rates = %q, want %q", got, want)
		}
		if _, err := pool.Exec(ctx, "UPDATE categories SET tax_rate_bps = NULL, tax_from = NULL"); err != nil {
			t.Fatal(err)
		}
	}
}
