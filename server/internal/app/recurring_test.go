package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

const recSecret = "job-secret-job-secret-job-secret-0123456789"

type recRule struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Amount      srcMoney `json:"amount"`
	SourceID    string   `json:"sourceId"`
	CategoryID  string   `json:"categoryId"`
	IncomeKind  string   `json:"incomeKind"`
	Note        string   `json:"note"`
	Frequency   string   `json:"frequency"`
	Interval    int      `json:"interval"`
	DayOfMonth  *int     `json:"dayOfMonth"`
	Weekday     *int     `json:"weekday"`
	StartDate   string   `json:"startDate"`
	EndDate     *string  `json:"endDate"`
	NextRunDate string   `json:"nextRunDate"`
	Paused      bool     `json:"paused"`
}

type recUpcoming struct {
	RuleID     string   `json:"ruleId"`
	Date       string   `json:"date"`
	Type       string   `json:"type"`
	Amount     srcMoney `json:"amount"`
	SourceID   string   `json:"sourceId"`
	CategoryID string   `json:"categoryId"`
	Note       string   `json:"note"`
}

type recTx struct {
	ID              string   `json:"id"`
	Type            string   `json:"type"`
	Amount          srcMoney `json:"amount"`
	Date            string   `json:"date"`
	SourceID        string   `json:"sourceId"`
	CategoryID      *string  `json:"categoryId"`
	IncomeKind      string   `json:"incomeKind"`
	Note            *string  `json:"note"`
	RecurringRuleID *string  `json:"recurringRuleId"`
}

type recJobResult struct {
	RulesProcessed     int `json:"rulesProcessed"`
	TransactionsPosted int `json:"transactionsPosted"`
}

type recDashboard struct {
	Today             string        `json:"today"`
	IncomeBar         budIncomeBar  `json:"incomeBar"`
	UpcomingRecurring []recUpcoming `json:"upcomingRecurring"`
}

type recEnv struct {
	*srcEnv
}

