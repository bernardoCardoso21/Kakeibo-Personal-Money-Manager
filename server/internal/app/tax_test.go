package app_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type taxFields struct {
	RateBps *int   `json:"rateBps"`
	From    string `json:"from"`
}

type taxCategory struct {
	catCategory
	Tax *taxFields `json:"tax"`
}

func taxRate(bps int, from string) map[string]any {
	return map[string]any{"rateBps": bps, "from": from}
}

func taxPayments(from string) map[string]any { return map[string]any{"from": from} }

func (e *srcEnv) setTax(categoryID string, tax any) taxCategory {
	e.t.Helper()
	return decodeInto[taxCategory](e.t, e.a("PATCH", "/categories/"+categoryID, map[string]any{"tax": tax}), 200)
}

func wantTax(t *testing.T, label string, got *taxFields, bps int, from string) {
	t.Helper()
	if got == nil || got.From != from || (bps == 0) != (got.RateBps == nil) || (bps != 0 && *got.RateBps != bps) {
		t.Fatalf("%s: tax = %+v, want rate %d from %s", label, got, bps, from)
	}
}

func TestCategoryTaxCreate(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	c := decodeInto[taxCategory](t, e.a("POST", "/categories", map[string]any{
		"name": "Freelance", "kind": "income", "tax": taxRate(2550, "2026-01-01"),
	}), 201)
	wantTax(t, "income", c.Tax, 2550, "2026-01-01")
	c = decodeInto[taxCategory](t, e.a("POST", "/categories", map[string]any{
		"name": "IRS", "kind": "expense", "tax": taxPayments("2026-02-01"),
	}), 201)
	wantTax(t, "expense", c.Tax, 0, "2026-02-01")
	c = decodeInto[taxCategory](t, e.a("POST", "/categories", map[string]any{"name": "Plain", "kind": "income"}), 201)
	if c.Tax != nil {
		t.Fatalf("plain category has tax %+v", c.Tax)
	}
}

func TestCategoryTaxUpdate(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	metafy, other := e.categoryNamed("Metafy").ID, e.categoryNamed("Other").ID

	wantTax(t, "set on a system category", e.setTax(metafy, taxRate(2500, "2026-01-01")).Tax, 2500, "2026-01-01")
	wantTax(t, "replace", e.setTax(metafy, taxRate(1, "2025-06-30")).Tax, 1, "2025-06-30")
	c := decodeInto[taxCategory](t, e.a("PATCH", "/categories/"+metafy, map[string]any{"name": "Coaching"}), 200)
	wantTax(t, "unchanged by a rename", c.Tax, 1, "2025-06-30")
	c = e.setTax(metafy, taxRate(10000, "2025-06-30"))
	wantTax(t, "full rate", c.Tax, 10000, "2025-06-30")
	if c.Name != "Coaching" {
		t.Errorf("setting tax changed the name to %q", c.Name)
	}
	if c = e.setTax(metafy, nil); c.Tax != nil {
		t.Fatalf("after clearing: %+v", c.Tax)
	}
	wantTax(t, "payments", e.setTax(other, taxPayments("2026-01-01")).Tax, 0, "2026-01-01")

	list := decodeInto[struct {
		Items []taxCategory `json:"items"`
	}](t, e.a("GET", "/categories", nil), 200)
	for _, c := range list.Items {
		if c.ID == other {
			wantTax(t, "listed", c.Tax, 0, "2026-01-01")
		} else if c.Tax != nil {
			t.Errorf("%s has tax %+v", c.Name, c.Tax)
		}
	}

	old := e.createCategory("Old gig", "income").ID
	wantStatus(t, e.a("POST", "/categories/"+old+"/archive", nil), 200)
	wantTax(t, "archived category", e.setTax(old, taxRate(2000, "2026-01-01")).Tax, 2000, "2026-01-01")
}

func TestCategoryTaxValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	income, expense := e.categoryNamed("Metafy").ID, e.categoryNamed("Other").ID
	for name, tc := range map[string]struct {
		id, kind string
		tax      any
	}{
		"rate 0":               {income, "income", taxRate(0, "2026-01-01")},
		"negative rate":        {income, "income", taxRate(-1, "2026-01-01")},
		"rate over 100%":       {income, "income", taxRate(10001, "2026-01-01")},
		"fractional rate":      {income, "income", map[string]any{"rateBps": 12.5, "from": "2026-01-01"}},
		"income without rate":  {income, "income", taxPayments("2026-01-01")},
		"income without date":  {income, "income", map[string]any{"rateBps": 2500}},
		"impossible date":      {income, "income", taxRate(2500, "2026-02-30")},
		"year 0":               {income, "income", taxRate(2500, "0000-01-01")},
		"rate on expense":      {expense, "expense", taxRate(2500, "2026-01-01")},
		"expense without date": {expense, "expense", map[string]any{}},
	} {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("PATCH", "/categories/"+tc.id, map[string]any{"tax": tc.tax}), 400)
			wantProblem(t, e.a("POST", "/categories", map[string]any{"name": "New " + name, "kind": tc.kind, "tax": tc.tax}), 400)
		})
	}
}

func TestCategoryTaxIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	id := e.categoryNamed("Metafy").ID
	wantProblem(t, e.b("PATCH", "/categories/"+id, map[string]any{"tax": taxRate(2500, "2026-01-01")}), 404)
	wantProblem(t, e.b("PATCH", "/categories/"+id, map[string]any{"tax": nil}), 404)
}

type taxReserve struct {
	Reserve    srcMoney `json:"reserve"`
	SetAside   srcMoney `json:"setAside"`
	Payments   srcMoney `json:"payments"`
	Categories []struct {
		CategoryID string   `json:"categoryId"`
		Name       string   `json:"name"`
		Color      string   `json:"color"`
		RateBps    int      `json:"rateBps"`
		From       string   `json:"from"`
		Income     srcMoney `json:"income"`
		SetAside   srcMoney `json:"setAside"`
	} `json:"categories"`
}

// String is "reserve = set aside - payments: name rate from income>set aside, ..."
func (r taxReserve) String() string {
	cats := make([]string, len(r.Categories))
	for i, c := range r.Categories {
		cats[i] = fmt.Sprintf("%s %d %s %d>%d", c.Name, c.RateBps, c.From, c.Income.AmountCents, c.SetAside.AmountCents)
	}
	return fmt.Sprintf("%d = %d - %d: %s", r.Reserve.AmountCents, r.SetAside.AmountCents, r.Payments.AmountCents, strings.Join(cats, ", "))
}

type taxDash struct {
	budDashboard
	TaxReserve *srcMoney `json:"taxReserve"`
}

func (e *srcEnv) taxDash() taxDash {
	e.t.Helper()
	return decodeInto[taxDash](e.t, e.a("GET", "/dashboard", nil), 200)
}

func (e *srcEnv) wantReserve(label, want string) {
	e.t.Helper()
	got := decodeInto[taxReserve](e.t, e.a("GET", "/tax-reserve", nil), 200)
	if got.String() != want {
		e.t.Fatalf("%s: reserve\n got %s\nwant %s", label, got, want)
	}
	d := e.taxDash()
	if d.TaxReserve == nil || *d.TaxReserve != got.Reserve {
		e.t.Fatalf("%s: dashboard reserve = %v, want %v", label, d.TaxReserve, got.Reserve)
	}
	if free := d.NetWorth.AmountCents - d.AllocatedToGoals.AmountCents - got.Reserve.AmountCents; d.FreeMoney.AmountCents != free {
		e.t.Fatalf("%s: free money = %d, want %d", label, d.FreeMoney.AmountCents, free)
	}
}

func (e *srcEnv) taxIncome(sourceID, categoryID, date string, c int64) {
	e.t.Helper()
	body := txIncomeBody(sourceID, categoryID, c, "regular")
	body["date"] = date
	e.txCreate(body)
}

func TestTaxReserveAbsentWithoutARate(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank := e.create("Bank", "bank", cents(1000))
	other := e.categoryNamed("Other").ID
	e.setTax(other, taxPayments("2026-01-01"))
	e.budExpense(bank.ID, other, "2026-12-01", 300)

	d := e.taxDash()
	if d.TaxReserve != nil {
		t.Errorf("dashboard reserve = %+v, want none", d.TaxReserve)
	}
	budWantMoney(t, "free", d.FreeMoney, 700)
	got := decodeInto[taxReserve](t, e.a("GET", "/tax-reserve", nil), 200)
	if got.String() != "0 = 0 - 300: " || got.Categories == nil {
		t.Errorf("reserve = %s, categories %v", got, got.Categories)
	}
}

