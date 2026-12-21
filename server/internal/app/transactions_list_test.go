package app_test

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

type lsPage struct {
	Items      []txTransaction `json:"items"`
	NextCursor *string         `json:"nextCursor"`
	Totals     *lsTotals       `json:"totals"`
}

type lsTotals struct {
	Spent    srcMoney `json:"spent"`
	Received srcMoney `json:"received"`
}

func (e *srcEnv) lsPage(query url.Values) lsPage {
	e.t.Helper()
	return decodeInto[lsPage](e.t, e.a("GET", "/transactions?"+query.Encode(), nil), 200)
}

// lsAll walks every page and returns the ids in order.
func (e *srcEnv) lsAll(query url.Values) []string {
	e.t.Helper()
	var ids []string
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	for range 100 {
		p := e.lsPage(q)
		for _, it := range p.Items {
			ids = append(ids, it.ID)
		}
		if p.NextCursor == nil {
			return ids
		}
		q.Set("cursor", *p.NextCursor)
	}
	e.t.Fatal("pagination did not end")
	return nil
}

func (e *srcEnv) lsExpense(sourceID, categoryID, date string, c int64, note string) txTransaction {
	e.t.Helper()
	body := txExpenseBody(sourceID, categoryID, c)
	body["date"] = date
	if note != "" {
		body["note"] = note
	}
	return e.txCreate(body)
}

