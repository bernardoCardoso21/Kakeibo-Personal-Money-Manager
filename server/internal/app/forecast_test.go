package app_test

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

type fcItem struct {
	Date       string   `json:"date"`
	Type       string   `json:"type"`
	Amount     srcMoney `json:"amount"`
	SourceID   string   `json:"sourceId"`
	CategoryID string   `json:"categoryId"`
	Note       *string  `json:"note"`
	RuleID     *string  `json:"ruleId"`
}

type fcMonth struct {
	Month            string   `json:"month"`
	CommittedIncome  srcMoney `json:"committedIncome"`
	CommittedExpense srcMoney `json:"committedExpense"`
	ProjectedIncome  srcMoney `json:"projectedIncome"`
	ProjectedExpense srcMoney `json:"projectedExpense"`
	Balance          srcMoney `json:"balance"`
	CommittedBalance srcMoney `json:"committedBalance"`
	Items            []fcItem `json:"items"`
}

type fcForecast struct {
	Today          string    `json:"today"`
	OpeningBalance srcMoney  `json:"openingBalance"`
	AveragedMonths int       `json:"averagedMonths"`
	AverageIncome  *srcMoney `json:"averageIncome"`
	AverageExpense *srcMoney `json:"averageExpense"`
	Months         []fcMonth `json:"months"`
}

func (e *srcEnv) forecast(query string) fcForecast {
	e.t.Helper()
	return decodeInto[fcForecast](e.t, e.a("GET", "/forecast"+query, nil), 200)
}

// String is "month ci/ce pi/pe balance committed", one compact line per month.
func (m fcMonth) String() string {
	return fmt.Sprintf("%s %d/%d %d/%d %d %d", m.Month,
		m.CommittedIncome.AmountCents, m.CommittedExpense.AmountCents,
		m.ProjectedIncome.AmountCents, m.ProjectedExpense.AmountCents,
		m.Balance.AmountCents, m.CommittedBalance.AmountCents)
}

func fcWant(t *testing.T, f fcForecast, want ...string) {
	t.Helper()
	got := make([]string, len(f.Months))
	for i, m := range f.Months {
		got[i] = m.String()
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("months =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func fcDates(f fcForecast) string {
	var out []string
	for _, m := range f.Months {
		for _, it := range m.Items {
			out = append(out, it.Date)
		}
	}
	return strings.Join(out, " ")
}

func TestForecastDefaultsAndBounds(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	e.create("Bank", "bank", cents(5000))
	f := e.forecast("")
	if f.Today != "2026-12-14" || f.OpeningBalance.AmountCents != 5000 || f.AveragedMonths != 0 ||
		f.AverageIncome != nil || f.AverageExpense != nil {
		t.Errorf("forecast = %+v", f)
	}
	if len(f.Months) != 7 || f.Months[0].Month != "2026-12" || f.Months[6].Month != "2027-06" {
		t.Fatalf("months = %v", f.Months)
	}
	for _, m := range f.Months {
		if m.Items == nil || m.Balance.AmountCents != 5000 {
			t.Errorf("month = %+v, want an empty items array and a flat balance", m)
		}
	}
	for q, n := range map[string]int{"?months=1": 2, "?months=12": 13} {
		if got := len(e.forecast(q).Months); got != n {
			t.Errorf("%s: %d months, want %d", q, got, n)
		}
	}
	for _, q := range []string{"?months=0", "?months=13", "?months=-1", "?months=x"} {
		wantProblem(t, e.a("GET", "/forecast"+q, nil), 400)
	}
	wantProblem(t, e.req("", "GET", "/forecast", nil), 401)
}

func TestForecastCommittedRules(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	bank := e.bank()
	rent := e.recCreate(recWith(recMonthly(bank.ID, e.expenseCat(), 31, "2026-12-15"), "amount", eur(1000), "endDate", "2027-02-28"))
	e.recCreate(recWith(recMonthly(bank.ID, e.incomeCat(), 25, "2026-12-15"),
		"type", "income", "incomeKind", "regular", "amount", eur(5000), "note", nil))
	paused := e.recCreate(recMonthly(bank.ID, e.expenseCat(), 20, "2026-12-15"))
	e.recPause(paused.ID)

	f := e.forecast("?months=3")
	fcWant(t, f,
		"2026-12 5000/1000 0/0 104000 104000",
		"2027-01 5000/1000 0/0 108000 108000",
		"2027-02 5000/1000 0/0 112000 112000",
		"2027-03 5000/0 0/0 117000 117000",
	)
	if got, want := fcDates(f), "2026-12-25 2026-12-31 2027-01-25 2027-01-31 2027-02-25 2027-02-28 2027-03-25"; got != want {
		t.Errorf("dates = %s, want %s", got, want)
	}
	salary, first := f.Months[0].Items[0], f.Months[0].Items[1]
	if first.RuleID == nil || *first.RuleID != rent.ID || first.Type != "expense" || first.Amount.AmountCents != 1000 ||
		first.SourceID != bank.ID || first.CategoryID != e.expenseCat() || first.Note == nil || *first.Note != "Netflix" {
		t.Errorf("rent item = %+v", first)
	}
	if salary.Type != "income" || salary.Note != nil {
		t.Errorf("salary item = %+v", salary)
	}
}

func TestForecastPostedOccurrenceCountsOnce(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 14, "2026-12-14"))
	f := e.forecast("?months=1")
	fcWant(t, f, "2026-12 0/0 0/0 98601 98601", "2027-01 0/1399 0/0 97202 97202")
}