func newRecEnv(t *testing.T, secret []byte) *recEnv {
	t.Helper()
	pool := testdb.New(t)
	clock := &fakeClock{t: time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	opts := app.Options{
		JWTSecret: []byte(authSecret), Now: clock.Now, LoginLimit: 1000,
		AccessTTL: 20000 * time.Hour, JobSecret: secret,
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
	e := &srcEnv{
		t: t, pool: pool, srv: srv, clock: clock, userA: ua.ID, userB: ub.ID,
		client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
	e.tokA = e.loginAs(srcEmailA)
	e.tokB = e.loginAs(srcEmailB)
	return &recEnv{e}
}

func newRecEnvDefault(t *testing.T) *recEnv { return newRecEnv(t, []byte(recSecret)) }

func (e *recEnv) goTo(date string) {
	e.t.Helper()
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		e.t.Fatal(err)
	}
	target := d.Add(10 * time.Hour)
	e.clock.Advance(target.Sub(e.clock.Now()))
}

func (e *recEnv) jobCall(hdr map[string]string) (reply, error) {
	rq, err := http.NewRequest("POST", e.srv.URL+"/internal/jobs/recurring:run", nil)
	if err != nil {
		return reply{}, err
	}
	for k, v := range hdr {
		rq.Header.Set(k, v)
	}
	resp, err := e.client.Do(rq)
	if err != nil {
		return reply{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return reply{resp, raw}, nil
}

func (e *recEnv) runJob() recJobResult {
	e.t.Helper()
	r, err := e.jobCall(map[string]string{"X-Job-Secret": recSecret})
	if err != nil {
		e.t.Fatal(err)
	}
	return decodeInto[recJobResult](e.t, r, 200)
}

func (e *recEnv) wantPosted(n int) {
	e.t.Helper()
	if got := e.runJob().TransactionsPosted; got != n {
		e.t.Fatalf("transactionsPosted = %d, want %d", got, n)
	}
}

func (e *recEnv) bank() srcSource { return e.create("Bank 1", "bank", cents(100000)) }

func (e *recEnv) expenseCat() string { return e.categoryNamed("Subscriptions").ID }
func (e *recEnv) incomeCat() string  { return e.categoryNamed("Salary").ID }

func recMonthly(sourceID, categoryID string, day int, start string) map[string]any {
	return map[string]any{
		"type": "expense", "amount": eur(1399), "sourceId": sourceID, "categoryId": categoryID,
		"note": "Netflix", "frequency": "monthly", "dayOfMonth": day, "startDate": start,
	}
}

func recWith(base map[string]any, kv ...any) map[string]any {
	out := map[string]any{}
	for k, v := range base {
		out[k] = v
	}
	for i := 0; i < len(kv); i += 2 {
		k := kv[i].(string)
		if kv[i+1] == nil {
			delete(out, k)
		} else {
			out[k] = kv[i+1]
		}
	}
	return out
}

func (e *recEnv) recCreate(body map[string]any) recRule {
	e.t.Helper()
	return decodeInto[recRule](e.t, e.a("POST", "/recurring", body), 201)
}

func (e *recEnv) recGet(id string) recRule {
	e.t.Helper()
	return decodeInto[recRule](e.t, e.a("GET", "/recurring/"+id, nil), 200)
}

func (e *recEnv) recPatch(id string, body map[string]any) recRule {
	e.t.Helper()
	return decodeInto[recRule](e.t, e.a("PATCH", "/recurring/"+id, body), 200)
}

func (e *recEnv) recPause(id string) recRule {
	e.t.Helper()
	return decodeInto[recRule](e.t, e.a("POST", "/recurring/"+id+"/pause", nil), 200)
}

func (e *recEnv) recResume(id string) recRule {
	e.t.Helper()
	return decodeInto[recRule](e.t, e.a("POST", "/recurring/"+id+"/resume", nil), 200)
}

func (e *recEnv) upcoming(query string) []recUpcoming {
	e.t.Helper()
	return decodeInto[struct {
		Items []recUpcoming `json:"items"`
	}](e.t, e.a("GET", "/recurring/upcoming"+query, nil), 200).Items
}

func (e *recEnv) upcomingDates(query string) []string {
	e.t.Helper()
	var out []string
	for _, u := range e.upcoming(query) {
		out = append(out, u.Date)
	}
	return out
}

func (e *recEnv) allTxs() []recTx {
	e.t.Helper()
	return decodeInto[struct {
		Items []recTx `json:"items"`
	}](e.t, e.a("GET", "/transactions?limit=200", nil), 200).Items
}

func (e *recEnv) ruleTxs(ruleID string) []recTx {
	e.t.Helper()
	var out []recTx
	for _, tx := range e.allTxs() {
		if tx.RecurringRuleID != nil && *tx.RecurringRuleID == ruleID {
			out = append(out, tx)
		}
	}
	slices.SortFunc(out, func(a, b recTx) int {
		if a.Date < b.Date {
			return -1
		}
		if a.Date > b.Date {
			return 1
		}
		return 0
	})
	return out
}

func (e *recEnv) ruleTxDates(ruleID string) []string {
	e.t.Helper()
	out := []string{}
	for _, tx := range e.ruleTxs(ruleID) {
		out = append(out, tx.Date)
	}
	return out
}

func recWantDates(t *testing.T, label string, got []string, want ...string) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func recWantNext(t *testing.T, r recRule, want string) {
	t.Helper()
	if r.NextRunDate != want {
		t.Fatalf("nextRunDate = %q, want %q", r.NextRunDate, want)
	}
}

func TestRecurringCreateAndCRUD(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	cat := e.expenseCat()

	r := e.recCreate(recMonthly(src.ID, cat, 20, "2026-12-20"))
	if r.ID == "" || r.Type != "expense" || r.Amount != eur(1399) || r.SourceID != src.ID || r.CategoryID != cat {
		t.Fatalf("unexpected rule: %+v", r)
	}
	if r.Interval != 1 || r.Paused || r.Frequency != "monthly" || r.Note != "Netflix" || r.StartDate != "2026-12-20" {
		t.Fatalf("unexpected defaults: %+v", r)
	}
	if r.DayOfMonth == nil || *r.DayOfMonth != 20 {
		t.Fatalf("dayOfMonth = %v", r.DayOfMonth)
	}
	recWantNext(t, r, "2026-12-20")

	got := e.recGet(r.ID)
	if !reflect.DeepEqual(got, r) {
		t.Fatalf("GET = %+v, want %+v", got, r)
	}
	list := decodeInto[struct {
		Items []recRule `json:"items"`
	}](t, e.a("GET", "/recurring", nil), 200).Items
	if len(list) != 1 || list[0].ID != r.ID {
		t.Fatalf("list = %+v", list)
	}

	p := e.recPatch(r.ID, map[string]any{"amount": eur(2000), "note": "Netflix 4K"})
	if p.Amount != eur(2000) || p.Note != "Netflix 4K" || p.DayOfMonth == nil || *p.DayOfMonth != 20 {
		t.Fatalf("patched = %+v", p)
	}
	if e.recGet(r.ID).Amount != eur(2000) {
		t.Fatal("patch not persisted")
	}

	wantStatus(t, e.a("DELETE", "/recurring/"+r.ID, nil), 204)
	wantProblem(t, e.a("GET", "/recurring/"+r.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/recurring/"+r.ID, nil), 404)
}

func TestRecurringIsScopedPerUser(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 20, "2026-12-20"))

	wantProblem(t, e.b("GET", "/recurring/"+r.ID, nil), 404)
	wantProblem(t, e.b("PATCH", "/recurring/"+r.ID, map[string]any{"note": "x"}), 404)
	wantProblem(t, e.b("DELETE", "/recurring/"+r.ID, nil), 404)
	wantProblem(t, e.b("POST", "/recurring/"+r.ID+"/pause", nil), 404)
	wantProblem(t, e.b("POST", "/recurring/"+r.ID+"/resume", nil), 404)

	list := decodeInto[struct {
		Items []recRule `json:"items"`
	}](t, e.b("GET", "/recurring", nil), 200).Items
	if len(list) != 0 {
		t.Fatalf("user B sees %d rules", len(list))
	}
	if len(e.recGet(r.ID).ID) == 0 || e.recGet(r.ID).Paused {
		t.Fatal("rule of user A was modified by user B")
	}
}

func TestRecurringCreateValidation(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	exp := e.expenseCat()
	inc := e.incomeCat()
	other := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B bank", "kind": "bank"}), 201)

	base := recMonthly(src.ID, exp, 20, "2026-12-20")
	weekly := recWith(base, "frequency", "weekly", "dayOfMonth", nil, "weekday", 1)
	tooOld := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -367).Format("2006-01-02")

	cases := map[string]map[string]any{
		"income without incomeKind": recWith(base, "type", "income", "categoryId", inc),
		"expense with incomeKind":   recWith(base, "incomeKind", "regular"),
		"expense with income cat":   recWith(base, "categoryId", inc),
		"income with expense cat":   recWith(base, "type", "income", "incomeKind", "extra"),
		"dayOfMonth on daily":       recWith(base, "frequency", "daily"),
		"dayOfMonth on weekly":      recWith(weekly, "dayOfMonth", 5),
		"weekday on monthly":        recWith(base, "weekday", 2),
		"endDate before startDate":  recWith(base, "endDate", "2026-12-19"),
		"unknown source":            recWith(base, "sourceId", uuid.NewString()),
		"foreign source":            recWith(base, "sourceId", other.ID),
		"unknown category":          recWith(base, "categoryId", uuid.NewString()),
		"start more than 366d ago":  recWith(base, "startDate", tooOld, "dayOfMonth", 10),
		"zero interval":             recWith(base, "interval", 0),
		"zero amount":               recWith(base, "amount", eur(0)),
		"weekday out of range":      recWith(weekly, "weekday", 8),
		"dayOfMonth out of range":   recWith(base, "dayOfMonth", 32),
		"malformed startDate":       recWith(base, "startDate", "20-12-2026"),
		"missing source":            recWith(base, "sourceId", nil),
		"unknown frequency":         recWith(base, "frequency", "hourly"),
		"negative amount":           recWith(base, "amount", eur(-5)),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/recurring", body), 400)
		})
	}
	if n := len(e.allTxs()); n != 0 {
		t.Fatalf("rejected rules posted %d transactions", n)
	}
}

func TestRecurringStartDateBoundary366Days(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	start := time.Date(2026, 12, 14, 0, 0, 0, 0, time.UTC).AddDate(0, 0, -366).Format("2006-01-02")
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 13, start))
	if got := len(e.ruleTxs(r.ID)); got != 13 {
		t.Fatalf("backfilled %d transactions, want 13", got)
	}
	recWantNext(t, r, "2027-01-13")
}

