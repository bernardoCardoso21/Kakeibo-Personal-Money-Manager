package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

type budCall struct {
	User  uuid.UUID
	Month string
	Today string
}

type budExpected struct {
	mu     sync.Mutex
	amount int64
	byUser map[uuid.UUID]int64
	calls  []budCall
}

func (f *budExpected) ExpectedIncome(_ context.Context, _ *db.Queries, userID uuid.UUID, m budget.Month, today time.Time) (int64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, budCall{User: userID, Month: m.String(), Today: today.Format("2006-01-02")})
	if v, ok := f.byUser[userID]; ok {
		return v, nil
	}
	return f.amount, nil
}

func (f *budExpected) lastCall(t *testing.T) budCall {
	t.Helper()
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.calls) == 0 {
		t.Fatal("ExpectedIncome hook was never called")
	}
	return f.calls[len(f.calls)-1]
}

func newBudEnv(t *testing.T, start time.Time, loc *time.Location, exp *budExpected) *srcEnv {
	t.Helper()
	pool := testdb.New(t)
	clock := &fakeClock{t: start}
	opts := app.Options{JWTSecret: []byte(authSecret), Now: clock.Now, LoginLimit: 1000}
	if loc != nil {
		opts.Location = loc
	}
	if exp != nil {
		opts.ExpectedIncome = exp
	}
	h, err := app.New(pool, opts)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)

	hash, err := auth.HashPassword(srcPassword)
	if err != nil {
		t.Fatal(err)
	}
	q := db.New(pool)
	ua, err := q.CreateUser(context.Background(), db.CreateUserParams{Email: srcEmailA, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	ub, err := q.CreateUser(context.Background(), db.CreateUserParams{Email: srcEmailB, PasswordHash: hash})
	if err != nil {
		t.Fatal(err)
	}
	e := &srcEnv{t: t, pool: pool, srv: srv, clock: clock, userA: ua.ID, userB: ub.ID, client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	e.tokA = e.loginAs(srcEmailA)
	e.tokB = e.loginAs(srcEmailB)
	return e
}

func newBudEnvDefault(t *testing.T) *srcEnv {
	return newBudEnv(t, time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), nil, nil)
}

type budMonth struct {
	Month         string   `json:"month"`
	Base          srcMoney `json:"base"`
	BaseSource    string   `json:"baseSource"`
	InheritedFrom *string  `json:"inheritedFrom"`
	Extra         srcMoney `json:"extra"`
	Effective     srcMoney `json:"effective"`
}

type budPeriod struct {
	Kind  string `json:"kind"`
	Key   string `json:"key"`
	Start string `json:"start"`
	End   string `json:"end"`
}

type budCatAmount struct {
	CategoryID string   `json:"categoryId"`
	Name       string   `json:"name"`
	Color      string   `json:"color"`
	Icon       string   `json:"icon"`
	Amount     srcMoney `json:"amount"`
	Percent    float64  `json:"percent"`
}

type budDay struct {
	Date    string   `json:"date"`
	Income  srcMoney `json:"income"`
	Expense srcMoney `json:"expense"`
	Budget  srcMoney `json:"budget"`
}

type budSummary struct {
	Period     budPeriod      `json:"period"`
	Income     srcMoney       `json:"income"`
	Expense    srcMoney       `json:"expense"`
	Net        srcMoney       `json:"net"`
	Budget     srcMoney       `json:"budget"`
	Spent      srcMoney       `json:"spent"`
	Remaining  srcMoney       `json:"remaining"`
	Percent    float64        `json:"percent"`
	Status     string         `json:"status"`
	ByCategory []budCatAmount `json:"byCategory"`
	ByDay      []budDay       `json:"byDay"`
}

type budIncomeBar struct {
	Month     string   `json:"month"`
	Received  srcMoney `json:"received"`
	Expected  srcMoney `json:"expected"`
	Capacity  srcMoney `json:"capacity"`
	Spent     srcMoney `json:"spent"`
	Remaining srcMoney `json:"remaining"`
	Percent   float64  `json:"percent"`
	Status    string   `json:"status"`
}

type budMonthStatus struct {
	Effective srcMoney `json:"effective"`
	Spent     srcMoney `json:"spent"`
	Remaining srcMoney `json:"remaining"`
	Percent   float64  `json:"percent"`
	Status    string   `json:"status"`
}

type budDashboard struct {
	Today             string            `json:"today"`
	IncomeBar         budIncomeBar      `json:"incomeBar"`
	SafeToSpendToday  srcMoney          `json:"safeToSpendToday"`
	NetWorth          srcMoney          `json:"netWorth"`
	AllocatedToGoals  srcMoney          `json:"allocatedToGoals"`
	FreeMoney         srcMoney          `json:"freeMoney"`
	MonthBudget       budMonthStatus    `json:"monthBudget"`
	UpcomingRecurring []json.RawMessage `json:"upcomingRecurring"`
}

func (e *srcEnv) budPut(user, month string, cents int64) reply {
	e.t.Helper()
	body := map[string]any{"amount": eur(cents)}
	if user == "b" {
		return e.b("PUT", "/budgets/"+month, body)
	}
	return e.a("PUT", "/budgets/"+month, body)
}

func (e *srcEnv) budSet(month string, cents int64) budMonth {
	e.t.Helper()
	return decodeInto[budMonth](e.t, e.budPut("a", month, cents), 200)
}

func (e *srcEnv) budGet(month string) budMonth {
	e.t.Helper()
	return decodeInto[budMonth](e.t, e.a("GET", "/budgets/"+month, nil), 200)
}

func (e *srcEnv) budMonthSummary(month string) budSummary {
	e.t.Helper()
	return decodeInto[budSummary](e.t, e.a("GET", "/summary/month/"+month, nil), 200)
}

func (e *srcEnv) budWeekSummary(week string) budSummary {
	e.t.Helper()
	return decodeInto[budSummary](e.t, e.a("GET", "/summary/week/"+week, nil), 200)
}

func (e *srcEnv) budDaySummary(date string) budSummary {
	e.t.Helper()
	return decodeInto[budSummary](e.t, e.a("GET", "/summary/day/"+date, nil), 200)
}

func (e *srcEnv) budDashboard() budDashboard {
	e.t.Helper()
	return decodeInto[budDashboard](e.t, e.a("GET", "/dashboard", nil), 200)
}

func (e *srcEnv) budExpense(sourceID, categoryID, date string, c int64) txTransaction {
	e.t.Helper()
	body := txExpenseBody(sourceID, categoryID, c)
	body["date"] = date
	return e.txCreate(body)
}

func (e *srcEnv) budIncome(sourceID, date string, c int64, kind string, addsToBudget *bool) txTransaction {
	e.t.Helper()
	body := txIncomeBody(sourceID, e.txCat("income"), c, kind)
	body["date"] = date
	if addsToBudget != nil {
		body["addsToBudget"] = *addsToBudget
	}
	return e.txCreate(body)
}

func budBool(b bool) *bool { return &b }

func budWantMoney(t *testing.T, label string, got srcMoney, want int64) {
	t.Helper()
	if got != eur(want) {
		t.Fatalf("%s = %+v, want %d EUR cents", label, got, want)
	}
}

func budWantPercent(t *testing.T, label string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 0.01 {
		t.Fatalf("%s percent = %v, want %v", label, got, want)
	}
}

func budSumBudgets(days []budDay) int64 {
	var s int64
	for _, d := range days {
		s += d.Budget.AmountCents
	}
	return s
}

func TestBudgetsGetWithNothingSet(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	r := e.a("GET", "/budgets/2026-12", nil)
	wantStatus(t, r, 200)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &raw); err != nil {
		t.Fatal(err)
	}
	if _, ok := raw["inheritedFrom"]; ok && string(raw["inheritedFrom"]) != "null" {
		t.Fatalf("inheritedFrom must be absent when baseSource is none: %s", r.body)
	}
	var mb budMonth
	if err := json.Unmarshal(r.body, &mb); err != nil {
		t.Fatal(err)
	}
	if mb.Month != "2026-12" || mb.BaseSource != "none" {
		t.Fatalf("unexpected budget: %+v", mb)
	}
	budWantMoney(t, "base", mb.Base, 0)
	budWantMoney(t, "extra", mb.Extra, 0)
	budWantMoney(t, "effective", mb.Effective, 0)
}

