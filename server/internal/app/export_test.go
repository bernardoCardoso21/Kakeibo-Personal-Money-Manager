package app_test

import (
	"encoding/csv"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const expHeader = "\ufeffdate;type;amount;source;to_source;category;income_kind;adds_to_budget;note\r\n"

func (e *srcEnv) expFile(query url.Values) string {
	e.t.Helper()
	r := e.a("GET", "/transactions/export?"+query.Encode(), nil)
	wantStatus(e.t, r, 200)
	return string(r.body)
}

// expRows returns the data rows of an export.
func (e *srcEnv) expRows(query url.Values) [][]string {
	e.t.Helper()
	body, ok := strings.CutPrefix(e.expFile(query), expHeader)
	if !ok {
		e.t.Fatalf("export does not start with the header")
	}
	r := csv.NewReader(strings.NewReader(body))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		e.t.Fatal(err)
	}
	return rows
}

func expWant(t *testing.T, got string, lines ...string) {
	t.Helper()
	want := expHeader
	for _, l := range lines {
		want += l + "\r\n"
	}
	if got != want {
		t.Fatalf("export =\n%q\nwant\n%q", got, want)
	}
}

func TestExportFormat(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank", "bank", nil), e.create("Cash", "cash", nil)
	food, salary := e.createCategory("Snacks", "expense").ID, e.categoryNamed("Salary").ID
	e.lsExpense(bank.ID, food, "2026-12-10", 1250, "Lunch; with \"Ana\"")
	for _, in := range []struct {
		date, kind string
		cents      int64
	}{{"2026-12-09", "regular", 150000}, {"2026-12-08", "extra", 5}} {
		body := txIncomeBody(bank.ID, salary, in.cents, in.kind)
		body["date"] = in.date
		e.txCreate(body)
	}
	wantStatus(t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": bank.ID, "toSourceId": cash.ID, "amount": eur(2000), "date": "2026-12-07",
	}), 201)
	wantStatus(t, e.a("POST", "/sources/"+cash.ID+"/adjust", map[string]any{"actualBalance": eur(1900)}), 200)
	wantStatus(t, e.a("POST", "/sources/"+bank.ID+"/adjust", map[string]any{"actualBalance": eur(146000)}), 200)
	e.exec(`UPDATE transactions SET date = '2026-12-06' WHERE type = 'adjustment' AND source_id = $1`, cash.ID)
	e.exec(`UPDATE transactions SET date = '2026-12-05' WHERE type = 'adjustment' AND source_id = $1`, bank.ID)
	e.exec(`UPDATE transactions SET note = NULL WHERE type = 'adjustment'`)
	e.txArchiveCategory(food)
	wantStatus(t, e.a("POST", "/sources/"+cash.ID+"/archive", nil), 200)

	r := e.a("GET", "/transactions/export", nil)
	wantStatus(t, r, 200)
	if got := r.Header.Get("Content-Type"); got != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if got, want := r.Header.Get("Content-Disposition"), `attachment; filename="kakeibo-transactions.csv"`; got != want {
		t.Errorf("Content-Disposition = %q", got)
	}
	expWant(t, string(r.body),
		`2026-12-10;expense;-12,50;Bank;;Snacks;;;"Lunch; with ""Ana"""`,
		`2026-12-09;income;1500,00;Bank;;Salary;regular;no;`,
		`2026-12-08;income;0,05;Bank;;Salary;extra;yes;`,
		`2026-12-07;transfer;-20,00;Bank;Cash;;;;`,
		`2026-12-06;adjustment;-1,00;Cash;;;;;`,
		`2026-12-05;adjustment;-20,05;Bank;;;;;`,
	)

	e.exec(`UPDATE transactions SET direction = 'increase' WHERE type = 'adjustment' AND source_id = $1`, bank.ID)
	if got := e.expRows(q("type", "adjustment")); got[1][2] != "20,05" {
		t.Errorf("increasing adjustment = %q", got[1][2])
	}
}

func TestExportEscapesFormulas(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("=Bank", "bank", nil), e.create("+Cash", "cash", nil)
	cat := e.createCategory("@Food", "expense").ID
	// The API trims notes, so a leading tab or return can only come from the database.
	for i, note := range []string{"=1+1", "+351", "-5", "@home", "\ttab", "\rcr", "a=b"} {
		tx := e.lsExpense(bank.ID, cat, fmt.Sprintf("2026-12-%02d", 10-i), 100, "x")
		e.exec(`UPDATE transactions SET note = $1 WHERE id = $2`, note, tx.ID)
	}
	wantStatus(t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": bank.ID, "toSourceId": cash.ID, "amount": eur(100), "date": "2026-12-01",
	}), 201)

	row := func(day, note string) string {
		return "2026-12-" + day + ";expense;-1,00;'=Bank;;'@Food;;;" + note
	}
	// csv.Writer drops a lone carriage return when it writes CRLF line ends.
	expWant(t, e.expFile(nil),
		row("10", "'=1+1"),
		row("09", "'+351"),
		row("08", "'-5"),
		row("07", "'@home"),
		row("06", "'\ttab"),
		row("05", `"'cr"`),
		row("04", "a=b"),
		"2026-12-01;transfer;-1,00;'=Bank;'+Cash;;;;",
	)
}