func TestRecurringArchivedReferencesAreConflict(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	closed := e.create("Old", "bank", nil)
	e.txArchiveSource(closed.ID)
	wantProblem(t, e.a("POST", "/recurring", recMonthly(closed.ID, e.expenseCat(), 20, "2026-12-20")), 409)

	custom := e.createCategory("Gym", "expense")
	e.txArchiveCategory(custom.ID)
	wantProblem(t, e.a("POST", "/recurring", recMonthly(src.ID, custom.ID, 20, "2026-12-20")), 409)
}

func TestRecurringNextRunDateIsFirstOccurrenceOnOrAfterStart(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-20"))
	recWantNext(t, r, "2027-01-15")
	if len(e.ruleTxs(r.ID)) != 0 {
		t.Fatal("future rule must not post anything")
	}
}

func TestRecurringIntervalCountsFromFirstOccurrence(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recWith(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-20"), "interval", 2))
	recWantNext(t, r, "2027-01-15")

	e.goTo("2027-01-15")
	e.wantPosted(1)
	recWantNext(t, e.recGet(r.ID), "2027-03-15")

	e.goTo("2027-02-15")
	e.wantPosted(0)
	e.goTo("2027-03-15")
	e.wantPosted(1)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2027-01-15", "2027-03-15")
}

func TestRecurringBackfillPostsPastOccurrences(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	cat := e.expenseCat()
	r := e.recCreate(recMonthly(src.ID, cat, 10, "2026-09-10"))

	recWantNext(t, e.recGet(r.ID), "2027-01-10")
	txs := e.ruleTxs(r.ID)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-09-10", "2026-10-10", "2026-11-10", "2026-12-10")
	for _, tx := range txs {
		if tx.Type != "expense" || tx.Amount != eur(1399) || tx.SourceID != src.ID ||
			tx.CategoryID == nil || *tx.CategoryID != cat || tx.Note == nil || *tx.Note != "Netflix" {
			t.Fatalf("unexpected backfilled tx: %+v", tx)
		}
	}
	if got := e.get(src.ID).Balance.AmountCents; got != 100000-4*1399 {
		t.Fatalf("balance = %d", got)
	}
	e.wantPosted(0)
}

func TestRecurringStartDateTodayPostsImmediately(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 14, "2026-12-14"))
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-14")
	recWantNext(t, e.recGet(r.ID), "2027-01-14")
}