func TestBudgetsPutThenGetAndOverwrite(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)

	put := e.budSet("2026-12", 150000)
	if put.Month != "2026-12" || put.BaseSource != "set" || put.InheritedFrom != nil {
		t.Fatalf("unexpected PUT result: %+v", put)
	}
	budWantMoney(t, "put base", put.Base, 150000)
	budWantMoney(t, "put effective", put.Effective, 150000)
	budWantMoney(t, "put extra", put.Extra, 0)

	got := e.budGet("2026-12")
	if got != put {
		t.Fatalf("GET %+v != PUT %+v", got, put)
	}

	over := e.budSet("2026-12", 160000)
	budWantMoney(t, "overwritten base", over.Base, 160000)
	if g := e.budGet("2026-12"); g.Base.AmountCents != 160000 || g.BaseSource != "set" {
		t.Fatalf("overwrite not persisted: %+v", g)
	}
}

func TestBudgetsInheritance(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	e.budSet("2026-10", 100000)

	dec := e.budGet("2026-12")
	if dec.BaseSource != "inherited" || dec.InheritedFrom == nil || *dec.InheritedFrom != "2026-10" {
		t.Fatalf("Dec = %+v", dec)
	}
	budWantMoney(t, "inherited base", dec.Base, 100000)
	budWantMoney(t, "inherited effective", dec.Effective, 100000)

	sep := e.budGet("2026-09")
	if sep.BaseSource != "none" || sep.InheritedFrom != nil || sep.Base.AmountCents != 0 {
		t.Fatalf("earlier month must not inherit from a later one: %+v", sep)
	}

	if oct := e.budGet("2026-10"); oct.BaseSource != "set" || oct.InheritedFrom != nil {
		t.Fatalf("Oct = %+v", oct)
	}

	e.budSet("2026-11", 120000)
	dec = e.budGet("2026-12")
	if dec.InheritedFrom == nil || *dec.InheritedFrom != "2026-11" || dec.Base.AmountCents != 120000 {
		t.Fatalf("Dec should now inherit from Nov: %+v", dec)
	}

	feb := e.budGet("2027-02")
	if feb.BaseSource != "inherited" || feb.InheritedFrom == nil || *feb.InheritedFrom != "2026-11" || feb.Base.AmountCents != 120000 {
		t.Fatalf("Feb 2027 = %+v", feb)
	}

	e.budSet("2026-12", 90000)
	if jan := e.budGet("2027-01"); jan.InheritedFrom == nil || *jan.InheritedFrom != "2026-12" || jan.Base.AmountCents != 90000 {
		t.Fatalf("Jan 2027 = %+v", jan)
	}
}