func TestExportFilters(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank", "bank", cents(100000))
	cm := e.create("Cardmarket", "marketplace", nil)
	food, tcgs, salary := e.categoryNamed("Food").ID, e.categoryNamed("TCGs").ID, e.categoryNamed("Salary").ID
	e.lsExpense(bank.ID, food, "2026-12-03", 1250, "Lunch with Ana")
	e.lsExpense(bank.ID, tcgs, "2026-12-05", 14000, "Pro Tour booster box")
	e.lsExpense(bank.ID, tcgs, "2026-11-20", 500, "sleeves")
	e.lsExpense(cm.ID, food, "2026-12-06", 900, "50% off_sale")
	e.txCreate(map[string]any{
		"type": "income", "amount": eur(200000), "date": "2026-12-01",
		"sourceId": bank.ID, "categoryId": salary, "incomeKind": "regular", "note": "December",
	})
	wantStatus(t, e.a("POST", "/transfers", map[string]any{
		"fromSourceId": cm.ID, "toSourceId": bank.ID, "amount": eur(3000), "date": "2026-12-04", "note": "payout",
	}), 201)

	same := func(t *testing.T, query url.Values) int {
		t.Helper()
		var want, got []string
		page := url.Values{"limit": {"200"}}
		for k, v := range query {
			page[k] = v
		}
		for {
			p := e.lsPage(page)
			for _, it := range p.Items {
				want = append(want, it.Date+" "+it.Type+" "+*it.Note)
			}
			if p.NextCursor == nil {
				break
			}
			page.Set("cursor", *p.NextCursor)
		}
		for _, r := range e.expRows(query) {
			got = append(got, r[0]+" "+r[1]+" "+r[8])
		}
		if !slices.Equal(got, want) {
			t.Fatalf("export = %v, list = %v", got, want)
		}
		return len(got)
	}
	for name, query := range map[string]url.Values{
		"none":     nil,
		"from":     q("from", "2026-12-04"),
		"to":       q("to", "2026-12-03"),
		"type":     q("type", "expense"),
		"source":   q("sourceId", cm.ID),
		"category": q("categoryId", tcgs),
		"text":     q("q", "food"),
		"literal":  q("q", "50%"),
		"min":      q("minCents", "1250"),
		"max":      q("maxCents", "900"),
		"combined": q("type", "expense", "sourceId", bank.ID, "from", "2026-12-01", "q", "box"),
	} {
		t.Run(name, func(t *testing.T) {
			if same(t, query) == 0 {
				t.Fatal("the filter matches nothing")
			}
		})
	}

	t.Run("more rows than a page", func(t *testing.T) {
		e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, note)
			SELECT $1, 'expense', g, DATE '2026-12-01' + (g % 10), $2, $3, g::text FROM generate_series(1, 250) g`,
			e.userA, bank.ID, food)
		if n := same(t, nil); n != 256 {
			t.Fatalf("%d rows, want 256", n)
		}
	})
}

func TestExportImportsAgain(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	from, to := e.create("Bank", "bank", nil), e.create("Copy", "bank", nil)
	food, salary := e.categoryNamed("Food").ID, e.categoryNamed("Salary").ID
	e.lsExpense(from.ID, food, "2026-12-03", 1250, "=SUM(A1)")
	e.lsExpense(from.ID, food, "2026-12-04", 80, `Café; "Central"`)
	e.lsExpense(from.ID, food, "2026-12-05", 123456, "@shop")
	body := txIncomeBody(from.ID, salary, 250000, "regular")
	body["note"] = "-December-"
	e.txCreate(body)

	p := e.impPreview(to.ID, e.expFile(q("sourceId", from.ID)))
	impWantStatuses(t, p, "new", "new", "new", "new")
	impWantResult(t, e.impCommit(to.ID, impRows(p)), 4, 0)
	e.txWantBalances(to.ID, e.txBal(from.ID))
	list := func(sourceID string) []string {
		var out []string
		for _, tx := range e.impTxs(sourceID) {
			out = append(out, fmt.Sprintf("%s %s %d %s", tx.Date, tx.Type, tx.Amount.AmountCents, *tx.Note))
		}
		slices.Sort(out)
		return out
	}
	if got, want := list(to.ID), list(from.ID); !slices.Equal(got, want) {
		t.Fatalf("imported %q, want %q", got, want)
	}
}

func TestExportIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	food := e.categoryNamed("Food").ID
	e.lsExpense(s.ID, food, "2026-12-03", 100, "shared word")

	for _, query := range []string{"", "?sourceId=" + s.ID, "?categoryId=" + food, "?q=shared"} {
		r := e.b("GET", "/transactions/export"+query, nil)
		wantStatus(t, r, 200)
		expWant(t, string(r.body))
	}
	for _, query := range []string{
		"from=2026-12-02&to=2026-12-01", "minCents=10&maxCents=5", "type=gift", "sourceId=nope",
		"q=" + strings.Repeat("a", 201),
	} {
		wantProblem(t, e.a("GET", "/transactions/export?"+query, nil), 400)
	}
}