func TestForecastOverdueOccurrenceCountsInTheCurrentMonth(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 28, "2026-12-28"))
	e.goTo("2027-01-05")
	f := e.forecast("?months=1")
	fcWant(t, f, "2027-01 0/2798 0/0 97202 97202", "2027-02 0/1399 0/0 95803 95803")
	if got := fcDates(f); got != "2026-12-28 2027-01-28 2027-02-28" {
		t.Errorf("dates = %s", got)
	}
}

func TestForecastHeldRulesDontCount(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	bank, old := e.bank(), e.create("Old", "bank", cents(700))
	cat := e.createCategory("Gym", "expense").ID
	e.recCreate(recMonthly(old.ID, e.expenseCat(), 20, "2026-12-15"))
	e.recCreate(recMonthly(bank.ID, cat, 20, "2026-12-15"))
	e.txArchiveSource(old.ID)
	e.txArchiveCategory(cat)
	fcWant(t, e.forecast("?months=1"), "2026-12 0/0 0/0 100000 100000", "2027-01 0/0 0/0 100000 100000")
}

func TestForecastFutureEntries(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, cash, old := e.create("Bank", "bank", cents(10000)), e.create("Cash", "cash", nil), e.create("Old", "bank", cents(900))
	food := e.categoryNamed("Food").ID
	e.budExpense(bank.ID, food, "2026-12-14", 100)
	e.budExpense(bank.ID, food, "2026-12-15", 200)
	e.budIncome(cash.ID, "2027-01-31", 3000, "extra", nil)
	e.budExpense(bank.ID, food, "2027-02-01", 5000)
	e.budExpense(old.ID, food, "2027-01-10", 50)
	e.txArchiveSource(old.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id)
	        VALUES ($1, 'transfer', 400, '2026-12-20', $2, $3)`, e.userA, bank.ID, cash.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id)
	        VALUES ($1, 'adjustment', 77, 'increase', '2026-12-21', $2)`, e.userA, bank.ID)

	f := e.forecast("?months=1")
	if f.OpeningBalance.AmountCents != 9900 {
		t.Errorf("opening balance = %d, want 9900", f.OpeningBalance.AmountCents)
	}
	fcWant(t, f, "2026-12 0/200 0/0 9700 9700", "2027-01 3000/0 0/0 12700 12700")
	if got := fcDates(f); got != "2026-12-15 2027-01-31" {
		t.Errorf("dates = %s", got)
	}
	if it := f.Months[0].Items[0]; it.RuleID != nil || it.SourceID != bank.ID || it.CategoryID != food {
		t.Errorf("item = %+v", it)
	}
}

func TestForecastProjection(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, old := e.create("Bank", "bank", cents(100000)), e.create("Old", "bank", nil)
	food := e.categoryNamed("Food").ID
	e.budExpense(bank.ID, food, "2026-08-31", 90000)
	e.budExpense(bank.ID, food, "2026-09-01", 3000)
	e.budExpense(old.ID, food, "2026-10-15", 3000)
	e.budExpense(bank.ID, food, "2026-11-30", 3000)
	e.budIncome(bank.ID, "2026-10-05", 6000, "extra", nil)
	e.txArchiveSource(old.ID)
	e.budExpense(bank.ID, food, "2026-12-03", 1000)
	e.budExpense(bank.ID, food, "2026-12-30", 500)
	e.budExpense(bank.ID, food, "2027-01-10", 8000)

	f := e.forecast("?months=2")
	if f.AveragedMonths != 3 || f.AverageIncome == nil || f.AverageIncome.AmountCents != 2000 ||
		f.AverageExpense == nil || f.AverageExpense.AmountCents != 3000 {
		t.Fatalf("averages = %+v", f)
	}
	fcWant(t, f,
		"2026-12 0/500 2000/1500 9000 8500",
		"2027-01 0/8000 2000/0 3000 500",
		"2027-02 0/0 2000/3000 2000 500",
	)
}

