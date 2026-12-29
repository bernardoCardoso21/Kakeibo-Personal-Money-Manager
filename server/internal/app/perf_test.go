package app_test

import (
	"os"
	"slices"
	"testing"
	"time"
)

// TestListAndSummaryLatency checks NFR-05: p95 under 150 ms with 10k transactions.
// Timing depends on the machine, so it only runs with KAKEIBO_PERF=1.
func TestListAndSummaryLatency(t *testing.T) {
	if os.Getenv("KAKEIBO_PERF") != "1" {
		t.Skip("set KAKEIBO_PERF=1 to measure NFR-05 latency")
	}
	e := newBudEnvDefault(t)
	bank := e.create("Bank", "bank", cents(100000))
	cash := e.create("Cash", "cash", nil)
	e.exec(`
		INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind, adds_to_budget, note)
		SELECT $1,
		       CASE WHEN g % 10 = 0 THEN 'income' ELSE 'expense' END,
		       100 + (g * 37) % 20000,
		       DATE '2026-12-31' - (g % 730),
		       CASE WHEN g % 3 = 0 THEN $3::uuid ELSE $2::uuid END,
		       CASE WHEN g % 10 = 0 THEN inc.id ELSE exp.id END,
		       CASE WHEN g % 10 = 0 THEN (CASE WHEN g % 20 = 0 THEN 'extra' ELSE 'regular' END) END,
		       g % 20 = 0,
		       'note ' || g || CASE WHEN g % 50 = 0 THEN ' booster box' ELSE '' END
		FROM generate_series(1, 10000) g
		CROSS JOIN LATERAL (SELECT id FROM categories WHERE user_id = $1 AND kind = 'expense'
		                    ORDER BY sort_order OFFSET g % 6 LIMIT 1) exp
		CROSS JOIN LATERAL (SELECT id FROM categories WHERE user_id = $1 AND kind = 'income'
		                    ORDER BY sort_order OFFSET g % 3 LIMIT 1) inc`,
		e.userA, bank.ID, cash.ID)
	e.exec(`INSERT INTO monthly_budgets (user_id, month, amount_cents) VALUES ($1, '2025-01-01', 150000)`, e.userA)
	e.exec(`UPDATE categories SET tax_rate_bps = 2500, tax_from = '2024-01-01' WHERE user_id = $1 AND kind = 'income'`, e.userA)
	e.exec(`UPDATE categories SET tax_payments = true, tax_from = '2024-01-01' WHERE user_id = $1 AND name = 'Food'`, e.userA)
	e.exec(`ANALYZE`)

	const budget = 150 * time.Millisecond
	for _, path := range []string{
		"/transactions?limit=50",
		"/transactions?q=booster&limit=50",
		"/transactions?from=2026-01-01&to=2026-12-31&minCents=5000&limit=50",
		"/summary/day/2026-12-10",
		"/summary/week/2026-W50",
		"/summary/month/2026-12",
		"/summary/income-trend?months=24",
		"/dashboard",
		"/forecast?months=12",
		"/tax-reserve",
	} {
		durations := make([]time.Duration, 0, 100)
		for range 100 {
			start := time.Now()
			wantStatus(t, e.a("GET", path, nil), 200)
			durations = append(durations, time.Since(start))
		}
		slices.Sort(durations)
		p95 := durations[94]
		t.Logf("%-70s p50=%v p95=%v", path, durations[49], p95)
		if p95 > budget {
			t.Errorf("%s: p95 %v exceeds %v", path, p95, budget)
		}
	}
}
