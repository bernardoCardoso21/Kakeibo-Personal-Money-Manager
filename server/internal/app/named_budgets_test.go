package app_test

import (
	"bytes"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

type nbBudget struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Amount        srcMoney   `json:"amount"`
	CategoryIDs   []string   `json:"categoryIds"`
	Period        string     `json:"period"`
	IntervalWeeks *int       `json:"intervalWeeks"`
	StartWeek     *string    `json:"startWeek"`
	From          string     `json:"from"`
	To            string     `json:"to"`
	Spent         srcMoney   `json:"spent"`
	Remaining     srcMoney   `json:"remaining"`
	Percent       float64    `json:"percent"`
	Status        string     `json:"status"`
	ArchivedAt    *time.Time `json:"archivedAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
}

type nbList struct {
	Items []nbBudget `json:"items"`
}

func nbMonth() map[string]any { return map[string]any{"period": "month"} }

func nbWeeks(n int, start string) map[string]any {
	return map[string]any{"period": "weeks", "intervalWeeks": n, "startWeek": start}
}

func nbBody(name string, amount int64, period map[string]any, categoryIDs ...string) map[string]any {
	body := map[string]any{"name": name, "amount": eur(amount), "categoryIds": categoryIDs}
	maps.Copy(body, period)
	return body
}

func (e *srcEnv) nbCreate(name string, amount int64, period map[string]any, categoryIDs ...string) nbBudget {
	e.t.Helper()
	return decodeInto[nbBudget](e.t, e.a("POST", "/named-budgets", nbBody(name, amount, period, categoryIDs...)), 201)
}

func (e *srcEnv) nbGet(id, query string) nbBudget {
	e.t.Helper()
	return decodeInto[nbBudget](e.t, e.a("GET", "/named-budgets/"+id+query, nil), 200)
}

func (e *srcEnv) nbPatch(id string, body map[string]any) nbBudget {
	e.t.Helper()
	return decodeInto[nbBudget](e.t, e.a("PATCH", "/named-budgets/"+id, body), 200)
}

func (e *srcEnv) nbList(query string) []nbBudget {
	e.t.Helper()
	return decodeInto[nbList](e.t, e.a("GET", "/named-budgets"+query, nil), 200).Items
}

func nbWantPeriod(t *testing.T, b nbBudget, from, to string) {
	t.Helper()
	if b.From != from || b.To != to {
		t.Fatalf("%s period = %s to %s, want %s to %s", b.Name, b.From, b.To, from, to)
	}
}

func nbWantCategories(t *testing.T, b nbBudget, want ...string) {
	t.Helper()
	got := slices.Sorted(slices.Values(b.CategoryIDs))
	if !slices.Equal(got, slices.Sorted(slices.Values(want))) {
		t.Fatalf("%s categoryIds = %v, want %v", b.Name, b.CategoryIDs, want)
	}
}

func TestNamedBudgetSpentAcrossCategories(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	cash := e.create("Cash", "cash", nil)
	tcgs, trips := e.categoryNamed("TCGs").ID, e.categoryNamed("Trips").ID
	e.budExpense(bank.ID, tcgs, "2026-12-10", 10000)
	e.budExpense(bank.ID, trips, "2026-12-20", 10000)
	e.budExpense(bank.ID, e.categoryNamed("Food").ID, "2026-12-10", 5000)
	e.budIncome(bank.ID, "2026-12-10", 7000, "extra", budBool(true))
	e.trCreate(bank.ID, cash.ID, 3000)

	created := e.nbCreate("  Hobbies ", 60000, nbMonth(), tcgs, trips)
	listed := e.nbList("")
	if len(listed) != 1 {
		t.Fatalf("list has %d budgets, want 1", len(listed))
	}
	for where, b := range map[string]nbBudget{"create": created, "get": e.nbGet(created.ID, ""), "list": listed[0]} {
		if b.ID == "" || b.ID != created.ID || b.Name != "Hobbies" || b.Period != "month" || b.ArchivedAt != nil ||
			b.CreatedAt.IsZero() || b.UpdatedAt.IsZero() {
			t.Fatalf("%s: unexpected budget %+v", where, b)
		}
		if b.IntervalWeeks != nil || b.StartWeek != nil {
			t.Fatalf("%s: month budget has weeks fields: %+v", where, b)
		}
		nbWantCategories(t, b, tcgs, trips)
		nbWantPeriod(t, b, "2026-12-01", "2026-12-31")
		budWantMoney(t, where+" amount", b.Amount, 60000)
		budWantMoney(t, where+" spent", b.Spent, 20000)
		budWantMoney(t, where+" remaining", b.Remaining, 40000)
		budWantPercent(t, where, b.Percent, 33.33)
		if b.Status != "ok" {
			t.Fatalf("%s: status = %s, want ok", where, b.Status)
		}
	}
}

func TestNamedBudgetStatus(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food := e.categoryNamed("Food").ID
	b := e.nbCreate("Groceries", 10000, nbMonth(), food)

	for _, step := range []struct {
		expense, spent, remaining int64
		status                    string
	}{
		{7999, 7999, 2001, "ok"},
		{1, 8000, 2000, "warning"},
		{2000, 10000, 0, "over"},
		{2000, 12000, -2000, "over"},
	} {
		e.budExpense(bank.ID, food, "2026-12-10", step.expense)
		got := e.nbGet(b.ID, "")
		budWantMoney(t, "spent", got.Spent, step.spent)
		budWantMoney(t, "remaining", got.Remaining, step.remaining)
		if got.Status != step.status {
			t.Fatalf("status at %d = %s, want %s", step.spent, got.Status, step.status)
		}
	}
}

func TestNamedBudgetPeriodBoundaries(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food := e.categoryNamed("Food").ID
	e.budExpense(bank.ID, food, "2026-12-06", 1)
	e.budExpense(bank.ID, food, "2026-12-07", 10)
	e.budExpense(bank.ID, food, "2026-12-20", 100)
	e.budExpense(bank.ID, food, "2026-12-21", 1000)

	b := e.nbCreate("Groceries", 15000, nbWeeks(2, "2026-12-07"), food)
	if b.Period != "weeks" || b.IntervalWeeks == nil || *b.IntervalWeeks != 2 || b.StartWeek == nil || *b.StartWeek != "2026-12-07" {
		t.Fatalf("weeks fields = %+v", b)
	}
	for _, tc := range []struct {
		query, from, to string
		spent           int64
	}{
		{"", "2026-12-07", "2026-12-20", 110},
		{"?date=2026-12-06", "2026-11-23", "2026-12-06", 1},
		{"?date=2026-12-21", "2026-12-21", "2027-01-03", 1000},
	} {
		listed := e.nbList(tc.query)
		if len(listed) != 1 {
			t.Fatalf("list%s has %d budgets, want 1", tc.query, len(listed))
		}
		for _, got := range []nbBudget{e.nbGet(b.ID, tc.query), listed[0]} {
			nbWantPeriod(t, got, tc.from, tc.to)
			budWantMoney(t, "spent"+tc.query, got.Spent, tc.spent)
		}
	}
}

func TestNamedBudgetDefaultsToLocalToday(t *testing.T) {
	t.Parallel()
	e := newSrcEnv(t, time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), time.FixedZone("UTC+1", 3600))
	b := e.nbCreate("Groceries", 10000, nbMonth(), e.categoryNamed("Food").ID)
	nbWantPeriod(t, b, "2027-01-01", "2027-01-31")
	nbWantPeriod(t, e.nbGet(b.ID, ""), "2027-01-01", "2027-01-31")
}

func TestNamedBudgetSharedCategory(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food, trips := e.categoryNamed("Food").ID, e.categoryNamed("Trips").ID
	first := e.nbCreate("Groceries", 10000, nbMonth(), food)
	second := e.nbCreate("Holidays", 50000, nbMonth(), food, trips)
	e.budExpense(bank.ID, food, "2026-12-10", 1500)

	budWantMoney(t, "first spent", e.nbGet(first.ID, "").Spent, 1500)
	budWantMoney(t, "second spent", e.nbGet(second.ID, "").Spent, 1500)
}

func TestNamedBudgetDuplicateCategoryIDs(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food := e.categoryNamed("Food").ID
	e.budExpense(bank.ID, food, "2026-12-10", 1500)

	b := e.nbCreate("Groceries", 10000, nbMonth(), food, food)
	nbWantCategories(t, b, food)
	budWantMoney(t, "spent", b.Spent, 1500)

	b = e.nbPatch(b.ID, map[string]any{"categoryIds": []string{food, food}})
	nbWantCategories(t, b, food)
	budWantMoney(t, "spent after patch", b.Spent, 1500)
}

func TestNamedBudgetFollowsExpenseChanges(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food := e.categoryNamed("Food").ID
	moved := e.budExpense(bank.ID, food, "2026-12-10", 1000)
	deleted := e.budExpense(bank.ID, food, "2026-12-11", 200)
	e.budExpense(bank.ID, food, "2026-12-12", 30)
	b := e.nbCreate("Groceries", 10000, nbMonth(), food)
	budWantMoney(t, "spent", b.Spent, 1230)

	e.txPatch(moved.ID, map[string]any{"categoryId": e.categoryNamed("Trips").ID})
	budWantMoney(t, "spent after recategorising", e.nbGet(b.ID, "").Spent, 230)

	wantStatus(t, e.a("DELETE", "/transactions/"+deleted.ID, nil), 204)
	budWantMoney(t, "spent after deleting", e.nbGet(b.ID, "").Spent, 30)
}

func TestNamedBudgetValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	food := e.categoryNamed("Food").ID
	archived := e.createCategory("Old hobby", "expense").ID
	e.txArchiveCategory(archived)
	badCategories := map[string]string{
		"income":       e.categoryNamed("Salary").ID,
		"unknown":      uuid.NewString(),
		"other user's": e.categoryID(e.userB, "expense").String(),
		"archived":     archived,
	}

	type invalid struct {
		name  string
		body  map[string]any
		field string
	}
	creates := []invalid{
		{"blank name", nbBody("   ", 10000, nbMonth(), food), "name"},
		{"101-character name", nbBody(strings.Repeat("é", 101), 10000, nbMonth(), food), "name"},
		{"zero amount", nbBody("X", 0, nbMonth(), food), "amount.amountCents"},
		{"no categories", nbBody("X", 10000, nbMonth(), []string{}...), "categoryIds"},
		{"unknown period", nbBody("X", 10000, map[string]any{"period": "day"}, food), "period"},
		{"weeks without intervalWeeks", nbBody("X", 10000, map[string]any{"period": "weeks", "startWeek": "2026-12-07"}, food), "intervalWeeks"},
		{"weeks without startWeek", nbBody("X", 10000, map[string]any{"period": "weeks", "intervalWeeks": 2}, food), "startWeek"},
		{"intervalWeeks 0", nbBody("X", 10000, nbWeeks(0, "2026-12-07"), food), "intervalWeeks"},
		{"intervalWeeks 53", nbBody("X", 10000, nbWeeks(53, "2026-12-07"), food), "intervalWeeks"},
		{"Tuesday startWeek", nbBody("X", 10000, nbWeeks(2, "2026-12-08"), food), "startWeek"},
		{"month with intervalWeeks", nbBody("X", 10000, map[string]any{"period": "month", "intervalWeeks": 2}, food), "intervalWeeks"},
		{"year with startWeek", nbBody("X", 10000, map[string]any{"period": "year", "startWeek": "2026-12-07"}, food), "startWeek"},
	}
	patches := []invalid{
		{"blank name", map[string]any{"name": " "}, "name"},
		{"zero amount", map[string]any{"amount": eur(0)}, "amount.amountCents"},
		{"no categories", map[string]any{"categoryIds": []string{}}, "categoryIds"},
		{"weeks without startWeek", map[string]any{"period": "weeks", "intervalWeeks": 2}, "startWeek"},
		{"month with startWeek", map[string]any{"period": "month", "startWeek": "2026-12-07"}, "startWeek"},
		{"intervalWeeks without period", map[string]any{"intervalWeeks": 3}, "intervalWeeks"},
		{"startWeek without period", map[string]any{"startWeek": "2026-12-14"}, "startWeek"},
		{"empty", map[string]any{}, "body"},
	}
	for name, id := range badCategories {
		creates = append(creates, invalid{name + " category", nbBody("X", 10000, nbMonth(), food, id), "categoryIds"})
		patches = append(patches, invalid{name + " category", map[string]any{"categoryIds": []string{food, id}}, "categoryIds"})
	}

	for _, tc := range creates {
		t.Run("create "+tc.name, func(t *testing.T) {
			wantProblemField(t, e.a("POST", "/named-budgets", tc.body), 400, tc.field)
		})
	}
	if left := e.nbList("?includeArchived=true"); len(left) != 0 {
		t.Fatalf("rejected creates left budgets behind: %+v", left)
	}

	b := e.nbCreate(strings.Repeat("é", 100), 1, nbWeeks(52, "2026-12-07"), food)
	for _, tc := range patches {
		t.Run("patch "+tc.name, func(t *testing.T) {
			wantProblemField(t, e.a("PATCH", "/named-budgets/"+b.ID, tc.body), 400, tc.field)
		})
	}
	after := e.nbGet(b.ID, "")
	if after.Name != b.Name || after.Amount != b.Amount || *after.IntervalWeeks != 52 || !after.UpdatedAt.Equal(b.UpdatedAt) {
		t.Fatalf("rejected patches changed the budget: %+v, was %+v", after, b)
	}
	nbWantCategories(t, after, food)

	wantProblemField(t, e.a("GET", "/named-budgets/"+b.ID+"?date=9999-12-31", nil), 400, "date")
	wantProblemField(t, e.a("GET", "/named-budgets?date=9999-12-31", nil), 400, "date")
}

func TestNamedBudgetNames(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	food := e.categoryNamed("Food").ID
	first := e.nbCreate("Groceries", 10000, nbMonth(), food)
	other := e.nbCreate("Hobbies", 10000, nbMonth(), food)

	wantProblem(t, e.a("POST", "/named-budgets", nbBody("groceries", 10000, nbMonth(), food)), 409)
	wantProblem(t, e.a("PATCH", "/named-budgets/"+other.ID, map[string]any{"name": "GROCERIES"}), 409)
	if got := e.nbPatch(first.ID, map[string]any{"name": "GROCERIES"}); got.Name != "GROCERIES" {
		t.Fatalf("name = %s, want GROCERIES", got.Name)
	}

	e.nbPatch(first.ID, map[string]any{"archived": true})
	second := e.nbCreate("groceries", 10000, nbMonth(), food)
	wantProblem(t, e.a("PATCH", "/named-budgets/"+first.ID, map[string]any{"archived": false}), 409)
	if e.nbGet(first.ID, "").ArchivedAt == nil {
		t.Fatal("a failed restore must leave the budget archived")
	}

	e.nbPatch(second.ID, map[string]any{"name": "Food shop"})
	if got := e.nbPatch(first.ID, map[string]any{"archived": false}); got.ArchivedAt != nil {
		t.Fatalf("archivedAt = %v after restoring", got.ArchivedAt)
	}
	wantStatus(t, e.b("POST", "/named-budgets",
		nbBody("Groceries", 10000, nbMonth(), e.categoryID(e.userB, "expense").String())), 201)
}

func TestNamedBudgetArchivedCategoryStays(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	hobby := e.createCategory("Painting", "expense").ID
	e.budExpense(bank.ID, hobby, "2026-12-10", 1500)
	b := e.nbCreate("Hobbies", 10000, nbMonth(), hobby)
	e.txArchiveCategory(hobby)

	budWantMoney(t, "spent", e.nbGet(b.ID, "").Spent, 1500)
	got := e.nbPatch(b.ID, map[string]any{"name": "Old hobbies", "categoryIds": []string{hobby}})
	if got.Name != "Old hobbies" {
		t.Fatalf("name = %s, want Old hobbies", got.Name)
	}
	nbWantCategories(t, got, hobby)
	budWantMoney(t, "spent after patch", got.Spent, 1500)
}

func TestNamedBudgetUpdate(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food, tcgs, trips := e.categoryNamed("Food").ID, e.categoryNamed("TCGs").ID, e.categoryNamed("Trips").ID
	e.budExpense(bank.ID, food, "2026-12-10", 1000)
	e.budExpense(bank.ID, tcgs, "2026-12-10", 200)
	e.budExpense(bank.ID, trips, "2026-11-10", 30)
	b := e.nbCreate("Fun", 10000, nbWeeks(2, "2026-12-07"), food, tcgs)
	budWantMoney(t, "spent", b.Spent, 1200)

	got := e.nbPatch(b.ID, map[string]any{"categoryIds": []string{tcgs, trips}})
	nbWantCategories(t, got, tcgs, trips)
	budWantMoney(t, "spent after replacing categories", got.Spent, 200)
	if got.Name != "Fun" || got.Amount != eur(10000) || got.Period != "weeks" || got.IntervalWeeks == nil || *got.IntervalWeeks != 2 {
		t.Fatalf("fields left out of the patch changed: %+v", got)
	}

	got = e.nbPatch(b.ID, map[string]any{"period": "month"})
	if got.Period != "month" || got.IntervalWeeks != nil || got.StartWeek != nil {
		t.Fatalf("month budget keeps weeks fields: %+v", got)
	}
	nbWantPeriod(t, got, "2026-12-01", "2026-12-31")

	e.nbPatch(b.ID, map[string]any{"amount": eur(300)})
	past := e.nbGet(b.ID, "?date=2026-11-30")
	nbWantPeriod(t, past, "2026-11-01", "2026-11-30")
	budWantMoney(t, "past amount", past.Amount, 300)
	budWantMoney(t, "past remaining", past.Remaining, 270)
	budWantPercent(t, "past", past.Percent, 10)

	got = e.nbPatch(b.ID, map[string]any{"period": "year"})
	nbWantPeriod(t, got, "2026-01-01", "2026-12-31")
	budWantMoney(t, "spent in the year", got.Spent, 230)

	got = e.nbPatch(b.ID, nbWeeks(4, "2026-12-14"))
	if got.IntervalWeeks == nil || *got.IntervalWeeks != 4 || got.StartWeek == nil || *got.StartWeek != "2026-12-14" {
		t.Fatalf("weeks fields = %+v", got)
	}
	nbWantPeriod(t, got, "2026-12-14", "2027-01-10")
}

func TestNamedBudgetArchiveAndDelete(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	food := e.categoryNamed("Food").ID
	tx := e.budExpense(bank.ID, food, "2026-12-10", 1500)
	keep := e.nbCreate("Groceries", 10000, nbMonth(), food)
	gone := e.nbCreate("Eating out", 10000, nbMonth(), food)

	if got := e.nbPatch(gone.ID, map[string]any{"archived": true}); got.ArchivedAt == nil {
		t.Fatal("archivedAt missing after archiving")
	}
	if active := e.nbList(""); len(active) != 1 || active[0].ID != keep.ID {
		t.Fatalf("active budgets = %+v, want only %s", active, keep.ID)
	}
	if all := e.nbList("?includeArchived=true"); len(all) != 2 {
		t.Fatalf("all budgets = %+v, want 2", all)
	}

	wantStatus(t, e.a("DELETE", "/named-budgets/"+gone.ID, nil), 204)
	wantProblem(t, e.a("GET", "/named-budgets/"+gone.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/named-budgets/"+gone.ID, nil), 404)
	if all := e.nbList("?includeArchived=true"); len(all) != 1 || all[0].ID != keep.ID {
		t.Fatalf("budgets after delete = %+v, want only %s", all, keep.ID)
	}
	if got := e.txGet(tx.ID); got.Amount != eur(1500) {
		t.Fatalf("transaction changed: %+v", got)
	}
}

func TestNamedBudgetListOrderWhenCreatedTogether(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	food := e.categoryNamed("Food").ID
	for _, name := range []string{"holidays", "Books", "games", "Dining", "apples", "Fuel", "clothes", "Energy"} {
		e.nbCreate(name, 1000, nbMonth(), food)
	}
	e.exec(`UPDATE named_budgets SET created_at = '2026-12-01T12:00:00Z'`)

	var got []string
	for _, b := range e.nbList("") {
		got = append(got, b.Name)
	}
	want := []string{"apples", "Books", "clothes", "Dining", "Energy", "Fuel", "games", "holidays"}
	if !slices.Equal(got, want) {
		t.Fatalf("list order = %v, want %v", got, want)
	}
}

func TestNamedBudgetIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	b := e.nbCreate("Groceries", 10000, nbMonth(), e.categoryNamed("Food").ID)

	wantProblem(t, e.b("GET", "/named-budgets/"+b.ID, nil), 404)
	wantProblem(t, e.b("PATCH", "/named-budgets/"+b.ID, map[string]any{"name": "Mine"}), 404)
	wantProblem(t, e.b("DELETE", "/named-budgets/"+b.ID, nil), 404)
	if items := decodeInto[nbList](t, e.b("GET", "/named-budgets?includeArchived=true", nil), 200).Items; len(items) != 0 {
		t.Fatalf("user B sees %+v", items)
	}
	if got := e.nbGet(b.ID, ""); got.Name != "Groceries" {
		t.Fatalf("name = %s, want Groceries", got.Name)
	}
}

func TestNamedBudgetLeavesMonthlyBudgetAlone(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", cents(100000))
	food := e.categoryNamed("Food").ID
	e.budSet("2026-12", 50000)
	e.budExpense(bank.ID, food, "2026-12-10", 1500)

	paths := []string{"/budgets/2026-12", "/summary/month/2026-12", "/dashboard"}
	read := func(path string) []byte {
		r := e.a(http.MethodGet, path, nil)
		wantStatus(t, r, 200)
		return r.body
	}
	before := map[string][]byte{}
	for _, p := range paths {
		before[p] = read(p)
	}
	e.nbCreate("Groceries", 1000, nbMonth(), food)
	for _, p := range paths {
		if after := read(p); !bytes.Equal(before[p], after) {
			t.Errorf("%s changed:\nbefore %s\nafter  %s", p, before[p], after)
		}
	}
}

func TestNamedBudgetGoesWithItsUser(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	e.nbCreate("Groceries", 1000, nbMonth(), e.categoryNamed("Food").ID)
	e.exec(`DELETE FROM users WHERE id = $1`, e.userA)
}