func TestRecurringBackfilledIncomeCopiesIncomeKind(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	body := recWith(recMonthly(e.bank().ID, e.incomeCat(), 1, "2026-12-01"), "type", "income", "incomeKind", "regular", "amount", eur(150000))
	r := e.recCreate(body)
	if r.IncomeKind != "regular" {
		t.Fatalf("incomeKind = %q", r.IncomeKind)
	}
	txs := e.ruleTxs(r.ID)
	if len(txs) != 1 || txs[0].Type != "income" || txs[0].IncomeKind != "regular" || txs[0].Amount != eur(150000) || txs[0].Date != "2026-12-01" {
		t.Fatalf("txs = %+v", txs)
	}
}

func TestRecurringAcceptanceNetflix(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	r := e.recCreate(recMonthly(src.ID, e.expenseCat(), 15, "2026-12-15"))

	up := e.upcoming("")
	if len(up) != 1 || up[0].Date != "2026-12-15" || up[0].RuleID != r.ID || up[0].Amount != eur(1399) ||
		up[0].Type != "expense" || up[0].SourceID != src.ID || up[0].Note != "Netflix" {
		t.Fatalf("upcoming = %+v", up)
	}

	e.goTo("2026-12-15")
	e.wantPosted(1)
	if got := len(e.ruleTxs(r.ID)); got != 1 {
		t.Fatalf("transactions = %d, want 1", got)
	}
	e.wantPosted(0)
	if got := len(e.ruleTxs(r.ID)); got != 1 {
		t.Fatalf("transactions after rerun = %d, want 1", got)
	}
	e.txWantBalances(src.ID, int64(100000-1399))

	e.goTo("2027-01-15")
	e.wantPosted(1)
	e.wantPosted(0)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-15", "2027-01-15")
	e.txWantBalances(src.ID, int64(100000-2*1399))
}

func TestRecurringEditingAmountAffectsOnlyFuturePosts(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-15"))
	e.goTo("2026-12-15")
	e.wantPosted(1)

	p := e.recPatch(r.ID, map[string]any{"amount": eur(1599)})
	recWantNext(t, p, "2027-01-15")

	e.goTo("2027-01-15")
	e.wantPosted(1)
	txs := e.ruleTxs(r.ID)
	if len(txs) != 2 || txs[0].Amount != eur(1399) || txs[1].Amount != eur(1599) {
		t.Fatalf("txs = %+v", txs)
	}
}

func TestRecurringDowntimeCatchUp(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(map[string]any{
		"type": "expense", "amount": eur(300), "sourceId": e.bank().ID, "categoryId": e.expenseCat(),
		"frequency": "daily", "startDate": "2026-12-14",
	})
	e.wantPosted(0)
	e.goTo("2026-12-17")
	e.wantPosted(3)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17")
	recWantNext(t, e.recGet(r.ID), "2026-12-18")
}

func TestRecurringDay31ClampsToMonthEnd(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 31, "2027-01-01"))
	recWantNext(t, r, "2027-01-31")

	e.goTo("2027-01-31")
	e.wantPosted(1)
	e.goTo("2027-02-27")
	e.wantPosted(0)
	e.goTo("2027-02-28")
	e.wantPosted(1)
	recWantNext(t, e.recGet(r.ID), "2027-03-31")
	e.goTo("2027-03-31")
	e.wantPosted(1)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2027-01-31", "2027-02-28", "2027-03-31")
}