func TestBudgetsPutZeroIsARealValue(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	e.budSet("2026-10", 100000)

	z := e.budSet("2026-11", 0)
	if z.BaseSource != "set" || z.InheritedFrom != nil {
		t.Fatalf("zero PUT = %+v", z)
	}
	budWantMoney(t, "zero base", z.Base, 0)

	dec := e.budGet("2026-12")
	if dec.BaseSource != "inherited" || dec.InheritedFrom == nil || *dec.InheritedFrom != "2026-11" {
		t.Fatalf("Dec = %+v", dec)
	}
	budWantMoney(t, "Dec inherited zero", dec.Base, 0)
}

func TestBudgetsPutValidation(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	cases := map[string]any{
		"negative amount":  map[string]any{"amount": eur(-1)},
		"non-EUR currency": map[string]any{"amount": srcMoney{AmountCents: 100, Currency: "USD"}},
		"missing amount":   map[string]any{},
		"amount not money": map[string]any{"amount": "100"},
		"invalid json":     `{"amount":`,
		"empty body":       ``,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("PUT", "/budgets/2026-12", body), 400)
		})
	}
	if g := e.budGet("2026-12"); g.BaseSource != "none" {
		t.Fatalf("invalid PUTs stored a budget: %+v", g)
	}
}

func TestBudgetsInvalidPeriodsAre400(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	for _, m := range []string{"2026-13", "2026-00", "2026-1", "abc", "202612", "2026-12-01"} {
		t.Run("month "+m, func(t *testing.T) {
			wantProblem(t, e.a("GET", "/budgets/"+m, nil), 400)
			wantProblem(t, e.budPut("a", m, 1000), 400)
			wantProblem(t, e.a("GET", "/summary/month/"+m, nil), 400)
		})
	}
	for _, w := range []string{"2025-W53", "2026-W54", "2026-W00", "2026-W1", "abc", "2026W10"} {
		t.Run("week "+w, func(t *testing.T) {
			wantProblem(t, e.a("GET", "/summary/week/"+w, nil), 400)
		})
	}
	for _, d := range []string{"2026-02-30", "2026-13-01", "2026-1-1", "abc", "2027-02-29"} {
		t.Run("day "+d, func(t *testing.T) {
			wantProblem(t, e.a("GET", "/summary/day/"+d, nil), 400)
		})
	}
}

func TestBudgetsRequireAuth(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	for _, c := range [][2]string{
		{"GET", "/budgets/2026-12"},
		{"PUT", "/budgets/2026-12"},
		{"GET", "/summary/day/2026-12-01"},
		{"GET", "/summary/week/2026-W53"},
		{"GET", "/summary/month/2026-12"},
		{"GET", "/dashboard"},
	} {
		wantProblem(t, e.req("", c[0], c[1], nil), 401)
	}
}

func TestBudgetsMonthSummaryDailySplitAcceptance(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	e.budSet("2026-12", 150000)

	s := e.budMonthSummary("2026-12")
	if s.Period != (budPeriod{Kind: "month", Key: "2026-12", Start: "2026-12-01", End: "2026-12-31"}) {
		t.Fatalf("period = %+v", s.Period)
	}
	budWantMoney(t, "budget", s.Budget, 150000)
	if len(s.ByDay) != 31 {
		t.Fatalf("byDay length = %d, want 31", len(s.ByDay))
	}
	for i, d := range s.ByDay {
		wantDate := fmt.Sprintf("2026-12-%02d", i+1)
		want := int64(4838)
		if i == 30 {
			want = 4860
		}
		if d.Date != wantDate || d.Budget != eur(want) {
			t.Fatalf("byDay[%d] = %+v, want %s budget %d", i, d, wantDate, want)
		}
	}
	if sum := budSumBudgets(s.ByDay); sum != 150000 {
		t.Fatalf("daily budgets sum = %d, want 150000", sum)
	}
}

func TestBudgetsWeekSummarySpanningMonthsUsesEachMonthsBudget(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")
	e.budSet("2026-12", 150000)
	e.budSet("2027-01", 124000)
	e.budExpense(src.ID, cat, "2026-12-28", 1000)
	e.budExpense(src.ID, cat, "2027-01-02", 2500)
	e.budExpense(src.ID, cat, "2026-12-27", 9999)
	e.budExpense(src.ID, cat, "2027-01-04", 9999)

	s := e.budWeekSummary("2026-W53")
	if s.Period != (budPeriod{Kind: "week", Key: "2026-W53", Start: "2026-12-28", End: "2027-01-03"}) {
		t.Fatalf("period = %+v", s.Period)
	}
	budWantMoney(t, "week budget", s.Budget, 3*4838+4860+3*4000)
	budWantMoney(t, "week spent", s.Spent, 3500)
	budWantMoney(t, "week expense", s.Expense, 3500)
	budWantMoney(t, "week remaining", s.Remaining, 31374-3500)
	if len(s.ByDay) != 7 {
		t.Fatalf("byDay length = %d, want 7", len(s.ByDay))
	}
	wantDates := []string{"2026-12-28", "2026-12-29", "2026-12-30", "2026-12-31", "2027-01-01", "2027-01-02", "2027-01-03"}
	wantBudgets := []int64{4838, 4838, 4838, 4860, 4000, 4000, 4000}
	for i, d := range s.ByDay {
		if d.Date != wantDates[i] || d.Budget != eur(wantBudgets[i]) {
			t.Fatalf("byDay[%d] = %+v, want %s budget %d", i, d, wantDates[i], wantBudgets[i])
		}
	}
	if s.ByDay[0].Expense != eur(1000) || s.ByDay[5].Expense != eur(2500) || s.ByDay[1].Expense != eur(0) {
		t.Fatalf("byDay expenses = %+v", s.ByDay)
	}

	jan := true
	e.budIncome(e.create("Other", "bank", nil).ID, "2027-01-05", 3100, "extra", &jan)
	s = e.budWeekSummary("2026-W53")
	budWantMoney(t, "week budget with Jan extra", s.Budget, 3*4838+4860+3*4100)
}

