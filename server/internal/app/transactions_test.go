package app_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type txTransaction struct {
	ID           string    `json:"id"`
	Type         string    `json:"type"`
	Amount       srcMoney  `json:"amount"`
	Direction    string    `json:"direction"`
	Date         string    `json:"date"`
	SourceID     string    `json:"sourceId"`
	ToSourceID   *string   `json:"toSourceId"`
	CategoryID   *string   `json:"categoryId"`
	IncomeKind   string    `json:"incomeKind"`
	AddsToBudget bool      `json:"addsToBudget"`
	Note         *string   `json:"note"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

func txExpenseBody(sourceID, categoryID string, c int64) map[string]any {
	return map[string]any{
		"type": "expense", "amount": eur(c), "date": "2026-12-10",
		"sourceId": sourceID, "categoryId": categoryID,
	}
}

func txIncomeBody(sourceID, categoryID string, c int64, kind string) map[string]any {
	return map[string]any{
		"type": "income", "amount": eur(c), "date": "2026-12-10",
		"sourceId": sourceID, "categoryId": categoryID, "incomeKind": kind,
	}
}

func (e *srcEnv) txCat(kind string) string {
	e.t.Helper()
	return e.categoryID(e.userA, kind).String()
}

func (e *srcEnv) txCreate(body map[string]any) txTransaction {
	e.t.Helper()
	return decodeInto[txTransaction](e.t, e.a("POST", "/transactions", body), 201)
}

func (e *srcEnv) txGet(id string) txTransaction {
	e.t.Helper()
	return decodeInto[txTransaction](e.t, e.a("GET", "/transactions/"+id, nil), 200)
}

func (e *srcEnv) txPatch(id string, body any) txTransaction {
	e.t.Helper()
	return decodeInto[txTransaction](e.t, e.a("PATCH", "/transactions/"+id, body), 200)
}

func (e *srcEnv) txBal(sourceID string) int64 {
	e.t.Helper()
	return e.get(sourceID).Balance.AmountCents
}

func (e *srcEnv) txWantBalances(pairs ...any) {
	e.t.Helper()
	for i := 0; i < len(pairs); i += 2 {
		id := pairs[i].(string)
		want := pairs[i+1].(int64)
		if got := e.txBal(id); got != want {
			e.t.Fatalf("balance of %s = %d, want %d", id, got, want)
		}
	}
}

func (e *srcEnv) txArchiveSource(id string) {
	e.t.Helper()
	wantStatus(e.t, e.a("POST", "/sources/"+id+"/archive", nil), 200)
}

func (e *srcEnv) txArchiveCategory(id string) {
	e.t.Helper()
	wantStatus(e.t, e.a("POST", "/categories/"+id+"/archive", nil), 200)
}

func TestTransactionsAcceptanceExpenseEditMovesBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	b1 := e.create("Bank 1", "bank", nil)
	b2 := e.create("Bank 2", "bank", nil)
	food := e.categoryNamed("Food")

	tx := e.txCreate(map[string]any{
		"type": "expense", "amount": eur(1250), "date": "2026-12-13",
		"sourceId": b1.ID, "categoryId": food.ID,
	})
	if tx.ID == "" || tx.Type != "expense" || tx.Amount != eur(1250) || tx.SourceID != b1.ID {
		t.Fatalf("unexpected tx: %+v", tx)
	}
	e.txWantBalances(b1.ID, int64(-1250), b2.ID, int64(0))

	u := e.txPatch(tx.ID, map[string]any{"amount": eur(1000), "sourceId": b2.ID})
	if u.Amount != eur(1000) || u.SourceID != b2.ID || u.ID != tx.ID {
		t.Fatalf("unexpected patched tx: %+v", u)
	}
	e.txWantBalances(b1.ID, int64(0), b2.ID, int64(-1000))
}

func TestTransactionsIncomeIncreasesBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	tx := e.txCreate(txIncomeBody(s.ID, e.txCat("income"), 2500, "regular"))
	if tx.Type != "income" || tx.Amount != eur(2500) {
		t.Fatalf("unexpected tx: %+v", tx)
	}
	e.txWantBalances(s.ID, int64(3500))
}

func TestTransactionsIncomeKindAndAddsToBudget(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	cat := e.txCat("income")

	extra := e.txCreate(txIncomeBody(s.ID, cat, 100, "extra"))
	if extra.IncomeKind != "extra" || !extra.AddsToBudget {
		t.Fatalf("extra default: %+v", extra)
	}

	body := txIncomeBody(s.ID, cat, 100, "extra")
	body["addsToBudget"] = false
	extraNo := e.txCreate(body)
	if extraNo.IncomeKind != "extra" || extraNo.AddsToBudget {
		t.Fatalf("extra addsToBudget=false: %+v", extraNo)
	}

	regular := e.txCreate(txIncomeBody(s.ID, cat, 100, "regular"))
	if regular.IncomeKind != "regular" || regular.AddsToBudget {
		t.Fatalf("regular: %+v", regular)
	}
	if g := e.txGet(extra.ID); !g.AddsToBudget || g.IncomeKind != "extra" {
		t.Fatalf("not persisted: %+v", g)
	}
}

func TestTransactionsGetRoundTrip(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	cat := e.txCat("expense")
	body := txExpenseBody(s.ID, cat, 777)
	body["date"] = "2026-11-05"
	body["note"] = "  booster box  "
	created := e.txCreate(body)

	for name, tx := range map[string]txTransaction{"create": created, "get": e.txGet(created.ID)} {
		if tx.ID != created.ID || tx.Type != "expense" || tx.Amount != eur(777) || tx.Date != "2026-11-05" ||
			tx.SourceID != s.ID || tx.CategoryID == nil || *tx.CategoryID != cat ||
			tx.Note == nil || *tx.Note != "booster box" || tx.AddsToBudget || tx.IncomeKind != "" ||
			tx.ToSourceID != nil || tx.CreatedAt.IsZero() || tx.UpdatedAt.IsZero() {
			t.Fatalf("%s: unexpected tx: %+v", name, tx)
		}
	}
}

func TestTransactionsGetUnknownIs404(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("GET", "/transactions/"+uuid.NewString(), nil), 404)
	wantProblem(t, e.a("PATCH", "/transactions/"+uuid.NewString(), map[string]any{"note": "x"}), 404)
	wantProblem(t, e.a("DELETE", "/transactions/"+uuid.NewString(), nil), 404)
}

func TestTransactionsPatchAmountChangesBalanceByDelta(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(10000))
	exp := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 3000))
	inc := e.txCreate(txIncomeBody(s.ID, e.txCat("income"), 2000, "regular"))
	e.txWantBalances(s.ID, int64(9000))

	e.txPatch(exp.ID, map[string]any{"amount": eur(1000)})
	e.txWantBalances(s.ID, int64(11000))
	e.txPatch(inc.ID, map[string]any{"amount": eur(500)})
	e.txWantBalances(s.ID, int64(9500))
}

func TestTransactionsPatchNoteAndDate(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	body := txExpenseBody(s.ID, e.txCat("expense"), 100)
	body["note"] = "first"
	tx := e.txCreate(body)

	u := e.txPatch(tx.ID, map[string]any{"note": nil})
	if u.Note != nil && *u.Note != "" {
		t.Fatalf("note not cleared: %q", *u.Note)
	}
	if g := e.txGet(tx.ID); g.Note != nil && *g.Note != "" {
		t.Fatalf("clear not persisted: %q", *g.Note)
	}

	u = e.txPatch(tx.ID, map[string]any{"note": " second "})
	if u.Note == nil || *u.Note != "second" {
		t.Fatalf("note = %v", u.Note)
	}

	u = e.txPatch(tx.ID, map[string]any{"date": "2026-01-31"})
	if u.Date != "2026-01-31" || u.Amount != eur(100) || u.Note == nil || *u.Note != "second" {
		t.Fatalf("date patch: %+v", u)
	}
	if g := e.txGet(tx.ID); g.Date != "2026-01-31" {
		t.Fatalf("date not persisted: %+v", g)
	}
}

func TestTransactionsPatchCategoryAndIncomeFields(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	other := e.createCategory("Hobbies", "expense")
	exp := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 100))
	u := e.txPatch(exp.ID, map[string]any{"categoryId": other.ID})
	if u.CategoryID == nil || *u.CategoryID != other.ID {
		t.Fatalf("category = %v", u.CategoryID)
	}

	inc := e.txCreate(txIncomeBody(s.ID, e.txCat("income"), 100, "extra"))
	u = e.txPatch(inc.ID, map[string]any{"addsToBudget": false})
	if u.AddsToBudget || u.IncomeKind != "extra" {
		t.Fatalf("addsToBudget patch: %+v", u)
	}
	u = e.txPatch(inc.ID, map[string]any{"incomeKind": "regular"})
	if u.IncomeKind != "regular" || u.AddsToBudget {
		t.Fatalf("incomeKind patch: %+v", u)
	}
}

func TestTransactionsDelete(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(5000))
	tx := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 1200))
	e.txWantBalances(s.ID, int64(3800))

	wantStatus(t, e.a("DELETE", "/transactions/"+tx.ID, nil), 204)
	e.txWantBalances(s.ID, int64(5000))
	wantProblem(t, e.a("GET", "/transactions/"+tx.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/transactions/"+tx.ID, nil), 404)
	e.txWantBalances(s.ID, int64(5000))
}

func TestTransactionsDeleteIncomeRestoresBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(100))
	tx := e.txCreate(txIncomeBody(s.ID, e.txCat("income"), 900, "extra"))
	e.txWantBalances(s.ID, int64(1000))
	wantStatus(t, e.a("DELETE", "/transactions/"+tx.ID, nil), 204)
	e.txWantBalances(s.ID, int64(100))
}

func TestTransactionsCreateValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	exp := e.txCat("expense")
	inc := e.txCat("income")

	with := func(base map[string]any, k string, v any) map[string]any {
		out := map[string]any{}
		for kk, vv := range base {
			out[kk] = vv
		}
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
		return out
	}
	expense := txExpenseBody(s.ID, exp, 100)
	income := txIncomeBody(s.ID, inc, 100, "regular")

	cases := map[string]any{
		"zero amount":                 with(expense, "amount", eur(0)),
		"negative amount":             with(expense, "amount", eur(-5)),
		"non-EUR currency":            with(expense, "amount", srcMoney{AmountCents: 100, Currency: "USD"}),
		"missing amount":              with(expense, "amount", nil),
		"missing date":                with(expense, "date", nil),
		"bad date":                    with(expense, "date", "2026-13-40"),
		"missing source":              with(expense, "sourceId", nil),
		"missing category":            with(expense, "categoryId", nil),
		"invalid source uuid":         with(expense, "sourceId", "nope"),
		"missing type":                with(expense, "type", nil),
		"unknown type":                with(expense, "type", "bogus"),
		"transfer type":               with(expense, "type", "transfer"),
		"adjustment type":             with(expense, "type", "adjustment"),
		"income without incomeKind":   with(income, "incomeKind", nil),
		"income invalid incomeKind":   with(income, "incomeKind", "bonus"),
		"expense with incomeKind":     with(expense, "incomeKind", "extra"),
		"regular income addsToBudget": with(income, "addsToBudget", true),
		"income category on expense":  with(expense, "categoryId", inc),
		"expense category on income":  with(income, "categoryId", exp),
		"note too long":               with(expense, "note", strings.Repeat("n", 501)),
		"malformed json":              `{"type":`,
		"empty body":                  ``,
		"amount beyond bound":         with(expense, "amount", eur(1_000_000_000_000_001)),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/transactions", body), 400)
		})
	}
	if n := e.txCount(s.ID); n != 0 {
		t.Fatalf("invalid creates stored %d transactions", n)
	}
	e.txWantBalances(s.ID, int64(0))
}

func TestTransactionsCreateBoundaries(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	body := txExpenseBody(s.ID, e.txCat("expense"), 1)
	body["note"] = strings.Repeat("n", 500)
	tx := e.txCreate(body)
	if tx.Amount != eur(1) || tx.Note == nil || len(*tx.Note) != 500 {
		t.Fatalf("unexpected tx: %+v", tx)
	}
}

func TestTransactionsPatchValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	s2 := e.create("Bank 2", "bank", nil)
	exp := e.txCat("expense")
	inc := e.txCat("income")
	expense := e.txCreate(txExpenseBody(s.ID, exp, 500))
	income := e.txCreate(txIncomeBody(s.ID, inc, 700, "regular"))

	cases := []struct {
		name string
		id   string
		body any
	}{
		{"empty body", expense.ID, map[string]any{}},
		{"zero amount", expense.ID, map[string]any{"amount": eur(0)}},
		{"negative amount", expense.ID, map[string]any{"amount": eur(-1)}},
		{"non-EUR currency", expense.ID, map[string]any{"amount": srcMoney{AmountCents: 1, Currency: "GBP"}}},
		{"bad date", expense.ID, map[string]any{"date": "yesterday"}},
		{"invalid source uuid", expense.ID, map[string]any{"sourceId": "x"}},
		{"toSourceId on expense", expense.ID, map[string]any{"toSourceId": s2.ID}},
		{"toSourceId on income", income.ID, map[string]any{"toSourceId": s2.ID}},
		{"incomeKind on expense", expense.ID, map[string]any{"incomeKind": "extra"}},
		{"addsToBudget true on expense", expense.ID, map[string]any{"addsToBudget": true}},
		{"addsToBudget true on regular income", income.ID, map[string]any{"addsToBudget": true}},
		{"income category on expense", expense.ID, map[string]any{"categoryId": inc}},
		{"expense category on income", income.ID, map[string]any{"categoryId": exp}},
		{"note too long", expense.ID, map[string]any{"note": strings.Repeat("n", 501)}},
		{"type change", expense.ID, map[string]any{"type": "income"}},
		{"malformed json", expense.ID, `{"note":`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			wantProblem(t, e.a("PATCH", "/transactions/"+c.id, c.body), 400)
		})
	}
	g := e.txGet(expense.ID)
	if g.Amount != eur(500) || g.SourceID != s.ID || g.Note != nil && *g.Note != "" {
		t.Fatalf("expense mutated by invalid patches: %+v", g)
	}
	e.txWantBalances(s.ID, int64(200), s2.ID, int64(0))
}

func TestTransactionsMalformedIDIs400(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("GET", "/transactions/not-a-uuid", nil), 400)
	wantProblem(t, e.a("PATCH", "/transactions/not-a-uuid", map[string]any{"note": "x"}), 400)
	wantProblem(t, e.a("DELETE", "/transactions/not-a-uuid", nil), 400)
}

func TestTransactionsUnknownOrForeignReferencesAre400(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	exp := e.txCat("expense")
	inc := e.txCat("income")
	bSource := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B bank", "kind": "bank"}), 201)
	bExpCat := e.categoryID(e.userB, "expense").String()
	bIncCat := e.categoryID(e.userB, "income").String()
	tx := e.txCreate(txExpenseBody(s.ID, exp, 100))
	incTx := e.txCreate(txIncomeBody(s.ID, inc, 100, "regular"))

	creates := map[string]map[string]any{
		"unknown source":          txExpenseBody(uuid.NewString(), exp, 100),
		"foreign source":          txExpenseBody(bSource.ID, exp, 100),
		"unknown category":        txExpenseBody(s.ID, uuid.NewString(), 100),
		"foreign category":        txExpenseBody(s.ID, bExpCat, 100),
		"foreign income category": txIncomeBody(s.ID, bIncCat, 100, "regular"),
	}
	for name, body := range creates {
		t.Run("create "+name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/transactions", body), 400)
		})
	}

	patches := map[string]map[string]any{
		"unknown source":   {"sourceId": uuid.NewString()},
		"foreign source":   {"sourceId": bSource.ID},
		"unknown category": {"categoryId": uuid.NewString()},
		"foreign category": {"categoryId": bExpCat},
	}
	for name, body := range patches {
		t.Run("patch "+name, func(t *testing.T) {
			wantProblem(t, e.a("PATCH", "/transactions/"+tx.ID, body), 400)
		})
	}
	t.Run("patch foreign income category", func(t *testing.T) {
		wantProblem(t, e.a("PATCH", "/transactions/"+incTx.ID, map[string]any{"categoryId": bIncCat}), 400)
	})

	if n := e.txCount(bSource.ID); n != 0 {
		t.Fatalf("foreign source got %d transactions", n)
	}
	if n := e.txCount(s.ID); n != 2 {
		t.Fatalf("tx rows = %d, want 2", n)
	}
	e.txWantBalances(s.ID, int64(0))
}

func TestTransactionsOwnershipIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	tx := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 300))
	e.txWantBalances(s.ID, int64(700))

	wantProblem(t, e.b("GET", "/transactions/"+tx.ID, nil), 404)
	wantProblem(t, e.b("PATCH", "/transactions/"+tx.ID, map[string]any{"amount": eur(1)}), 404)
	wantProblem(t, e.b("PATCH", "/transactions/"+tx.ID, map[string]any{"note": "hacked"}), 404)
	wantProblem(t, e.b("DELETE", "/transactions/"+tx.ID, nil), 404)

	g := e.txGet(tx.ID)
	if g.Amount != eur(300) || (g.Note != nil && *g.Note != "") {
		t.Fatalf("A's transaction changed: %+v", g)
	}
	e.txWantBalances(s.ID, int64(700))
}

func TestTransactionsArchivedSourceIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	active := e.create("Active", "bank", nil)
	exp := e.txCat("expense")
	tx := e.txCreate(txExpenseBody(s.ID, exp, 200))
	movable := e.txCreate(txExpenseBody(active.ID, exp, 50))
	e.txArchiveSource(s.ID)

	wantProblem(t, e.a("POST", "/transactions", txExpenseBody(s.ID, exp, 100)), 409)
	wantProblem(t, e.a("POST", "/transactions", txIncomeBody(s.ID, e.txCat("income"), 100, "regular")), 409)
	wantProblem(t, e.a("PATCH", "/transactions/"+tx.ID, map[string]any{"note": "edit"}), 409)
	wantProblem(t, e.a("PATCH", "/transactions/"+tx.ID, map[string]any{"amount": eur(1)}), 409)
	wantProblem(t, e.a("DELETE", "/transactions/"+tx.ID, nil), 409)
	wantProblem(t, e.a("PATCH", "/transactions/"+movable.ID, map[string]any{"sourceId": s.ID}), 409)

	if n := e.txCount(s.ID); n != 1 {
		t.Fatalf("archived source tx rows = %d, want 1", n)
	}
	if g := e.txGet(tx.ID); g.Amount != eur(200) {
		t.Fatalf("tx changed: %+v", g)
	}
	if g := e.txGet(movable.ID); g.SourceID != active.ID {
		t.Fatalf("tx moved: %+v", g)
	}
	e.txWantBalances(s.ID, int64(800), active.ID, int64(-50))

	wantStatus(t, e.a("POST", "/sources/"+s.ID+"/unarchive", nil), 200)
	e.txPatch(tx.ID, map[string]any{"amount": eur(300)})
	e.txWantBalances(s.ID, int64(700))
	e.txPatch(movable.ID, map[string]any{"sourceId": s.ID})
	e.txWantBalances(s.ID, int64(650), active.ID, int64(0))
	wantStatus(t, e.a("DELETE", "/transactions/"+tx.ID, nil), 204)
	e.txWantBalances(s.ID, int64(950))
}

func TestTransactionsArchivedCategoryIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	cat := e.createCategory("Old stuff", "expense")
	e.txArchiveCategory(cat.ID)
	tx := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 100))

	wantProblem(t, e.a("POST", "/transactions", txExpenseBody(s.ID, cat.ID, 100)), 409)
	wantProblem(t, e.a("PATCH", "/transactions/"+tx.ID, map[string]any{"categoryId": cat.ID}), 409)

	if n := e.txCount(s.ID); n != 1 {
		t.Fatalf("tx rows = %d, want 1", n)
	}
	if g := e.txGet(tx.ID); g.CategoryID == nil || *g.CategoryID == cat.ID {
		t.Fatalf("category changed: %+v", g)
	}
	e.txWantBalances(s.ID, int64(-100))
}

func TestTransactionsAdjustmentDeleteRestoresBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(800)}), 200)
	e.txWantBalances(s.ID, int64(800))

	wantStatus(t, e.a("DELETE", "/transactions/"+res.Transaction.ID, nil), 204)
	e.txWantBalances(s.ID, int64(1000))
	wantProblem(t, e.a("GET", "/transactions/"+res.Transaction.ID, nil), 404)
}

func TestTransactionsAdjustmentDateAndNoteEditable(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(1300)}), 200)
	id := res.Transaction.ID

	got := e.txGet(id)
	if got.Type != "adjustment" || got.Direction != "increase" || got.Amount != eur(300) {
		t.Fatalf("unexpected adjustment: %+v", got)
	}

	u := e.txPatch(id, map[string]any{"date": "2026-10-01", "note": "recount"})
	if u.Date != "2026-10-01" || u.Note == nil || *u.Note != "recount" ||
		u.Amount != eur(300) || u.Direction != "increase" || u.Type != "adjustment" || u.SourceID != s.ID {
		t.Fatalf("unexpected patched adjustment: %+v", u)
	}
	u = e.txPatch(id, map[string]any{"note": nil})
	if u.Note != nil && *u.Note != "" {
		t.Fatalf("note not cleared: %q", *u.Note)
	}
	e.txWantBalances(s.ID, int64(1300))
}

func TestTransactionsAdjustmentRejectsOtherFields(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	other := e.create("Other", "bank", nil)
	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(900)}), 200)
	id := res.Transaction.ID

	cases := map[string]map[string]any{
		"amount":                 {"amount": eur(5)},
		"sourceId":               {"sourceId": other.ID},
		"categoryId":             {"categoryId": e.txCat("expense")},
		"amount with valid date": {"amount": eur(5), "date": "2026-10-01"},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("PATCH", "/transactions/"+id, body), 400)
		})
	}
	g := e.txGet(id)
	if g.Amount != eur(100) || g.Direction != "decrease" || g.SourceID != s.ID || g.Date == "2026-10-01" {
		t.Fatalf("adjustment mutated: %+v", g)
	}
	e.txWantBalances(s.ID, int64(900), other.ID, int64(0))
}

func TestTransactionsAmountsArePositiveInResponses(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(0))
	exp := e.txCreate(txExpenseBody(s.ID, e.txCat("expense"), 4200))
	inc := e.txCreate(txIncomeBody(s.ID, e.txCat("income"), 100, "regular"))
	adj := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(-5000)}), 200)

	for name, tx := range map[string]txTransaction{
		"expense":    e.txGet(exp.ID),
		"income":     e.txGet(inc.ID),
		"adjustment": e.txGet(adj.Transaction.ID),
	} {
		if tx.Amount.AmountCents <= 0 || tx.Amount.Currency != "EUR" {
			t.Fatalf("%s amount = %+v", name, tx.Amount)
		}
	}
	if g := e.txGet(adj.Transaction.ID); g.Direction != "decrease" || g.Amount != eur(5000-4200+100) {
		t.Fatalf("adjustment: %+v", g)
	}
	e.txWantBalances(s.ID, int64(-5000))
}

func TestTransactionsPatchKeepingAnArchivedCategory(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	gym := e.createCategory("Gym", "expense")
	tx := e.txCreate(txExpenseBody(s.ID, gym.ID, 100))
	e.txArchiveCategory(gym.ID)

	got := e.txPatch(tx.ID, map[string]any{"note": "x", "categoryId": gym.ID, "amount": eur(150)})
	if got.Note == nil || *got.Note != "x" || got.Amount != eur(150) || *got.CategoryID != gym.ID {
		t.Fatalf("patched = %+v", got)
	}
	e.txWantBalances(s.ID, int64(-150))
}

func TestTransactionsAdjustmentOnArchivedSourceIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(800)}), 200)
	e.txArchiveSource(s.ID)

	wantProblem(t, e.a("PATCH", "/transactions/"+res.Transaction.ID, map[string]any{"note": "late fix"}), 409)
	wantProblem(t, e.a("DELETE", "/transactions/"+res.Transaction.ID, nil), 409)
	if got := e.txGet(res.Transaction.ID); got.Note != nil {
		t.Errorf("adjustment changed: %+v", got)
	}
	e.txWantBalances(s.ID, int64(800))
}