func TestRecurringWeeklyUsesIsoWeekday(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	body := map[string]any{
		"type": "expense", "amount": eur(500), "sourceId": e.bank().ID, "categoryId": e.expenseCat(),
		"frequency": "weekly", "weekday": 5, "startDate": "2026-12-14",
	}
	r := e.recCreate(body)
	recWantNext(t, r, "2026-12-18")
	e.goTo("2026-12-26")
	e.wantPosted(2)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-18", "2026-12-25")
}

func TestRecurringEndDateStopsPosting(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recWith(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-15"), "endDate", "2027-01-31"))
	e.goTo("2027-04-01")
	e.wantPosted(2)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-15", "2027-01-15")
	e.wantPosted(0)
	if got := e.upcomingDates("?days=366"); len(got) != 0 {
		t.Fatalf("upcoming after end date = %v", got)
	}
}

func TestRecurringDeletedOccurrenceIsNotReposted(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 10, "2026-12-10"))
	txs := e.ruleTxs(r.ID)
	if len(txs) != 1 {
		t.Fatalf("backfill posted %d", len(txs))
	}
	wantStatus(t, e.a("DELETE", "/transactions/"+txs[0].ID, nil), 204)

	e.wantPosted(0)
	if got := len(e.ruleTxs(r.ID)); got != 0 {
		t.Fatalf("deleted occurrence was re-posted (%d)", got)
	}
	e.goTo("2027-01-10")
	e.wantPosted(1)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2027-01-10")
}

func TestRecurringPausedRulePostsNothing(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 20, "2026-12-20"))
	if p := e.recPause(r.ID); !p.Paused {
		t.Fatalf("pause: %+v", p)
	}
	if !e.recGet(r.ID).Paused {
		t.Fatal("pause not persisted")
	}
	if got := e.upcomingDates("?days=60"); len(got) != 0 {
		t.Fatalf("paused rule in upcoming: %v", got)
	}
	e.goTo("2027-01-05")
	e.wantPosted(0)
	if len(e.ruleTxs(r.ID)) != 0 {
		t.Fatal("paused rule posted")
	}
}

func TestRecurringResumeSkipsOccurrencesDuringPause(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 20, "2026-12-20"))
	e.recPause(r.ID)
	e.goTo("2027-01-10")
	res := e.recResume(r.ID)
	if res.Paused {
		t.Fatal("still paused after resume")
	}
	recWantNext(t, res, "2027-01-20")
	e.wantPosted(0)
	if len(e.ruleTxs(r.ID)) != 0 {
		t.Fatal("occurrence during pause was posted")
	}
	e.goTo("2027-01-20")
	e.wantPosted(1)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2027-01-20")
}

func TestRecurringResumeOnOccurrenceDayPostsToday(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(map[string]any{
		"type": "expense", "amount": eur(300), "sourceId": e.bank().ID, "categoryId": e.expenseCat(),
		"frequency": "daily", "startDate": "2026-12-14",
	})
	e.recPause(r.ID)
	e.goTo("2026-12-17")
	e.recResume(r.ID)
	e.runJob()
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-14", "2026-12-17")
	recWantNext(t, e.recGet(r.ID), "2026-12-18")
}

func TestRecurringArchivedSourceHoldsPostingUntilUnarchived(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	r := e.recCreate(recMonthly(src.ID, e.expenseCat(), 15, "2026-12-15"))
	e.txArchiveSource(src.ID)

	e.goTo("2027-01-16")
	e.wantPosted(0)
	if len(e.ruleTxs(r.ID)) != 0 {
		t.Fatal("posted onto an archived source")
	}
	recWantNext(t, e.recGet(r.ID), "2026-12-15")

	wantStatus(t, e.a("POST", "/sources/"+src.ID+"/unarchive", nil), 200)
	e.wantPosted(2)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-15", "2027-01-15")
	recWantNext(t, e.recGet(r.ID), "2027-02-15")
	e.txWantBalances(src.ID, int64(100000-2*1399))
}

func TestRecurringScheduleChangeRecomputesNextRunDate(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-15"))
	recWantNext(t, r, "2026-12-15")

	recWantNext(t, e.recPatch(r.ID, map[string]any{"dayOfMonth": 20}), "2026-12-20")
	recWantNext(t, e.recPatch(r.ID, map[string]any{"dayOfMonth": 10}), "2027-01-10")
	recWantNext(t, e.recGet(r.ID), "2027-01-10")
}