func TestBudgetsExtraIncomeAddsToBudgetAcceptance(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.budSet("2026-12", 150000)

	e.budIncome(src.ID, "2026-12-10", 50000, "regular", nil)
	e.budIncome(src.ID, "2026-12-11", 7000, "extra", budBool(false))
	e.budIncome(src.ID, "2026-11-30", 9999, "extra", budBool(true))
	g := e.budGet("2026-12")
	budWantMoney(t, "effective before extra", g.Effective, 150000)
	budWantMoney(t, "extra before extra", g.Extra, 0)

	e.budIncome(src.ID, "2026-12-12", 20000, "extra", budBool(true))
	g = e.budGet("2026-12")
	budWantMoney(t, "base", g.Base, 150000)
	budWantMoney(t, "extra", g.Extra, 20000)
	budWantMoney(t, "effective", g.Effective, 170000)
	if g.BaseSource != "set" {
		t.Fatalf("baseSource = %q", g.BaseSource)
	}

	d1 := e.budDaySummary("2026-12-01")
	budWantMoney(t, "day budget Dec 1", d1.Budget, 5483)
	d31 := e.budDaySummary("2026-12-31")
	budWantMoney(t, "day budget Dec 31", d31.Budget, 5483+27)

	m := e.budMonthSummary("2026-12")
	budWantMoney(t, "month budget", m.Budget, 170000)
	if sum := budSumBudgets(m.ByDay); sum != 170000 {
		t.Fatalf("daily budgets sum = %d, want 170000", sum)
	}
	w := e.budWeekSummary("2026-W50")
	budWantMoney(t, "week 50 budget (Dec 7-13)", w.Budget, 7*5483)
}

func TestBudgetsExtraIncomeOnInheritedBase(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", nil)
	e.budSet("2026-10", 100000)
	e.budIncome(src.ID, "2026-12-05", 5000, "extra", budBool(true))
	g := e.budGet("2026-12")
	if g.BaseSource != "inherited" || g.InheritedFrom == nil || *g.InheritedFrom != "2026-10" {
		t.Fatalf("budget = %+v", g)
	}
	budWantMoney(t, "extra", g.Extra, 5000)
	budWantMoney(t, "effective", g.Effective, 105000)
}

func TestBudgetsDaySummary(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.categoryNamed("Food")
	e.budSet("2026-12", 150000)
	e.budExpense(src.ID, cat.ID, "2026-12-10", 3000)
	e.budExpense(src.ID, cat.ID, "2026-12-10", 1000)
	e.budExpense(src.ID, cat.ID, "2026-12-09", 777)
	e.budIncome(src.ID, "2026-12-10", 20000, "regular", nil)

	s := e.budDaySummary("2026-12-10")
	if s.Period != (budPeriod{Kind: "day", Key: "2026-12-10", Start: "2026-12-10", End: "2026-12-10"}) {
		t.Fatalf("period = %+v", s.Period)
	}
	budWantMoney(t, "income", s.Income, 20000)
	budWantMoney(t, "expense", s.Expense, 4000)
	budWantMoney(t, "net", s.Net, 16000)
	budWantMoney(t, "budget", s.Budget, 4838)
	budWantMoney(t, "spent", s.Spent, 4000)
	budWantMoney(t, "remaining", s.Remaining, 838)
	budWantPercent(t, "day", s.Percent, 4000*100/4838.0)
	if s.Status != "warning" {
		t.Fatalf("status = %q, want warning", s.Status)
	}
	if len(s.ByDay) != 1 || s.ByDay[0].Date != "2026-12-10" || s.ByDay[0].Income != eur(20000) ||
		s.ByDay[0].Expense != eur(4000) || s.ByDay[0].Budget != eur(4838) {
		t.Fatalf("byDay = %+v", s.ByDay)
	}
	if len(s.ByCategory) != 1 || s.ByCategory[0].CategoryID != cat.ID || s.ByCategory[0].Amount != eur(4000) {
		t.Fatalf("byCategory = %+v", s.ByCategory)
	}

	empty := e.budDaySummary("2026-12-20")
	budWantMoney(t, "empty spent", empty.Spent, 0)
	if empty.Status != "ok" || empty.ByCategory == nil || len(empty.ByCategory) != 0 {
		t.Fatalf("empty day = %+v", empty)
	}
}

func TestBudgetsMonthSummaryTotals(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")
	e.budSet("2026-12", 150000)
	e.budIncome(src.ID, "2026-12-01", 200000, "regular", nil)
	e.budExpense(src.ID, cat, "2026-12-15", 30000)
	e.budExpense(src.ID, cat, "2026-11-30", 11111)
	e.budExpense(src.ID, cat, "2027-01-01", 22222)

	s := e.budMonthSummary("2026-12")
	budWantMoney(t, "income", s.Income, 200000)
	budWantMoney(t, "expense", s.Expense, 30000)
	budWantMoney(t, "net", s.Net, 170000)
	budWantMoney(t, "budget", s.Budget, 150000)
	budWantMoney(t, "spent", s.Spent, 30000)
	budWantMoney(t, "remaining", s.Remaining, 120000)
	budWantPercent(t, "month", s.Percent, 20)
	if s.Status != "ok" {
		t.Fatalf("status = %q", s.Status)
	}
	if s.ByDay[14].Date != "2026-12-15" || s.ByDay[14].Expense != eur(30000) || s.ByDay[0].Income != eur(200000) {
		t.Fatalf("byDay entries wrong: %+v / %+v", s.ByDay[0], s.ByDay[14])
	}

	feb := e.budMonthSummary("2027-02")
	if len(feb.ByDay) != 28 {
		t.Fatalf("Feb 2027 byDay = %d, want 28", len(feb.ByDay))
	}
	if feb.Period.End != "2027-02-28" {
		t.Fatalf("period = %+v", feb.Period)
	}
	budWantMoney(t, "Feb inherited budget", feb.Budget, 150000)
	if sum := budSumBudgets(feb.ByDay); sum != 150000 {
		t.Fatalf("Feb daily budgets sum = %d", sum)
	}
}

