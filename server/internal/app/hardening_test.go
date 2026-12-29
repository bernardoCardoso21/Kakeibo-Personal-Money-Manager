package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

func TestOversizedBodyIsRejected(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	huge := `{"refreshToken":"` + strings.Repeat("a", 2<<20) + `"}`
	for _, path := range []string{"/auth/login", "/auth/refresh", "/auth/logout"} {
		wantProblem(t, e.do("POST", path, huge, nil), http.StatusRequestEntityTooLarge)
	}
}

func TestMoneyAmountsAreBounded(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	const maxCents = int64(1_000_000_000_000_000)

	wantProblem(t, e.a("POST", "/sources", map[string]any{"name": "Huge", "kind": "bank", "openingBalance": eur(maxCents + 1)}), 400)
	wantProblem(t, e.a("POST", "/sources", map[string]any{"name": "Huge", "kind": "bank", "openingBalance": eur(-maxCents - 1)}), 400)
	s := e.create("Edge", "bank", cents(maxCents))

	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"openingBalance": eur(maxCents + 1)}), 400)
	wantProblem(t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(9223372036854775807)}), 400)
	wantProblem(t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(-maxCents - 1)}), 400)
	adj := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(-maxCents)}), 200)
	if adj.Source.Balance.AmountCents != -maxCents {
		t.Fatalf("balance = %d", adj.Source.Balance.AmountCents)
	}
	wantStatus(t, e.a("GET", "/sources", nil), 200)
}

func TestRefreshWithBodyTokenAndNoClientReturnsTokenInBody(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	first := e.mobileLogin()
	r := e.do("POST", "/auth/refresh", map[string]string{"refreshToken": first.RefreshToken}, nil)
	wantStatus(t, r, 200)
	next := decodeTokens(t, r)
	if next.RefreshToken == "" || next.RefreshToken == first.RefreshToken {
		t.Fatalf("rotated token missing from body: %s", r.body)
	}
	if c := refreshCookie(r); c != nil {
		t.Fatal("body-token refresh also set a cookie")
	}
}

func TestLogoutClearsCookieEvenOnBadBody(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	r := e.do("POST", "/auth/logout", "{not json", nil)
	wantProblem(t, r, 400)
	c := refreshCookie(r)
	if c == nil || c.MaxAge >= 0 {
		t.Fatalf("cookie not cleared: %v", r.Header.Values("Set-Cookie"))
	}
}

func TestDeleteSourceUsedByRecurringRuleIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	e.exec(`INSERT INTO recurring_rules (user_id, type, amount_cents, source_id, category_id, frequency, start_date, next_run_date)
		VALUES ($1, 'expense', 999, $2, $3, 'monthly', '2026-12-01', '2027-01-01')`,
		e.userA, s.ID, e.categoryID(e.userA, "expense"))
	r := e.a("DELETE", "/sources/"+s.ID, nil)
	wantProblem(t, r, 409)
	var p struct{ Detail string }
	_ = json.Unmarshal(r.body, &p)
	if !strings.Contains(p.Detail, "recurring") {
		t.Fatalf("detail = %q, want a mention of recurring rules", p.Detail)
	}
}

func TestUpdateArchivedSourceIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Old", "bank", cents(500))
	wantStatus(t, e.a("POST", "/sources/"+s.ID+"/archive", nil), 200)
	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"name": "New"}), 409)
	if got := e.get(s.ID); got.Name != "Old" {
		t.Fatalf("archived source renamed to %q", got.Name)
	}
}

func TestUpdateWithNoFieldsIsBadRequest(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, map[string]any{}), 400)
}

func TestRouterErrorsAreProblemDetails(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("GET", "/nope", nil), 404)
	wantProblem(t, e.a("DELETE", "/me", nil), 405)
}

func TestImportBodyLimit(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID

	line := "10-12-2026;" + strings.Repeat("x", 500) + ";-1,00"
	csv := impCSV(slices.Repeat([]string{line}, 2200)...)
	rows := make([]impRow, 5000)
	for i := range rows {
		rows[i] = impRow{
			Key: fmt.Sprintf("%064x", i), Type: "expense", Date: "2026-12-10", Amount: eur(-1),
			Note: ptr(strings.Repeat("x", 100)), CategoryID: &food,
		}
	}
	for path, body := range map[string]map[string]any{
		"/imports/preview": impPreviewBody(bank.ID, csv),
		"/imports":         impCreateBody(bank.ID, rows),
	} {
		if n := len(mustJSON(t, body)); n < 1<<20 {
			t.Fatalf("%s: the body is only %d bytes", path, n)
		}
		if r := e.a("POST", path, body); r.StatusCode >= 300 {
			t.Errorf("%s: status %d for 1 MiB: %s", path, r.StatusCode, r.body)
		}
		wantProblem(t, e.a("POST", path, `{"sourceId":"`+strings.Repeat("a", 4<<20)+`"}`), http.StatusRequestEntityTooLarge)
	}
	e.txWantBalances(bank.ID, int64(-5000))

	body := txExpenseBody(bank.ID, food, 100)
	body["note"] = strings.Repeat("x", 64<<10)
	wantProblem(t, e.a("POST", "/transactions", body), http.StatusRequestEntityTooLarge)
}