func TestRecurringDeleteKeepsPostedTransactions(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	r := e.recCreate(recMonthly(src.ID, e.expenseCat(), 10, "2026-11-10"))
	txs := e.ruleTxs(r.ID)
	if len(txs) != 2 {
		t.Fatalf("backfill posted %d", len(txs))
	}
	wantStatus(t, e.a("DELETE", "/recurring/"+r.ID, nil), 204)

	for _, tx := range txs {
		got := decodeInto[recTx](t, e.a("GET", "/transactions/"+tx.ID, nil), 200)
		if got.RecurringRuleID != nil {
			t.Fatalf("recurringRuleId = %v, want absent", *got.RecurringRuleID)
		}
	}
	e.txWantBalances(src.ID, int64(100000-2*1399))
	e.wantPosted(0)
}

func TestRecurringUpcomingWindow(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	cat := e.expenseCat()
	e.recCreate(recMonthly(src.ID, cat, 15, "2026-12-15"))
	weekly := e.recCreate(map[string]any{
		"type": "expense", "amount": eur(500), "sourceId": src.ID, "categoryId": cat,
		"frequency": "weekly", "weekday": 1, "startDate": "2026-12-14",
	})
	if len(e.ruleTxs(weekly.ID)) != 1 {
		t.Fatal("expected today's weekly occurrence to be posted")
	}

	up := e.upcoming("")
	var dates []string
	for _, u := range up {
		dates = append(dates, u.Date)
	}
	recWantDates(t, "days=30", dates, "2026-12-15", "2026-12-21", "2026-12-28", "2027-01-04", "2027-01-11")
	recWantDates(t, "days=2", e.upcomingDates("?days=2"), "2026-12-15")
	recWantDates(t, "days=1", e.upcomingDates("?days=1"))
	recWantDates(t, "days=8", e.upcomingDates("?days=8"), "2026-12-15", "2026-12-21")
	recWantDates(t, "days=7", e.upcomingDates("?days=7"), "2026-12-15")
	if len(e.upcoming("?days=366")) < 5 {
		t.Fatal("days=366 must be accepted")
	}

	wantProblem(t, e.a("GET", "/recurring/upcoming?days=0", nil), 400)
	wantProblem(t, e.a("GET", "/recurring/upcoming?days=367", nil), 400)
	wantProblem(t, e.a("GET", "/recurring/upcoming?days=abc", nil), 400)
}

func TestRecurringUpcomingExcludesOtherUsersAndPosted(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 10, "2026-12-10"))
	if got := e.upcomingDates("?days=10"); len(got) != 0 {
		t.Fatalf("upcoming = %v", got)
	}
	bs := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B", "kind": "bank"}), 201)
	wantStatus(t, e.b("POST", "/recurring", recMonthly(bs.ID, e.categoryID(e.userB, "expense").String(), 20, "2026-12-20")), 201)
	if got := e.upcomingDates("?days=25"); len(got) != 0 {
		t.Fatalf("user A sees user B occurrences: %v", got)
	}
}

func (e *recEnv) incomeRule(src string, amount int64, start string) recRule {
	e.t.Helper()
	return e.recCreate(map[string]any{
		"type": "income", "amount": eur(amount), "sourceId": src, "categoryId": e.incomeCat(),
		"incomeKind": "regular", "frequency": "weekly", "weekday": 1, "startDate": start,
	})
}

func (e *recEnv) dashboard() recDashboard {
	e.t.Helper()
	return decodeInto[recDashboard](e.t, e.a("GET", "/dashboard", nil), 200)
}

func TestRecurringIncomeBarExpectedAndReceived(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	r := e.incomeRule(src.ID, 10000, "2026-12-21")
	e.recCreate(recMonthly(src.ID, e.expenseCat(), 20, "2026-12-20"))

	bar := e.dashboard().IncomeBar
	budWantMoney(t, "expected", bar.Expected, 20000)
	budWantMoney(t, "received", bar.Received, 0)
	budWantMoney(t, "capacity", bar.Capacity, 20000)

	e.goTo("2026-12-21")
	e.wantPosted(2)
	bar = e.dashboard().IncomeBar
	budWantMoney(t, "expected after post", bar.Expected, 10000)
	budWantMoney(t, "received after post", bar.Received, 10000)
	budWantMoney(t, "capacity after post", bar.Capacity, 20000)
	budWantMoney(t, "spent after post", bar.Spent, 1399)
	budWantMoney(t, "remaining after post", bar.Remaining, 20000-1399)

	e.recPause(r.ID)
	bar = e.dashboard().IncomeBar
	budWantMoney(t, "expected when paused", bar.Expected, 0)
}

func TestRecurringIncomeBarCountsBackfilledAsReceived(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.incomeRule(e.bank().ID, 10000, "2026-12-14")
	bar := e.dashboard().IncomeBar
	budWantMoney(t, "received", bar.Received, 10000)
	budWantMoney(t, "expected", bar.Expected, 20000)
}