func TestBudgetsStatusThresholds(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")
	e.budSet("2026-12", 100000)

	steps := []struct {
		add     int64
		total   int64
		status  string
		percent float64
	}{
		{0, 0, "ok", 0},
		{79999, 79999, "ok", 79.999},
		{1, 80000, "warning", 80},
		{19999, 99999, "warning", 99.999},
		{1, 100000, "over", 100},
		{5000, 105000, "over", 105},
	}
	for _, st := range steps {
		if st.add > 0 {
			e.budExpense(src.ID, cat, "2026-12-10", st.add)
		}
		s := e.budMonthSummary("2026-12")
		budWantMoney(t, "spent", s.Spent, st.total)
		budWantMoney(t, "remaining", s.Remaining, 100000-st.total)
		budWantPercent(t, fmt.Sprintf("spent %d", st.total), s.Percent, st.percent)
		if s.Status != st.status {
			t.Fatalf("spent %d: status = %q, want %q", st.total, s.Status, st.status)
		}
	}
}

func TestBudgetsNoBudgetPercentZero(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))

	s := e.budMonthSummary("2026-12")
	budWantMoney(t, "budget", s.Budget, 0)
	budWantPercent(t, "idle", s.Percent, 0)
	if s.Status != "ok" {
		t.Fatalf("idle status = %q, want ok", s.Status)
	}

	e.budExpense(src.ID, e.txCat("expense"), "2026-12-10", 500)
	s = e.budMonthSummary("2026-12")
	budWantPercent(t, "spent", s.Percent, 0)
	if s.Status != "over" {
		t.Fatalf("status = %q, want over", s.Status)
	}
	budWantMoney(t, "remaining", s.Remaining, -500)
	d := e.budDaySummary("2026-12-10")
	if d.Status != "over" || d.Percent != 0 {
		t.Fatalf("day = %+v", d)
	}
}

func TestBudgetsTransfersAndAdjustmentsExcluded(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	a := e.create("A", "bank", cents(100000))
	b := e.create("B", "cash", cents(0))
	e.budSet("2026-12", 150000)
	e.budExpense(a.ID, e.txCat("expense"), "2026-12-12", 1000)

	e.txCreate(map[string]any{"type": "expense", "amount": eur(1), "date": "2026-12-12", "sourceId": a.ID, "categoryId": e.txCat("expense")})
	decodeInto[txTransaction](t, e.a("POST", "/transfers", trBody(a.ID, b.ID, 40000)), 201)
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+a.ID+"/adjust", map[string]any{"actualBalance": eur(10), "date": "2026-12-12"}), 200)
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+b.ID+"/adjust", map[string]any{"actualBalance": eur(90000), "date": "2026-12-12"}), 200)

	for name, s := range map[string]budSummary{
		"day":   e.budDaySummary("2026-12-12"),
		"week":  e.budWeekSummary("2026-W50"),
		"month": e.budMonthSummary("2026-12"),
	} {
		budWantMoney(t, name+" income", s.Income, 0)
		budWantMoney(t, name+" expense", s.Expense, 1001)
		budWantMoney(t, name+" spent", s.Spent, 1001)
		budWantMoney(t, name+" net", s.Net, -1001)
		if len(s.ByCategory) != 1 {
			t.Fatalf("%s byCategory = %+v", name, s.ByCategory)
		}
	}
	dash := e.budDashboard()
	budWantMoney(t, "incomeBar spent", dash.IncomeBar.Spent, 1001)
	budWantMoney(t, "monthBudget spent", dash.MonthBudget.Spent, 1001)
}

func TestBudgetsByCategoryOrderingAndPercent(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	food := e.categoryNamed("Food")
	hobbies := e.createCategory("Hobbies", "expense")
	gym := e.createCategory("Gym", "expense")
	unused := e.createCategory("Unused", "expense")
	e.budSet("2026-12", 150000)

	e.budExpense(src.ID, gym.ID, "2026-12-03", 1000)
	e.budExpense(src.ID, food.ID, "2026-12-04", 4000)
	e.budExpense(src.ID, hobbies.ID, "2026-12-05", 3000)
	e.budExpense(src.ID, food.ID, "2026-12-20", 2000)
	e.budExpense(src.ID, hobbies.ID, "2026-11-30", 50000)
	e.budIncome(src.ID, "2026-12-06", 80000, "regular", nil)

	s := e.budMonthSummary("2026-12")
	if len(s.ByCategory) != 3 {
		t.Fatalf("byCategory = %+v", s.ByCategory)
	}
	wantIDs := []string{food.ID, hobbies.ID, gym.ID}
	wantAmounts := []int64{6000, 3000, 1000}
	wantPct := []float64{60, 30, 10}
	var sum float64
	for i, c := range s.ByCategory {
		if c.CategoryID != wantIDs[i] || c.Amount != eur(wantAmounts[i]) {
			t.Fatalf("byCategory[%d] = %+v", i, c)
		}
		budWantPercent(t, c.Name, c.Percent, wantPct[i])
		if c.Name == "" || c.Color == "" || c.Icon == "" {
			t.Fatalf("byCategory[%d] missing display fields: %+v", i, c)
		}
		sum += c.Percent
	}
	budWantPercent(t, "sum of shares", sum, 100)
	if s.ByCategory[0].Name != "Food" || s.ByCategory[1].Name != "Hobbies" {
		t.Fatalf("names = %+v", s.ByCategory)
	}
	for _, c := range s.ByCategory {
		if c.CategoryID == unused.ID {
			t.Fatal("category without expenses must not be listed")
		}
	}

	w := e.budWeekSummary("2026-W49")
	if len(w.ByCategory) != 3 {
		t.Fatalf("week byCategory = %+v", w.ByCategory)
	}
	wk := []struct {
		id  string
		amt int64
	}{{hobbies.ID, 53000}, {food.ID, 4000}, {gym.ID, 1000}}
	for i, c := range w.ByCategory {
		if c.CategoryID != wk[i].id || c.Amount != eur(wk[i].amt) {
			t.Fatalf("week byCategory[%d] = %+v", i, c)
		}
	}
	budWantPercent(t, "week top share", w.ByCategory[0].Percent, 53000*100/58000.0)
}