func TestForecastProjectionIgnoresTransfersAndAdjustments(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, cash := e.create("Bank", "bank", cents(10000)), e.create("Cash", "cash", nil)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id)
	        VALUES ($1, 'transfer', 400, '2026-09-01', $2, $3)`, e.userA, bank.ID, cash.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id)
	        VALUES ($1, 'adjustment', 77, 'decrease', '2026-09-01', $2)`, e.userA, bank.ID)
	if f := e.forecast(""); f.AveragedMonths != 0 || f.OpeningBalance.AmountCents != 9923 {
		t.Errorf("only transfers and adjustments: %+v", f)
	}
	e.budExpense(bank.ID, e.txCat("expense"), "2026-11-01", 500)
	f := e.forecast("")
	if f.AveragedMonths != 1 || f.AverageIncome.AmountCents != 0 || f.AverageExpense.AmountCents != 500 {
		t.Errorf("with one expense: %+v", f)
	}
}

func TestForecastSkipsAPartialFirstMonth(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	bank, food := e.create("Bank", "bank", nil), e.categoryNamed("Food").ID
	e.budExpense(bank.ID, food, "2026-11-10", 3000)
	if f := e.forecast(""); f.AveragedMonths != 0 || f.AverageExpense != nil {
		t.Errorf("started mid-November: %+v", f)
	}
	e.budExpense(bank.ID, food, "2026-11-01", 1000)
	if f := e.forecast(""); f.AveragedMonths != 1 || f.AverageExpense == nil || f.AverageExpense.AmountCents != 4000 {
		t.Errorf("started on 1 November: %+v", f)
	}
}

func TestForecastProjectionLeavesOutRules(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	bank := e.bank()
	rule := e.recCreate(recMonthly(bank.ID, e.expenseCat(), 10, "2026-01-10"))
	if n := len(e.ruleTxs(rule.ID)); n != 12 {
		t.Fatalf("backfilled %d occurrences, want 12", n)
	}
	if f := e.forecast(""); f.AveragedMonths != 0 {
		t.Errorf("only rule history: averaged %d months, want 0", f.AveragedMonths)
	}
	e.budExpense(bank.ID, e.expenseCat(), "2026-10-01", 1000)
	wantStatus(t, e.a("DELETE", "/recurring/"+rule.ID, nil), 204)
	if f := e.forecast(""); f.AveragedMonths != 2 || f.AverageExpense == nil || f.AverageExpense.AmountCents != 500 {
		t.Errorf("after deleting the rule: %+v", f)
	}
}

func TestForecastTodayUsesAppTimezone(t *testing.T) {
	t.Parallel()
	lisbon, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	e := newBudEnv(t, time.Date(2026, 7, 31, 23, 30, 0, 0, time.UTC), lisbon, nil)
	bank := e.create("Bank", "bank", cents(1000))
	e.budExpense(bank.ID, e.txCat("expense"), "2026-08-01", 100)
	f := e.forecast("?months=1")
	if f.Today != "2026-08-01" || f.OpeningBalance.AmountCents != 900 || f.Months[0].Month != "2026-08" {
		t.Errorf("forecast = %+v", f)
	}
}

func TestForecastUserIsolation(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	bank := e.bank()
	e.recCreate(recMonthly(bank.ID, e.expenseCat(), 20, "2026-12-15"))
	e.budExpense(bank.ID, e.expenseCat(), "2026-11-01", 1000)
	e.budExpense(bank.ID, e.expenseCat(), "2026-12-20", 1000)
	f := decodeInto[fcForecast](t, e.b("GET", "/forecast?months=1", nil), 200)
	fcWant(t, f, "2026-12 0/0 0/0 0 0", "2027-01 0/0 0/0 0 0")
	if f.AveragedMonths != 0 || f.OpeningBalance.AmountCents != 0 || fcDates(f) != "" {
		t.Errorf("user B sees %+v", f)
	}
}

func TestForecastTotalsTooLargeFailInsteadOfWrapping(t *testing.T) {
	t.Parallel()
	for _, date := range []string{"2026-11-01", "2026-12-20"} {
		e := newBudEnvDefault(t)
		bank, cat := e.create("Bank", "bank", nil), e.txCat("expense")
		// Inserted directly: the API caps single amounts.
		e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
		        VALUES ($1, 'expense', 5000000000000000000, $2, $3, $4)`, e.userA, date, bank.ID, cat)
		wantProblem(t, e.a("GET", "/forecast", nil), 500)
	}
}