func TestRecurringDashboardUpcomingNextSevenDays(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	cat := e.expenseCat()
	e.recCreate(recMonthly(src.ID, cat, 15, "2026-12-15"))
	e.recCreate(recMonthly(src.ID, cat, 20, "2026-12-20"))
	e.recCreate(recMonthly(src.ID, cat, 21, "2026-12-21"))

	var dates []string
	for _, u := range e.dashboard().UpcomingRecurring {
		dates = append(dates, u.Date)
	}
	recWantDates(t, "dashboard upcoming", dates, "2026-12-15", "2026-12-20")
}

func TestRecurringJobRequiresSecret(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 14, "2026-12-14"))

	cases := map[string]map[string]string{
		"no header":    nil,
		"wrong secret": {"X-Job-Secret": "wrong-secret-wrong-secret-wrong-secret"},
		"empty secret": {"X-Job-Secret": ""},
		"bearer only":  {"Authorization": "Bearer " + e.tokA},
	}
	for name, hdr := range cases {
		t.Run(name, func(t *testing.T) {
			r, err := e.jobCall(hdr)
			if err != nil {
				t.Fatal(err)
			}
			wantProblem(t, r, 401)
		})
	}

	r, err := e.jobCall(map[string]string{"X-Job-Secret": recSecret})
	if err != nil {
		t.Fatal(err)
	}
	res := decodeInto[recJobResult](t, r, 200)
	if res.TransactionsPosted != 0 {
		t.Fatalf("result = %+v", res)
	}
}

func TestRecurringJobDisabledWithoutConfiguredSecret(t *testing.T) {
	t.Parallel()
	e := newRecEnv(t, nil)
	for name, hdr := range map[string]map[string]string{
		"no header":     nil,
		"some header":   {"X-Job-Secret": recSecret},
		"empty header":  {"X-Job-Secret": ""},
		"bearer header": {"Authorization": "Bearer " + e.tokA},
	} {
		t.Run(name, func(t *testing.T) {
			r, err := e.jobCall(hdr)
			if err != nil {
				t.Fatal(err)
			}
			wantProblem(t, r, 401)
		})
	}
}

func TestRecurringJobPostsForAllUsers(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	ra := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-15"))
	bs := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B", "kind": "bank"}), 201)
	rb := decodeInto[recRule](t, e.b("POST", "/recurring", recMonthly(bs.ID, e.categoryID(e.userB, "expense").String(), 15, "2026-12-15")), 201)

	e.goTo("2026-12-15")
	res := e.runJob()
	if res.TransactionsPosted != 2 || res.RulesProcessed < 2 {
		t.Fatalf("result = %+v", res)
	}
	if len(e.ruleTxs(ra.ID)) != 1 {
		t.Fatal("user A rule not posted")
	}
	txsB := decodeInto[struct {
		Items []recTx `json:"items"`
	}](t, e.b("GET", "/transactions", nil), 200).Items
	if len(txsB) != 1 || txsB[0].RecurringRuleID == nil || *txsB[0].RecurringRuleID != rb.ID {
		t.Fatalf("user B txs = %+v", txsB)
	}
}

func TestRecurringJobConcurrentRunsPostEachOccurrenceOnce(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(map[string]any{
		"type": "expense", "amount": eur(300), "sourceId": e.bank().ID, "categoryId": e.expenseCat(),
		"frequency": "daily", "startDate": "2026-12-14",
	})
	e.goTo("2026-12-17")

	const workers = 5
	var wg sync.WaitGroup
	results := make([]reply, workers)
	errs := make([]error, workers)
	for i := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[i], errs[i] = e.jobCall(map[string]string{"X-Job-Secret": recSecret})
		}()
	}
	wg.Wait()

	total := 0
	for i := range workers {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		wantStatus(t, results[i], 200)
		var res recJobResult
		if err := json.Unmarshal(results[i].body, &res); err != nil {
			t.Fatal(err)
		}
		total += res.TransactionsPosted
	}
	if total != 3 {
		t.Fatalf("sum of transactionsPosted = %d, want 3", total)
	}
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17")
}

func TestRecurringCreateRequiresAuth(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	body, _ := json.Marshal(recMonthly(e.bank().ID, e.expenseCat(), 15, "2026-12-15"))
	rq, err := http.NewRequest("POST", e.srv.URL+"/recurring", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	rq.Header.Set("Content-Type", "application/json")
	resp, err := e.client.Do(rq)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("status = %d, want 401", resp.StatusCode)
	}
}

func TestRecurringArchivedCategoryHoldsPostingUntilRestored(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	custom := e.createCategory("Gym", "expense")
	r := e.recCreate(recMonthly(e.bank().ID, custom.ID, 15, "2026-12-15"))
	e.txArchiveCategory(custom.ID)

	e.goTo("2026-12-16")
	e.wantPosted(0)
	recWantNext(t, e.recGet(r.ID), "2026-12-15")
	if len(e.ruleTxs(r.ID)) != 0 {
		t.Fatal("posted onto an archived category")
	}
}