func TestBudgetsDashboardIncomeBarAcceptance(t *testing.T) {
	t.Parallel()
	exp := &budExpected{amount: 250000}
	e := newBudEnv(t, time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC), nil, exp)

	d := e.budDashboard()
	if d.Today != "2026-12-01" {
		t.Fatalf("today = %q", d.Today)
	}
	bar := d.IncomeBar
	if bar.Month != "2026-12" {
		t.Fatalf("bar month = %q", bar.Month)
	}
	budWantMoney(t, "received", bar.Received, 0)
	budWantMoney(t, "expected", bar.Expected, 250000)
	budWantMoney(t, "capacity", bar.Capacity, 250000)
	budWantMoney(t, "spent", bar.Spent, 0)
	budWantMoney(t, "remaining", bar.Remaining, 250000)
	budWantPercent(t, "bar", bar.Percent, 0)
	if bar.Status != "ok" {
		t.Fatalf("status = %q", bar.Status)
	}
	call := exp.lastCall(t)
	if call.User != e.userA || call.Month != "2026-12" || call.Today != "2026-12-01" {
		t.Fatalf("hook called with %+v", call)
	}
}

func TestBudgetsDashboardIncomeBarWithTransactions(t *testing.T) {
	t.Parallel()
	exp := &budExpected{amount: 130000}
	e := newBudEnv(t, time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), nil, exp)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")

	e.budIncome(src.ID, "2026-12-01", 100000, "regular", nil)
	e.budIncome(src.ID, "2026-12-05", 20000, "extra", budBool(false))
	e.budIncome(src.ID, "2026-11-30", 55555, "regular", nil)
	e.budExpense(src.ID, cat, "2026-12-10", 90000)
	e.budExpense(src.ID, cat, "2026-11-10", 4444)

	bar := e.budDashboard().IncomeBar
	budWantMoney(t, "received", bar.Received, 120000)
	budWantMoney(t, "expected", bar.Expected, 130000)
	budWantMoney(t, "capacity", bar.Capacity, 250000)
	budWantMoney(t, "spent", bar.Spent, 90000)
	budWantMoney(t, "remaining", bar.Remaining, 160000)
	budWantPercent(t, "bar", bar.Percent, 36)
	if bar.Status != "ok" {
		t.Fatalf("status = %q", bar.Status)
	}

	e.budExpense(src.ID, cat, "2026-12-11", 110000)
	bar = e.budDashboard().IncomeBar
	budWantMoney(t, "spent", bar.Spent, 200000)
	budWantPercent(t, "bar", bar.Percent, 80)
	if bar.Status != "warning" {
		t.Fatalf("status = %q, want warning", bar.Status)
	}
	e.budExpense(src.ID, cat, "2026-12-12", 50000)
	if bar = e.budDashboard().IncomeBar; bar.Status != "over" {
		t.Fatalf("status = %q, want over", bar.Status)
	}
}

func TestBudgetsDashboardIncomeBarZeroCapacity(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(1000))

	bar := e.budDashboard().IncomeBar
	budWantMoney(t, "capacity", bar.Capacity, 0)
	if bar.Status != "ok" || bar.Percent != 0 {
		t.Fatalf("idle bar = %+v", bar)
	}
	e.budExpense(src.ID, e.txCat("expense"), "2026-12-10", 100)
	bar = e.budDashboard().IncomeBar
	if bar.Status != "over" || bar.Percent != 0 {
		t.Fatalf("bar = %+v", bar)
	}
	budWantMoney(t, "remaining", bar.Remaining, -100)
}

func TestBudgetsDashboardSafeToSpendToday(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")

	if d := e.budDashboard(); d.SafeToSpendToday != eur(0) {
		t.Fatalf("no budget: safe = %+v", d.SafeToSpendToday)
	}

	e.budSet("2026-12", 150000)
	d := e.budDashboard()
	budWantMoney(t, "safe, nothing spent", d.SafeToSpendToday, 150000/18)

	e.budExpense(src.ID, cat, "2026-12-05", 20000)
	e.budExpense(src.ID, cat, "2026-12-14", 3000)
	d = e.budDashboard()
	budWantMoney(t, "safe", d.SafeToSpendToday, (150000-20000)/18-3000)

	e.budExpense(src.ID, cat, "2026-12-14", 10000)
	budWantMoney(t, "safe after overspending today", e.budDashboard().SafeToSpendToday, 0)

	e.budExpense(src.ID, cat, "2026-12-06", 200000)
	budWantMoney(t, "safe when month overspent", e.budDashboard().SafeToSpendToday, 0)
}