func TestTaxReserveFromIncomeAndPayments(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, cash := e.create("Bank", "bank", cents(100000)), e.create("Cash", "cash", nil)
	metafy, cards, salary, irs := e.categoryNamed("Metafy").ID, e.categoryNamed("Cardmarket sales").ID, e.categoryNamed("Salary").ID, e.createCategory("IRS", "expense").ID
	g := e.glCreate("Trip", 500000, "")
	e.glContribute(g.ID, 20000)

	e.setTax(metafy, taxRate(2500, "2026-01-01"))
	e.setTax(cards, taxRate(1150, "2026-06-15"))
	e.wantReserve("no income yet", "0 = 0 - 0: Cardmarket sales 1150 2026-06-15 0>0, Metafy 2500 2026-01-01 0>0")

	e.taxIncome(bank.ID, metafy, "2025-12-31", 99999)
	e.taxIncome(bank.ID, metafy, "2026-01-01", 101)
	e.taxIncome(bank.ID, metafy, "2027-03-01", 40000)
	e.taxIncome(bank.ID, cards, "2026-06-14", 99999)
	e.taxIncome(bank.ID, cards, "2026-06-15", 1)
	e.taxIncome(bank.ID, cards, "2026-12-14", 1)
	e.taxIncome(bank.ID, salary, "2026-12-01", 185000)
	decodeInto[txTransaction](t, e.a("POST", "/transfers", trBody(bank.ID, cash.ID, 5000)), 201)
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+cash.ID+"/adjust", map[string]any{"actualBalance": eur(9000)}), 200)
	const taxed = "Cardmarket sales 1150 2026-06-15 2>1, Metafy 2500 2026-01-01 40101>10026"
	e.wantReserve("income since each date, one rounding per category", "10027 = 10027 - 0: "+taxed)

	e.setTax(irs, taxPayments("2026-07-01"))
	e.budExpense(bank.ID, irs, "2026-06-30", 700)
	e.budExpense(bank.ID, e.categoryNamed("Food").ID, "2026-12-01", 900)
	free := e.taxDash().FreeMoney.AmountCents
	e.budExpense(bank.ID, irs, "2026-07-01", 4000)
	e.budExpense(bank.ID, irs, "2026-12-20", 6000)
	e.wantReserve("payments since their date", "27 = 10027 - 10000: "+taxed)
	budWantMoney(t, "free after paying tax", e.taxDash().FreeMoney, free)

	e.budExpense(bank.ID, irs, "2026-12-10", 127)
	e.wantReserve("overpaid", "0 = 10027 - 10127: "+taxed)
	budWantMoney(t, "free after overpaying by 100", e.taxDash().FreeMoney, free-100)

	e.setTax(metafy, taxRate(10000, "2027-01-01"))
	e.wantReserve("a new rate and date apply to what is already there",
		"29874 = 40001 - 10127: Cardmarket sales 1150 2026-06-15 2>1, Metafy 10000 2027-01-01 40000>40000")
	e.setTax(metafy, nil)
	e.wantReserve("cleared", "0 = 1 - 10127: Cardmarket sales 1150 2026-06-15 2>1")
}

func TestTaxReserveCountsArchivedCategoriesAndSources(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	shop := e.create("Shop", "marketplace", nil)
	gig, irs := e.createCategory("Gig", "income").ID, e.createCategory("IRS", "expense").ID
	e.setTax(gig, taxRate(2000, "2026-01-01"))
	e.setTax(irs, taxPayments("2026-01-01"))
	e.taxIncome(shop.ID, gig, "2026-12-01", 10000)
	e.budExpense(shop.ID, irs, "2026-12-02", 500)
	const want = "1500 = 2000 - 500: Gig 2000 2026-01-01 10000>2000"
	for _, id := range []string{gig, irs} {
		wantStatus(t, e.a("POST", "/categories/"+id+"/archive", nil), 200)
	}
	e.wantReserve("archived categories", want)
	wantStatus(t, e.a("POST", "/sources/"+shop.ID+"/archive", nil), 200)
	e.wantReserve("archived source", want)
	budWantMoney(t, "free money may be negative", e.taxDash().FreeMoney, -1500)
}