func TestRecurringUpdateOntoArchivedReferencesIsConflict(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 20, "2026-12-20"))
	closed := e.create("Old", "bank", nil)
	e.txArchiveSource(closed.ID)
	wantProblem(t, e.a("PATCH", "/recurring/"+r.ID, map[string]any{"sourceId": closed.ID}), 409)

	custom := e.createCategory("Gym", "expense")
	e.txArchiveCategory(custom.ID)
	wantProblem(t, e.a("PATCH", "/recurring/"+r.ID, map[string]any{"categoryId": custom.ID}), 409)
}

func TestRecurringScheduleChangeKeepsHeldOccurrencesDue(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	r := e.recCreate(recMonthly(src.ID, e.expenseCat(), 15, "2026-12-15"))
	e.txArchiveSource(src.ID)
	e.goTo("2027-01-16")
	e.wantPosted(0)

	recWantNext(t, e.recPatch(r.ID, map[string]any{"dayOfMonth": 20}), "2026-12-15")
	wantStatus(t, e.a("POST", "/sources/"+src.ID+"/unarchive", nil), 200)
	e.wantPosted(1)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-20")
	recWantNext(t, e.recGet(r.ID), "2027-01-20")
}

func TestRecurringExpectedIncomeIncludesHeldOccurrences(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank()
	e.incomeRule(src.ID, 10000, "2026-12-14")
	e.txArchiveSource(src.ID)
	e.goTo("2026-12-22")
	e.wantPosted(0)

	bar := e.dashboard().IncomeBar
	budWantMoney(t, "received", bar.Received, 10000)
	budWantMoney(t, "expected", bar.Expected, 20000)
}

func TestRecurringUpcomingHonoursInterval(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	e.recCreate(map[string]any{
		"type": "expense", "amount": eur(500), "sourceId": e.bank().ID, "categoryId": e.expenseCat(),
		"frequency": "weekly", "interval": 2, "weekday": 1, "startDate": "2026-12-14",
	})
	if got, want := e.upcomingDates("?days=30"), []string{"2026-12-28", "2027-01-11"}; !slices.Equal(got, want) {
		t.Fatalf("upcoming = %v, want %v", got, want)
	}
}

func TestRecurringRejectsOversizedInterval(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	src := e.bank().ID
	for _, interval := range []int64{1001, 2147483648, 4294967297} {
		body := recMonthly(src, e.expenseCat(), 15, "2026-12-15")
		body["interval"] = interval
		wantProblem(t, e.a("POST", "/recurring", body), 400)
	}
	r := e.recCreate(recMonthly(src, e.expenseCat(), 15, "2026-12-15"))
	wantProblem(t, e.a("PATCH", "/recurring/"+r.ID, map[string]any{"interval": 4294967297}), 400)
}

func TestRecurringExtendingAnEndedRuleDoesNotBackPost(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	body := recMonthly(e.bank().ID, e.expenseCat(), 1, "2026-12-01")
	body["endDate"] = "2026-12-01"
	r := e.recCreate(body)
	recWantDates(t, "backfill", e.ruleTxDates(r.ID), "2026-12-01")

	e.goTo("2027-03-15")
	e.wantPosted(0)
	recWantNext(t, e.recPatch(r.ID, map[string]any{"endDate": "2027-12-31"}), "2027-04-01")
	e.wantPosted(0)
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-01")
}

func TestRecurringScheduleChangeOntoTodayPostsToday(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 20, "2026-12-20"))
	e.goTo("2026-12-15")
	e.wantPosted(0)

	recWantNext(t, e.recPatch(r.ID, map[string]any{"dayOfMonth": 15}), "2027-01-15")
	recWantDates(t, "dates", e.ruleTxDates(r.ID), "2026-12-15")
}

func TestRecurringScheduleChangeDoesNotRepostDeletedToday(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	r := e.recCreate(recMonthly(e.bank().ID, e.expenseCat(), 14, "2026-12-14"))
	txs := e.ruleTxs(r.ID)
	if len(txs) != 1 {
		t.Fatalf("posted %d, want today's occurrence", len(txs))
	}
	wantStatus(t, e.a("DELETE", "/transactions/"+txs[0].ID, nil), 204)

	recWantNext(t, e.recPatch(r.ID, map[string]any{"interval": 2}), "2027-02-14")
	if got := e.ruleTxs(r.ID); len(got) != 0 {
		t.Fatalf("deleted occurrence re-posted: %v", got)
	}
}