func TestBudgetsDashboardSafeToSpendLastDayOfMonth(t *testing.T) {
	t.Parallel()
	e := newBudEnv(t, time.Date(2026, 12, 31, 10, 0, 0, 0, time.UTC), nil, nil)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")
	e.budSet("2026-12", 150000)
	e.budExpense(src.ID, cat, "2026-12-20", 140000)
	e.budExpense(src.ID, cat, "2026-12-31", 4000)

	d := e.budDashboard()
	if d.Today != "2026-12-31" {
		t.Fatalf("today = %q", d.Today)
	}
	budWantMoney(t, "safe", d.SafeToSpendToday, 6000)
	m := d.MonthBudget
	budWantMoney(t, "effective", m.Effective, 150000)
	budWantMoney(t, "spent", m.Spent, 144000)
	budWantMoney(t, "remaining", m.Remaining, 6000)
	budWantPercent(t, "month budget", m.Percent, 96)
	if m.Status != "warning" {
		t.Fatalf("status = %q", m.Status)
	}
}

func TestBudgetsDashboardSafeToSpendFloorsAndIncludesExtra(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.budSet("2026-12", 100000)
	e.budIncome(src.ID, "2026-12-02", 7, "extra", budBool(true))
	e.budExpense(src.ID, e.txCat("expense"), "2026-12-03", 1)

	d := e.budDashboard()
	budWantMoney(t, "monthBudget effective", d.MonthBudget.Effective, 100007)
	budWantMoney(t, "safe", d.SafeToSpendToday, (100007-1)/18)
}

func TestBudgetsDashboardNetWorthAndFreeMoney(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	a := e.create("A", "bank", cents(100000))
	b := e.create("B", "cash", cents(50000))
	old := e.create("Old", "savings", cents(7000))
	cat := e.txCat("expense")

	d := e.budDashboard()
	budWantMoney(t, "net worth with opening balances", d.NetWorth, 157000)

	e.budIncome(a.ID, "2026-12-02", 20000, "regular", nil)
	e.budExpense(b.ID, cat, "2026-12-03", 3000)
	decodeInto[txTransaction](t, e.a("POST", "/transfers", trBody(a.ID, b.ID, 40000)), 201)
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+b.ID+"/adjust", map[string]any{"actualBalance": eur(90000)}), 200)
	wantStatus(t, e.a("POST", "/sources/"+old.ID+"/archive", nil), 200)

	d = e.budDashboard()
	want := e.get(a.ID).Balance.AmountCents + e.get(b.ID).Balance.AmountCents
	if want != 100000+20000+90000-40000 {
		t.Fatalf("test setup: balances sum = %d", want)
	}
	budWantMoney(t, "net worth", d.NetWorth, want)
	budWantMoney(t, "allocated", d.AllocatedToGoals, 0)
	budWantMoney(t, "free money", d.FreeMoney, want)
	if d.UpcomingRecurring == nil || len(d.UpcomingRecurring) != 0 {
		t.Fatalf("upcomingRecurring = %v, want empty array", d.UpcomingRecurring)
	}
}

func TestBudgetsDashboardUpcomingRecurringIsEmptyArray(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	r := e.a("GET", "/dashboard", nil)
	wantStatus(t, r, 200)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["upcomingRecurring"]) != "[]" {
		t.Fatalf("upcomingRecurring = %s", raw["upcomingRecurring"])
	}
	for _, k := range []string{"today", "incomeBar", "safeToSpendToday", "netWorth", "allocatedToGoals", "freeMoney", "monthBudget"} {
		if _, ok := raw[k]; !ok {
			t.Fatalf("dashboard missing %q: %s", k, r.body)
		}
	}
}

func TestBudgetsDashboardTodayUsesAppTimezone(t *testing.T) {
	t.Parallel()
	tokyo, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Skipf("tz data unavailable: %v", err)
	}
	cases := []struct {
		name      string
		start     time.Time
		loc       *time.Location
		wantToday string
		wantMonth string
	}{
		{"lisbon summer crosses midnight into July", time.Date(2026, 6, 30, 23, 30, 0, 0, time.UTC), nil, "2026-07-01", "2026-07"},
		{"lisbon winter stays on the same day", time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), nil, "2026-12-31", "2026-12"},
		{"tokyo crosses into the next year", time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC), tokyo, "2027-01-01", "2027-01"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			exp := &budExpected{amount: 1}
			e := newBudEnv(t, c.start, c.loc, exp)
			d := e.budDashboard()
			if d.Today != c.wantToday || d.IncomeBar.Month != c.wantMonth {
				t.Fatalf("today/month = %q/%q, want %q/%q", d.Today, d.IncomeBar.Month, c.wantToday, c.wantMonth)
			}
			if call := exp.lastCall(t); call.Today != c.wantToday || call.Month != c.wantMonth {
				t.Fatalf("hook called with %+v", call)
			}
		})
	}
}

func TestBudgetsDashboardSafeToSpendOnFirstDayAfterLocalMidnight(t *testing.T) {
	t.Parallel()
	e := newBudEnv(t, time.Date(2026, 6, 30, 23, 30, 0, 0, time.UTC), nil, nil)
	src := e.create("Bank", "bank", cents(0))
	e.budSet("2026-07", 31000)
	e.budExpense(src.ID, e.txCat("expense"), "2026-07-01", 300)

	d := e.budDashboard()
	budWantMoney(t, "safe", d.SafeToSpendToday, 700)
	budWantMoney(t, "month spent", d.MonthBudget.Spent, 300)
}