func TestTaxRateLeavesEverythingElseAlone(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, metafy := e.create("Bank", "bank", cents(100000)), e.categoryNamed("Metafy").ID
	e.budSet("2026-12", 150000)
	wantStatus(t, e.a("POST", "/named-budgets", map[string]any{
		"name": "Food", "amount": eur(10000), "period": "month", "categoryIds": []string{e.categoryNamed("Food").ID},
	}), 201)
	e.taxIncome(bank.ID, metafy, "2026-11-01", 50000)
	e.taxIncome(bank.ID, metafy, "2026-12-01", 30000)
	e.budExpense(bank.ID, e.categoryNamed("Food").ID, "2026-12-02", 2500)

	paths := []string{"/budgets/2026-12", "/summary/month/2026-12", "/named-budgets", "/forecast", "/sources"}
	read := func() (out []string) {
		for _, p := range paths {
			r := e.a("GET", p, nil)
			wantStatus(t, r, 200)
			out = append(out, string(r.body))
		}
		var dash map[string]json.RawMessage
		if err := json.Unmarshal(e.a("GET", "/dashboard", nil).body, &dash); err != nil {
			t.Fatal(err)
		}
		delete(dash, "freeMoney")
		delete(dash, "taxReserve")
		rest, err := json.Marshal(dash)
		if err != nil {
			t.Fatal(err)
		}
		return append(out, string(rest))
	}
	before := read()
	e.setTax(metafy, taxRate(2500, "2026-01-01"))
	e.wantReserve("set", "20000 = 20000 - 0: Metafy 2500 2026-01-01 80000>20000")
	for i, after := range read() {
		if after != before[i] {
			t.Errorf("%s changed:\n%s\n%s", append(paths, "/dashboard")[i], before[i], after)
		}
	}
}

func TestTaxReserveIsolationAndAuth(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, metafy, irs := e.create("Bank", "bank", nil), e.categoryNamed("Metafy").ID, e.createCategory("IRS", "expense").ID
	e.setTax(metafy, taxRate(2500, "2026-01-01"))
	e.setTax(irs, taxPayments("2026-01-01"))
	e.taxIncome(bank.ID, metafy, "2026-12-01", 10000)
	e.budExpense(bank.ID, irs, "2026-12-01", 100)
	if got := decodeInto[taxReserve](t, e.b("GET", "/tax-reserve", nil), 200); got.String() != "0 = 0 - 0: " {
		t.Errorf("user B sees %s", got)
	}
	d := decodeInto[taxDash](t, e.b("GET", "/dashboard", nil), 200)
	if d.TaxReserve != nil || d.FreeMoney.AmountCents != 0 {
		t.Errorf("user B's dashboard: %+v", d)
	}
	wantProblem(t, e.req("", "GET", "/tax-reserve", nil), 401)
}

func TestTaxReserveTooLargeFailsInsteadOfWrapping(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		kind string
		bps  int
	}{
		"set-aside": {"income", 10000},
		"income":    {"income", 1},
		"payments":  {"expense", 10000},
	} {
		t.Run(name, func(t *testing.T) {
			e := newBudEnvDefault(t)
			bank, metafy, irs := e.create("Bank", "bank", nil), e.categoryNamed("Metafy").ID, e.createCategory("IRS", "expense").ID
			e.setTax(metafy, taxRate(tc.bps, "2026-01-01"))
			e.setTax(irs, taxPayments("2026-01-01"))
			cat, incomeKind := metafy, any("regular")
			if tc.kind == "expense" {
				cat, incomeKind = irs, nil
			}
			// Inserted directly: the API caps single amounts.
			e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind)
			        VALUES ($1, $2, 5000000000000000000, '2026-11-02', $3, $4, $5)`, e.userA, tc.kind, bank.ID, cat, incomeKind)
			wantProblem(t, e.a("GET", "/tax-reserve", nil), 500)
			wantProblem(t, e.a("GET", "/dashboard", nil), 500)
		})
	}
}