func q(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

func TestListTransactionsOrderAndDefaults(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID
	old := e.lsExpense(s.ID, food, "2026-11-30", 100, "")
	mid := e.lsExpense(s.ID, food, "2026-12-05", 200, "")
	newest := e.lsExpense(s.ID, food, "2026-12-10", 300, "")

	p := e.lsPage(url.Values{})
	if p.NextCursor != nil {
		t.Errorf("single page has nextCursor %q", *p.NextCursor)
	}
	got := make([]string, len(p.Items))
	for i, it := range p.Items {
		got[i] = it.ID
	}
	if want := []string{newest.ID, mid.ID, old.ID}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	empty := decodeInto[lsPage](t, e.b("GET", "/transactions", nil), 200)
	if len(empty.Items) != 0 || empty.NextCursor != nil {
		t.Errorf("user B sees %+v", empty)
	}
}

func TestListTransactionsDefaultLimitIs50(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
		SELECT $1, 'expense', g, DATE '2026-12-01' + (g % 10), $2, $3 FROM generate_series(1, 55) g`,
		e.userA, s.ID, e.categoryID(e.userA, "expense"))
	p := e.lsPage(url.Values{})
	if len(p.Items) != 50 || p.NextCursor == nil {
		t.Fatalf("default page: %d items, cursor %v", len(p.Items), p.NextCursor)
	}
	if n := len(e.lsAll(q("limit", "200"))); n != 55 {
		t.Errorf("limit 200 returned %d", n)
	}
}

func TestListTransactionsPaginationIsStable(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID
	var want []txTransaction
	for i := range 12 {
		date := "2026-12-07"
		if i%3 == 0 {
			date = "2026-12-08"
		}
		want = append(want, e.lsExpense(s.ID, food, date, int64(100+i), ""))
	}
	slices.SortFunc(want, func(a, b txTransaction) int {
		if c := strings.Compare(b.Date, a.Date); c != 0 {
			return c
		}
		return strings.Compare(b.ID, a.ID)
	})
	wantIDs := make([]string, len(want))
	for i, w := range want {
		wantIDs[i] = w.ID
	}

	for _, limit := range []int{1, 3, 5, 12, 13} {
		t.Run(fmt.Sprintf("limit %d", limit), func(t *testing.T) {
			if got := e.lsAll(q("limit", fmt.Sprint(limit))); !slices.Equal(got, wantIDs) {
				t.Fatalf("pages = %v, want %v", got, wantIDs)
			}
		})
	}

	t.Run("writes between pages do not shift later pages", func(t *testing.T) {
		first := e.lsPage(q("limit", "4"))
		e.lsExpense(s.ID, food, "2026-12-09", 1, "")
		e.lsExpense(s.ID, food, "2026-12-08", 2, "")
		rest := e.lsAll(q("limit", "4", "cursor", *first.NextCursor))
		var got []string
		for _, it := range first.Items {
			got = append(got, it.ID)
		}
		got = append(got, rest...)
		seen := map[string]bool{}
		for _, id := range got {
			if seen[id] {
				t.Fatalf("duplicate %s across pages", id)
			}
			seen[id] = true
		}
		for _, id := range wantIDs {
			if !seen[id] {
				t.Fatalf("original row %s skipped", id)
			}
		}
	})
}

func TestListTransactionsFilters(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank", "bank", cents(100000))
	cm := e.create("Cardmarket", "marketplace", nil)
	other := e.create("Other", "cash", nil)
	food := e.categoryNamed("Food").ID
	tcgs := e.categoryNamed("TCGs").ID
	salary := e.categoryNamed("Salary").ID

	lunch := e.lsExpense(bank.ID, food, "2026-12-03", 1250, "Lunch with Ana")
	booster := e.lsExpense(bank.ID, tcgs, "2026-12-05", 14000, "Pro Tour booster box")
	nov := e.lsExpense(bank.ID, tcgs, "2026-11-20", 500, "sleeves")
	pct := e.lsExpense(other.ID, food, "2026-12-06", 900, "50% off_sale")
	pay := e.txCreate(map[string]any{
		"type": "income", "amount": eur(200000), "date": "2026-12-01",
		"sourceId": bank.ID, "categoryId": salary, "incomeKind": "regular", "note": "December",
	})
	tr := decodeInto[txTransaction](t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": cm.ID, "toSourceId": bank.ID, "amount": eur(3000), "date": "2026-12-04",
	}), 201)

	tests := []struct {
		name  string
		query url.Values
		want  []string
	}{
		{"date range inclusive", q("from", "2026-12-03", "to", "2026-12-05"), []string{booster.ID, tr.ID, lunch.ID}},
		{"from only", q("from", "2026-12-05"), []string{pct.ID, booster.ID}},
		{"to only", q("to", "2026-11-30"), []string{nov.ID}},
		{"type expense", q("type", "expense"), []string{pct.ID, booster.ID, lunch.ID, nov.ID}},
		{"type income", q("type", "income"), []string{pay.ID}},
		{"type transfer", q("type", "transfer"), []string{tr.ID}},
		{"source matches the receiving side of a transfer", q("sourceId", bank.ID), []string{booster.ID, tr.ID, lunch.ID, pay.ID, nov.ID}},
		{"source matches the sending side of a transfer", q("sourceId", cm.ID), []string{tr.ID}},
		{"category", q("categoryId", tcgs), []string{booster.ID, nov.ID}},
		{"amount range inclusive", q("minCents", "900", "maxCents", "1250"), []string{pct.ID, lunch.ID}},
		{"min only", q("minCents", "14000"), []string{booster.ID, pay.ID}},
		{"text on note, case-insensitive", q("q", "BOOSTER"), []string{booster.ID}},
		{"text on category name", q("q", "tcg"), []string{booster.ID, nov.ID}},
		{"text matches note or category", q("q", "food"), []string{pct.ID, lunch.ID}},
		{"percent is literal", q("q", "50%"), []string{pct.ID}},
		{"underscore is literal", q("q", "o_f"), nil},
		{"no match", q("q", "nothing like this"), nil},
		{"category + date range + text", q("categoryId", tcgs, "from", "2026-12-01", "to", "2026-12-31", "q", "box"), []string{booster.ID}},
		{"everything combined", q("type", "expense", "sourceId", bank.ID, "categoryId", food, "from", "2026-12-01",
			"to", "2026-12-31", "q", "ana", "minCents", "1000", "maxCents", "2000"), []string{lunch.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := e.lsAll(tt.query)
			if !slices.Equal(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}

	t.Run("filters hold across pages", func(t *testing.T) {
		got := e.lsAll(q("sourceId", bank.ID, "limit", "2"))
		want := []string{booster.ID, tr.ID, lunch.ID, pay.ID, nov.ID}
		if !slices.Equal(got, want) {
			t.Fatalf("got %v, want %v", got, want)
		}
	})
}

func TestListTransactionsTransfersDoNotCountAsIncomeOrExpense(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	cm := e.create("Cardmarket", "marketplace", cents(20000))
	bank := e.create("Bank 1", "bank", nil)
	e.lsExpense(bank.ID, e.categoryNamed("Food").ID, "2026-12-02", 700, "")

	sum := func(typ string) int64 {
		var total int64
		for _, it := range e.lsPage(q("type", typ, "from", "2026-12-01", "to", "2026-12-31", "limit", "200")).Items {
			total += it.Amount.AmountCents
		}
		return total
	}
	inc, exp := sum("income"), sum("expense")
	wantStatus(t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": cm.ID, "toSourceId": bank.ID, "amount": eur(10000), "date": "2026-12-03",
	}), 201)
	if sum("income") != inc || sum("expense") != exp {
		t.Errorf("transfer changed month totals: income %d→%d, expense %d→%d", inc, sum("income"), exp, sum("expense"))
	}
}

func TestListTransactionsRejects(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	for name, query := range map[string]string{
		"garbage cursor":    "cursor=%21%21%21",
		"cursor not b64":    "cursor=abc|def",
		"from after to":     "from=2026-12-02&to=2026-12-01",
		"min above max":     "minCents=10&maxCents=5",
		"bad date":          "from=2026-13-01",
		"bad type":          "type=gift",
		"bad source id":     "sourceId=nope",
		"limit zero":        "limit=0",
		"limit too large":   "limit=201",
		"negative min":      "minCents=-1",
		"query too long":    "q=" + strings.Repeat("a", 201),
		"non-numeric max":   "maxCents=ten",
		"bad category id":   "categoryId=123",
		"non-numeric limit": "limit=many",
	} {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("GET", "/transactions?"+query, nil), 400)
		})
	}
}

func TestListTransactionsIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID
	e.lsExpense(s.ID, food, "2026-12-03", 100, "shared word")

	for _, query := range []string{"", "?sourceId=" + s.ID, "?categoryId=" + food, "?q=shared"} {
		p := decodeInto[lsPage](t, e.b("GET", "/transactions"+query, nil), 200)
		if len(p.Items) != 0 {
			t.Errorf("user B sees %d of A's transactions for %q", len(p.Items), query)
		}
	}
}

func TestListTransactionsSearchTreatsBackslashLiterally(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID
	path := e.lsExpense(s.ID, food, "2026-12-03", 100, `saved to C:\temp`)
	pct := e.lsExpense(s.ID, food, "2026-12-04", 100, "ends in C:%")

	for query, want := range map[string][]string{
		`C:\`:     {path.ID},
		`\`:       {path.ID},
		`C:\temp`: {path.ID},
		`C:%`:     {pct.ID},
	} {
		if got := e.lsAll(q("q", query)); !slices.Equal(got, want) {
			t.Errorf("q=%q: got %v, want %v", query, got, want)
		}
	}
}

func TestListTransactionsTotalsCoverTheWholeFilteredRange(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank", "bank", cents(100000))
	cm := e.create("Cardmarket", "marketplace", nil)
	food := e.categoryNamed("Food").ID
	tcgs := e.categoryNamed("TCGs").ID
	salary := e.categoryNamed("Salary").ID

	e.lsExpense(bank.ID, food, "2026-12-03", 1250, "")
	e.lsExpense(bank.ID, tcgs, "2026-12-05", 14000, "")
	e.lsExpense(bank.ID, food, "2026-12-09", 800, "")
	e.lsExpense(bank.ID, food, "2026-11-20", 500, "")
	e.txCreate(map[string]any{
		"type": "income", "amount": eur(200000), "date": "2026-12-01",
		"sourceId": bank.ID, "categoryId": salary, "incomeKind": "regular",
	})
	decodeInto[txTransaction](t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": cm.ID, "toSourceId": bank.ID, "amount": eur(3000), "date": "2026-12-04",
	}), 201)

	tests := []struct {
		name            string
		query           url.Values
		spent, received int64
	}{
		{"date range, transfers excluded", q("from", "2026-12-01", "to", "2026-12-31", "limit", "1"), 16050, 200000},
		{"date range + category", q("from", "2026-12-01", "to", "2026-12-31", "categoryId", food, "limit", "1"), 2050, 0},
		{"nothing matches", q("from", "2025-01-01", "to", "2025-01-31"), 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := e.lsPage(tt.query)
			if p.Totals == nil {
				t.Fatal("first page has no totals")
			}
			if p.Totals.Spent.AmountCents != tt.spent || p.Totals.Received.AmountCents != tt.received {
				t.Fatalf("got spent %d received %d, want %d and %d",
					p.Totals.Spent.AmountCents, p.Totals.Received.AmountCents, tt.spent, tt.received)
			}
			if p.Totals.Spent.Currency != "EUR" || p.Totals.Received.Currency != "EUR" {
				t.Fatalf("currency: %+v", p.Totals)
			}
		})
	}

	t.Run("later pages carry no totals", func(t *testing.T) {
		first := e.lsPage(q("from", "2026-12-01", "to", "2026-12-31", "limit", "1"))
		next := e.lsPage(q("from", "2026-12-01", "to", "2026-12-31", "limit", "1", "cursor", *first.NextCursor))
		if next.Totals != nil {
			t.Fatalf("totals on a later page: %+v", next.Totals)
		}
	})
}