func TestBudgetsUserIsolation(t *testing.T) {
	t.Parallel()
	exp := &budExpected{amount: 0, byUser: map[uuid.UUID]int64{}}
	e := newBudEnv(t, time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), nil, exp)
	exp.byUser[e.userA] = 5000
	exp.byUser[e.userB] = 300

	src := e.create("Bank", "bank", cents(100000))
	e.budSet("2026-10", 150000)
	e.budExpense(src.ID, e.txCat("expense"), "2026-12-10", 4000)
	e.budIncome(src.ID, "2026-12-11", 9000, "extra", budBool(true))

	b := decodeInto[budMonth](t, e.b("GET", "/budgets/2026-12", nil), 200)
	if b.BaseSource != "none" || b.Base.AmountCents != 0 || b.Extra.AmountCents != 0 || b.Effective.AmountCents != 0 || b.InheritedFrom != nil {
		t.Fatalf("B sees A's budget: %+v", b)
	}
	for name, r := range map[string]reply{
		"month": e.b("GET", "/summary/month/2026-12", nil),
		"week":  e.b("GET", "/summary/week/2026-W50", nil),
		"day":   e.b("GET", "/summary/day/2026-12-10", nil),
	} {
		s := decodeInto[budSummary](t, r, 200)
		if s.Income.AmountCents != 0 || s.Expense.AmountCents != 0 || s.Budget.AmountCents != 0 || len(s.ByCategory) != 0 {
			t.Fatalf("B %s summary leaks A's data: %+v", name, s)
		}
	}
	bd := decodeInto[budDashboard](t, e.b("GET", "/dashboard", nil), 200)
	budWantMoney(t, "B net worth", bd.NetWorth, 0)
	budWantMoney(t, "B received", bd.IncomeBar.Received, 0)
	budWantMoney(t, "B spent", bd.IncomeBar.Spent, 0)
	budWantMoney(t, "B expected", bd.IncomeBar.Expected, 300)
	budWantMoney(t, "B effective", bd.MonthBudget.Effective, 0)
	budWantMoney(t, "B safe", bd.SafeToSpendToday, 0)

	ad := e.budDashboard()
	budWantMoney(t, "A expected", ad.IncomeBar.Expected, 5000)
	budWantMoney(t, "A net worth", ad.NetWorth, 100000+9000-4000)

	wantStatus(t, e.budPut("b", "2026-12", 777), 200)
	a := e.budGet("2026-12")
	if a.Base.AmountCents != 150000 || a.InheritedFrom == nil || *a.InheritedFrom != "2026-10" {
		t.Fatalf("B's PUT changed A's budget: %+v", a)
	}
	if bb := decodeInto[budMonth](t, e.b("GET", "/budgets/2026-12", nil), 200); bb.Base.AmountCents != 777 || bb.BaseSource != "set" {
		t.Fatalf("B budget = %+v", bb)
	}
}

func TestBudgetsPutAmountCap(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	wantProblem(t, e.budPut("a", "2026-12", 1_000_000_000_000_001), 400)
	budWantMoney(t, "base at the cap", e.budSet("2026-12", 1_000_000_000_000_000).Base, 1_000_000_000_000_000)
}

func TestBudgetsDashboardFutureDatedExpense(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.budSet("2026-12", 150000)
	e.budExpense(src.ID, e.txCat("expense"), "2026-12-20", 9000)

	d := e.budDashboard()
	budWantMoney(t, "month spent", d.MonthBudget.Spent, 9000)
	budWantMoney(t, "income bar spent", d.IncomeBar.Spent, 9000)
	budWantMoney(t, "safe counts later days", d.SafeToSpendToday, (150000-9000)/18)
}

func TestBudgetsDashboardNoBudgetWithSpending(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.budExpense(src.ID, e.txCat("expense"), "2026-12-10", 500)

	mb := e.budDashboard().MonthBudget
	budWantMoney(t, "effective", mb.Effective, 0)
	budWantMoney(t, "remaining", mb.Remaining, -500)
	budWantPercent(t, "month", mb.Percent, 0)
	if mb.Status != "over" {
		t.Fatalf("status = %q, want over", mb.Status)
	}
}

func TestBudgetsPeriodsOutsideYears1To9999Are400(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	wantProblem(t, e.a("GET", "/summary/day/0000-06-01", nil), 400)
	wantProblem(t, e.a("GET", "/summary/week/9999-W52", nil), 400)
	wantProblem(t, e.a("GET", "/summary/month/0000-12", nil), 400)
	wantStatus(t, e.a("GET", "/summary/week/9999-W51", nil), 200)
	wantStatus(t, e.a("GET", "/summary/day/9999-12-31", nil), 200)
}

func TestBudgetsTotalsTooLargeFailInsteadOfWrapping(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("expense")
	// Each day's sum fits in int64, the month's does not. Inserted directly: the API caps single amounts.
	for _, d := range []string{"2026-12-02", "2026-12-03"} {
		e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
		        VALUES ($1, 'expense', 5000000000000000000, $2, $3, $4)`, e.userA, d, src.ID, cat)
		e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind, adds_to_budget)
		        VALUES ($1, 'income', 5000000000000000000, $2, $3, $4, 'extra', true)`, e.userA, d, src.ID, e.txCat("income"))
	}
	for _, path := range []string{"/summary/month/2026-12", "/summary/week/2026-W49", "/dashboard", "/budgets/2026-12"} {
		wantProblem(t, e.a("GET", path, nil), 500)
	}
	wantProblem(t, e.budPut("a", "2026-12", 150000), 500)
	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM monthly_budgets WHERE user_id = $1`, e.userA).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("failed PUT stored %d budget rows", n)
	}
}
