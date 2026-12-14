package app_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func trBody(from, to string, c int64) map[string]any {
	return map[string]any{"fromSourceId": from, "toSourceId": to, "amount": eur(c), "date": "2026-12-12"}
}

func (e *srcEnv) trCreate(from, to string, c int64) txTransaction {
	e.t.Helper()
	return decodeInto[txTransaction](e.t, e.a("POST", "/transfers", trBody(from, to, c)), 201)
}

// trMonthTotals sums incomes and expenses for December 2026 straight from the table.
func (e *srcEnv) trMonthTotals() (income, expense int64) {
	e.t.Helper()
	err := e.pool.QueryRow(context.Background(), `
		SELECT COALESCE(SUM(amount_cents) FILTER (WHERE type = 'income'), 0),
		       COALESCE(SUM(amount_cents) FILTER (WHERE type = 'expense'), 0)
		FROM transactions WHERE user_id = $1 AND date BETWEEN '2026-12-01' AND '2026-12-31'`,
		e.userA).Scan(&income, &expense)
	if err != nil {
		e.t.Fatal(err)
	}
	return income, expense
}

func wantProblemField(t *testing.T, r reply, status int, field string) {
	t.Helper()
	wantProblem(t, r, status)
	var p struct {
		Errors []struct {
			Field string `json:"field"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(r.body, &p); err != nil {
		t.Fatal(err)
	}
	if len(p.Errors) == 0 || p.Errors[0].Field != field {
		t.Fatalf("problem fields = %+v, want %q; body=%s", p.Errors, field, r.body)
	}
}

func TestTransfersAcceptanceMovesBalancesNotTotals(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	cardmarket := e.create("Cardmarket", "marketplace", cents(30000))
	bank1 := e.create("Bank 1", "bank", nil)
	e.txCreate(txIncomeBody(cardmarket.ID, e.categoryNamed("Cardmarket sales").ID, 5000, "regular"))
	e.txCreate(txExpenseBody(bank1.ID, e.categoryNamed("Food").ID, 700))
	income, expense := e.trMonthTotals()

	tr := e.trCreate(cardmarket.ID, bank1.ID, 10000)
	if tr.Type != "transfer" || tr.SourceID != cardmarket.ID || tr.ToSourceID == nil || *tr.ToSourceID != bank1.ID {
		t.Fatalf("transfer = %+v", tr)
	}
	if tr.Amount != eur(10000) || tr.CategoryID != nil || tr.IncomeKind != "" || tr.AddsToBudget || tr.Date != "2026-12-12" {
		t.Errorf("transfer fields = %+v", tr)
	}
	e.txWantBalances(cardmarket.ID, int64(25000), bank1.ID, int64(9300))

	if i, x := e.trMonthTotals(); i != income || x != expense {
		t.Errorf("month totals moved: income %d→%d, expense %d→%d", income, i, expense, x)
	}
	if got := e.txGet(tr.ID); got.Type != "transfer" || *got.ToSourceID != bank1.ID {
		t.Errorf("GET transfer = %+v", got)
	}
}

func TestTransfersNote(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", nil)
	b := e.create("B", "bank", nil)
	body := trBody(a.ID, b.ID, 100)
	body["note"] = "  withdrawal  "
	tr := decodeInto[txTransaction](t, e.a("POST", "/transfers", body), 201)
	if tr.Note == nil || *tr.Note != "withdrawal" {
		t.Errorf("note = %v", tr.Note)
	}
}

func TestTransfersValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", nil)
	b := e.create("B", "bank", nil)
	other := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B's", "kind": "bank"}), 201)
	missing := "00000000-0000-4000-8000-000000000000"

	with := func(k string, v any) map[string]any {
		m := trBody(a.ID, b.ID, 100)
		if v == nil {
			delete(m, k)
		} else {
			m[k] = v
		}
		return m
	}
	tests := []struct {
		name  string
		body  any
		field string
	}{
		{"same source", trBody(a.ID, a.ID, 100), "toSourceId"},
		{"zero amount", with("amount", eur(0)), "amount.amountCents"},
		{"negative amount", with("amount", eur(-5)), "amount.amountCents"},
		{"non-EUR", with("amount", srcMoney{AmountCents: 1, Currency: "USD"}), "amount.currency"},
		{"missing date", with("date", nil), "date"},
		{"note too long", with("note", strings.Repeat("n", 501)), "note"},
		{"unknown from", trBody(missing, b.ID, 100), "fromSourceId"},
		{"unknown to", trBody(a.ID, missing, 100), "toSourceId"},
		{"other user's from", trBody(other.ID, b.ID, 100), "fromSourceId"},
		{"other user's to", trBody(a.ID, other.ID, 100), "toSourceId"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wantProblemField(t, e.a("POST", "/transfers", tt.body), 400, tt.field)
		})
	}
	wantProblem(t, e.a("POST", "/transfers", `{"fromSourceId":`), 400)
	if n := e.txCount(a.ID) + e.txCount(b.ID) + e.txCount(other.ID); n != 0 {
		t.Errorf("invalid transfers stored %d rows", n)
	}
}

func TestTransfersArchivedSourceIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", cents(1000))
	b := e.create("B", "bank", nil)
	c := e.create("C", "bank", nil)
	tr := e.trCreate(a.ID, b.ID, 100)

	e.txArchiveSource(c.ID)
	wantProblem(t, e.a("POST", "/transfers", trBody(c.ID, a.ID, 100)), 409)
	wantProblem(t, e.a("POST", "/transfers", trBody(a.ID, c.ID, 100)), 409)
	wantProblem(t, e.a("PATCH", "/transactions/"+tr.ID, map[string]any{"toSourceId": c.ID}), 409)

	e.txArchiveSource(b.ID)
	wantProblem(t, e.a("PATCH", "/transactions/"+tr.ID, map[string]any{"amount": eur(5)}), 409)
	wantProblem(t, e.a("DELETE", "/transactions/"+tr.ID, nil), 409)
	if got := e.txGet(tr.ID); got.Amount != eur(100) {
		t.Errorf("transfer changed: %+v", got)
	}
}

func TestTransfersPatchAndDelete(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", cents(1000))
	b := e.create("B", "bank", nil)
	c := e.create("C", "bank", nil)
	tr := e.trCreate(a.ID, b.ID, 300)
	e.txWantBalances(a.ID, int64(700), b.ID, int64(300), c.ID, int64(0))

	e.txPatch(tr.ID, map[string]any{"amount": eur(400), "toSourceId": c.ID})
	e.txWantBalances(a.ID, int64(600), b.ID, int64(0), c.ID, int64(400))

	swapped := e.txPatch(tr.ID, map[string]any{"sourceId": c.ID, "toSourceId": a.ID})
	if swapped.SourceID != c.ID || *swapped.ToSourceID != a.ID {
		t.Fatalf("swap = %+v", swapped)
	}
	e.txWantBalances(a.ID, int64(1400), c.ID, int64(-400))

	for name, body := range map[string]map[string]any{
		"to its own source": {"toSourceId": c.ID},
		"category":          {"categoryId": e.categoryNamed("Food").ID},
		"income kind":       {"incomeKind": "extra"},
		"addsToBudget":      {"addsToBudget": false},
	} {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("PATCH", "/transactions/"+tr.ID, body), 400)
		})
	}

	wantStatus(t, e.a("DELETE", "/transactions/"+tr.ID, nil), 204)
	e.txWantBalances(a.ID, int64(1000), b.ID, int64(0), c.ID, int64(0))
}

func TestTransfersIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", cents(1000))
	b := e.create("B", "bank", nil)
	tr := e.trCreate(a.ID, b.ID, 100)
	own := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "Mine", "kind": "bank"}), 201)

	wantProblem(t, e.b("GET", "/transactions/"+tr.ID, nil), 404)
	wantProblem(t, e.b("PATCH", "/transactions/"+tr.ID, map[string]any{"toSourceId": own.ID}), 404)
	wantProblem(t, e.b("DELETE", "/transactions/"+tr.ID, nil), 404)
	wantProblem(t, e.b("POST", "/transfers", trBody(own.ID, b.ID, 100)), 400)
	e.txWantBalances(a.ID, int64(900), b.ID, int64(100))
}
