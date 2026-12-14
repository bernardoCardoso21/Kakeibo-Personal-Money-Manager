package app_test

import (
	"net/http"
	"sync"
	"testing"
	"time"
)

type glGoal struct {
	ID               string      `json:"id"`
	Name             string      `json:"name"`
	Target           srcMoney    `json:"target"`
	Saved            srcMoney    `json:"saved"`
	Remaining        srcMoney    `json:"remaining"`
	Percent          float64     `json:"percent"`
	Deadline         *string     `json:"deadline"`
	RequiredPerMonth *srcMoney   `json:"requiredPerMonth"`
	Color            string      `json:"color"`
	Icon             string      `json:"icon"`
	ArchivedAt       *time.Time  `json:"archivedAt"`
	CreatedAt        time.Time   `json:"createdAt"`
	UpdatedAt        time.Time   `json:"updatedAt"`
	Contributions    []glContrib `json:"contributions"`
}

type glContrib struct {
	ID        string   `json:"id"`
	GoalID    string   `json:"goalId"`
	Amount    srcMoney `json:"amount"`
	Date      string   `json:"date"`
	Note      string   `json:"note"`
	CreatedAt string   `json:"createdAt"`
}

type glList struct {
	Items []glGoal `json:"items"`
}

func (e *srcEnv) glCreate(name string, target int64, deadline string) glGoal {
	e.t.Helper()
	body := map[string]any{"name": name, "target": eur(target)}
	if deadline != "" {
		body["deadline"] = deadline
	}
	return decodeInto[glGoal](e.t, e.a("POST", "/goals", body), 201)
}

func (e *srcEnv) glGet(id string) glGoal {
	e.t.Helper()
	return decodeInto[glGoal](e.t, e.a("GET", "/goals/"+id, nil), 200)
}

func (e *srcEnv) glContribute(id string, amount int64) glContrib {
	e.t.Helper()
	return decodeInto[glContrib](e.t, e.a("POST", "/goals/"+id+"/contributions", map[string]any{"amount": eur(amount)}), 201)
}

func (e *srcEnv) glDash(user string) budDashboard {
	e.t.Helper()
	if user == "b" {
		return decodeInto[budDashboard](e.t, e.b("GET", "/dashboard", nil), 200)
	}
	return decodeInto[budDashboard](e.t, e.a("GET", "/dashboard", nil), 200)
}

func glWantMoney(t *testing.T, what string, got srcMoney, want int64) {
	t.Helper()
	if got.AmountCents != want || got.Currency != "EUR" {
		t.Fatalf("%s = %+v, want %d EUR", what, got, want)
	}
}

func TestGoalsAcceptanceJapanMove(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Japan move", 500000, "2027-04-01")
	glWantMoney(t, "initial saved", g.Saved, 0)
	glWantMoney(t, "initial remaining", g.Remaining, 500000)

	c := e.glContribute(g.ID, 100000)
	if c.GoalID != g.ID || c.Date != "2026-12-14" {
		t.Fatalf("contribution = %+v", c)
	}
	got := e.glGet(g.ID)
	glWantMoney(t, "saved", got.Saved, 100000)
	glWantMoney(t, "remaining", got.Remaining, 400000)
	if got.Percent != 20 {
		t.Fatalf("percent = %v, want 20", got.Percent)
	}
	if got.RequiredPerMonth == nil {
		t.Fatalf("requiredPerMonth missing")
	}
	glWantMoney(t, "requiredPerMonth", *got.RequiredPerMonth, 80000)
	if got.Deadline == nil || *got.Deadline != "2027-04-01" {
		t.Fatalf("deadline = %v", got.Deadline)
	}
}

func TestGoalsRequiredPerMonthCeil(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Odd", 100000, "2027-04-01")
	got := e.glGet(g.ID)
	if got.RequiredPerMonth == nil {
		t.Fatalf("requiredPerMonth missing")
	}
	glWantMoney(t, "requiredPerMonth", *got.RequiredPerMonth, 20000)
	e.glContribute(g.ID, 1)
	got = e.glGet(g.ID)
	glWantMoney(t, "requiredPerMonth ceil", *got.RequiredPerMonth, 20000)
}

func TestGoalsNoDeadlineNoRequiredPerMonth(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Open", 100000, "")
	if g.RequiredPerMonth != nil || g.Deadline != nil {
		t.Fatalf("goal = %+v", g)
	}
	r := e.a("GET", "/goals/"+g.ID, nil)
	wantStatus(t, r, 200)
	got := decodeInto[glGoal](t, r, 200)
	if got.RequiredPerMonth != nil {
		t.Fatalf("requiredPerMonth = %+v, want absent", got.RequiredPerMonth)
	}
}

func TestGoalsCreateDefaultsAndFields(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Plain", 1000, "")
	if g.ID == "" || g.Name != "Plain" || g.Color == "" || g.Icon == "" || g.ArchivedAt != nil {
		t.Fatalf("goal = %+v", g)
	}
	glWantMoney(t, "target", g.Target, 1000)
	r := e.a("POST", "/goals", map[string]any{"name": "Custom", "target": eur(1000), "color": "#112233", "icon": "plane"})
	c := decodeInto[glGoal](t, r, 201)
	if c.Color != "#112233" || c.Icon != "plane" {
		t.Fatalf("custom = %+v", c)
	}
}

func TestGoalsListAndGet(t *testing.T) {
	e := newSrcEnvDefault(t)
	empty := decodeInto[glList](t, e.a("GET", "/goals", nil), 200)
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("empty = %+v", empty)
	}
	g1 := e.glCreate("One", 1000, "")
	g2 := e.glCreate("Two", 2000, "")
	e.glContribute(g1.ID, 300)
	l := decodeInto[glList](t, e.a("GET", "/goals", nil), 200)
	if len(l.Items) != 2 {
		t.Fatalf("items = %+v", l.Items)
	}
	for _, it := range l.Items {
		switch it.ID {
		case g1.ID:
			glWantMoney(t, "g1 saved", it.Saved, 300)
		case g2.ID:
			glWantMoney(t, "g2 saved", it.Saved, 0)
		default:
			t.Fatalf("unexpected goal %s", it.ID)
		}
	}
	d := e.glGet(g1.ID)
	if len(d.Contributions) != 1 || d.Contributions[0].Amount.AmountCents != 300 {
		t.Fatalf("detail contributions = %+v", d.Contributions)
	}
	wantProblem(t, e.a("GET", "/goals/00000000-0000-0000-0000-000000000001", nil), 404)
}

func TestGoalsListExcludesArchivedByDefault(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Old", 1000, "")
	e.glCreate("New", 1000, "")
	decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"archived": true}), 200)
	l := decodeInto[glList](t, e.a("GET", "/goals", nil), 200)
	if len(l.Items) != 1 || l.Items[0].Name != "New" {
		t.Fatalf("default list = %+v", l.Items)
	}
	l = decodeInto[glList](t, e.a("GET", "/goals?includeArchived=true", nil), 200)
	if len(l.Items) != 2 {
		t.Fatalf("includeArchived list = %+v", l.Items)
	}
}

func TestGoalsPatch(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 1000, "2027-04-01")

	p := decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"name": "Big trip", "target": eur(5000)}), 200)
	if p.Name != "Big trip" {
		t.Fatalf("name = %q", p.Name)
	}
	glWantMoney(t, "target", p.Target, 5000)
	if p.Deadline == nil || *p.Deadline != "2027-04-01" {
		t.Fatalf("deadline changed: %v", p.Deadline)
	}

	p = decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, `{"deadline":null}`), 200)
	if p.Deadline != nil || p.RequiredPerMonth != nil {
		t.Fatalf("deadline not removed: %+v", p)
	}
	if got := e.glGet(g.ID); got.Deadline != nil {
		t.Fatalf("deadline persisted: %v", got.Deadline)
	}

	p = decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"deadline": "2027-06-30"}), 200)
	if p.Deadline == nil || *p.Deadline != "2027-06-30" {
		t.Fatalf("deadline = %v", p.Deadline)
	}

	p = decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"archived": true}), 200)
	if p.ArchivedAt == nil {
		t.Fatalf("archivedAt not set")
	}
	p = decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"archived": false}), 200)
	if p.ArchivedAt != nil {
		t.Fatalf("archivedAt not cleared")
	}
}

func TestGoalsPatchErrors(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 1000, "")
	wantProblem(t, e.a("PATCH", "/goals/"+g.ID, map[string]any{}), 400)
	wantProblem(t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"name": ""}), 400)
	wantProblem(t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"target": eur(0)}), 400)
	wantProblem(t, e.a("PATCH", "/goals/00000000-0000-0000-0000-000000000001", map[string]any{"name": "x"}), 404)
}

func TestGoalsDeleteRemovesContributions(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 1000, "")
	e.glContribute(g.ID, 100)
	e.glContribute(g.ID, 200)
	wantStatus(t, e.a("DELETE", "/goals/"+g.ID, nil), 204)
	wantProblem(t, e.a("GET", "/goals/"+g.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/goals/"+g.ID, nil), 404)
	var n int
	if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM goal_contributions`).Scan(&n); err == nil && n != 0 {
		t.Fatalf("contributions remain: %d", n)
	}
	glWantMoney(t, "allocated", e.glDash("a").AllocatedToGoals, 0)
}

func TestGoalsCreateValidation(t *testing.T) {
	e := newSrcEnvDefault(t)
	cases := map[string]map[string]any{
		"empty name":      {"name": "", "target": eur(1000)},
		"missing name":    {"target": eur(1000)},
		"zero target":     {"name": "x", "target": eur(0)},
		"negative target": {"name": "x", "target": eur(-5)},
		"missing target":  {"name": "x"},
		"usd":             {"name": "x", "target": srcMoney{AmountCents: 1000, Currency: "USD"}},
		"huge target":     {"name": "x", "target": eur(1_000_000_000_000_001)},
		"bad deadline":    {"name": "x", "target": eur(1000), "deadline": "nope"},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/goals", body), 400)
		})
	}
	if l := decodeInto[glList](t, e.a("GET", "/goals", nil), 200); len(l.Items) != 0 {
		t.Fatalf("goals created despite 400: %+v", l.Items)
	}
}

func TestGoalsContributionDateDefaultsAndExplicit(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	c := e.glContribute(g.ID, 500)
	if c.Date != "2026-12-14" {
		t.Fatalf("default date = %q", c.Date)
	}
	r := e.a("POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(700), "date": "2026-11-01", "note": "gift"})
	c2 := decodeInto[glContrib](t, r, 201)
	if c2.Date != "2026-11-01" || c2.Note != "gift" || c2.ID == "" {
		t.Fatalf("explicit = %+v", c2)
	}
}

func TestGoalsContributionDateUsesAppTimezone(t *testing.T) {
	loc, err := time.LoadLocation("Pacific/Auckland")
	if err != nil {
		t.Skip("tzdata unavailable")
	}
	e := newSrcEnv(t, time.Date(2026, 12, 14, 20, 0, 0, 0, time.UTC), loc)
	g := e.glCreate("Trip", 100000, "")
	c := e.glContribute(g.ID, 500)
	if c.Date != "2026-12-15" {
		t.Fatalf("date = %q, want 2026-12-15 in app timezone", c.Date)
	}
}

func TestGoalsContributionValidation(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	path := "/goals/" + g.ID + "/contributions"
	wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(0)}), 400)
	wantProblem(t, e.a("POST", path, map[string]any{}), 400)
	wantProblem(t, e.a("POST", path, map[string]any{"amount": srcMoney{AmountCents: 100, Currency: "USD"}}), 400)
	wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(1_000_000_000_000_001)}), 400)
	wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(-1_000_000_000_000_001)}), 400)
	wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(100), "date": "garbage"}), 400)
	wantProblem(t, e.a("POST", "/goals/00000000-0000-0000-0000-000000000001/contributions", map[string]any{"amount": eur(100)}), 404)
	if got := e.glGet(g.ID); got.Saved.AmountCents != 0 || len(got.Contributions) != 0 {
		t.Fatalf("invalid contributions stored: %+v", got)
	}
}

func TestGoalsWithdrawalAndGuard(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	e.glContribute(g.ID, 10000)
	w := e.glContribute(g.ID, -4000)
	if w.Amount.AmountCents != -4000 {
		t.Fatalf("withdrawal = %+v", w)
	}
	glWantMoney(t, "saved", e.glGet(g.ID).Saved, 6000)

	wantProblem(t, e.a("POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(-6001)}), 409)
	glWantMoney(t, "saved after rejected", e.glGet(g.ID).Saved, 6000)

	e.glContribute(g.ID, -6000)
	got := e.glGet(g.ID)
	glWantMoney(t, "saved at zero", got.Saved, 0)
	if got.Percent != 0 {
		t.Fatalf("percent = %v", got.Percent)
	}
	wantProblem(t, e.a("POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(-1)}), 409)
}

func TestGoalsDeleteContribution(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	c1 := e.glContribute(g.ID, 10000)
	w := e.glContribute(g.ID, -8000)
	c2 := e.glContribute(g.ID, 1000)

	wantProblem(t, e.a("DELETE", "/goals/"+g.ID+"/contributions/"+c1.ID, nil), 409)
	glWantMoney(t, "saved unchanged", e.glGet(g.ID).Saved, 3000)

	wantStatus(t, e.a("DELETE", "/goals/"+g.ID+"/contributions/"+w.ID, nil), 204)
	glWantMoney(t, "saved after deleting withdrawal", e.glGet(g.ID).Saved, 11000)

	wantStatus(t, e.a("DELETE", "/goals/"+g.ID+"/contributions/"+c2.ID, nil), 204)
	glWantMoney(t, "saved after deleting positive", e.glGet(g.ID).Saved, 10000)
	if n := len(e.glGet(g.ID).Contributions); n != 1 {
		t.Fatalf("contributions = %d, want 1", n)
	}

	wantProblem(t, e.a("DELETE", "/goals/"+g.ID+"/contributions/"+c2.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/goals/"+g.ID+"/contributions/00000000-0000-0000-0000-000000000001", nil), 404)
}

func TestGoalsDeleteContributionOfOtherGoalIs404(t *testing.T) {
	e := newSrcEnvDefault(t)
	g1 := e.glCreate("One", 100000, "")
	g2 := e.glCreate("Two", 100000, "")
	c := e.glContribute(g1.ID, 500)
	wantProblem(t, e.a("DELETE", "/goals/"+g2.ID+"/contributions/"+c.ID, nil), 404)
	glWantMoney(t, "g1 saved", e.glGet(g1.ID).Saved, 500)
}

func TestGoalsArchivedRejectsContributionAllowsWithdrawal(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	e.glContribute(g.ID, 5000)
	decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"archived": true}), 200)

	wantProblem(t, e.a("POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(100)}), 409)
	e.glContribute(g.ID, -2000)
	glWantMoney(t, "saved", e.glGet(g.ID).Saved, 3000)
}

func TestGoalsPercentNotCappedRemainingFloorsAtZero(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Small", 10000, "")
	e.glContribute(g.ID, 15000)
	got := e.glGet(g.ID)
	glWantMoney(t, "saved", got.Saved, 15000)
	glWantMoney(t, "remaining", got.Remaining, 0)
	if got.Percent != 150 {
		t.Fatalf("percent = %v, want 150", got.Percent)
	}
}

func TestGoalsDashboardAllocatedAndFreeMoney(t *testing.T) {
	e := newSrcEnvDefault(t)
	e.create("Bank", "bank", cents(100000))
	d := e.glDash("a")
	glWantMoney(t, "allocated empty", d.AllocatedToGoals, 0)
	glWantMoney(t, "free empty", d.FreeMoney, 100000)

	g1 := e.glCreate("One", 500000, "")
	g2 := e.glCreate("Two", 500000, "")
	e.glContribute(g1.ID, 30000)
	e.glContribute(g2.ID, 20000)
	e.glContribute(g2.ID, -5000)
	d = e.glDash("a")
	glWantMoney(t, "net worth", d.NetWorth, 100000)
	glWantMoney(t, "allocated", d.AllocatedToGoals, 45000)
	glWantMoney(t, "free", d.FreeMoney, 55000)
}

func TestGoalsDashboardIncludesArchivedAndGoesNegative(t *testing.T) {
	e := newSrcEnvDefault(t)
	e.create("Bank", "bank", cents(10000))
	g := e.glCreate("Big", 5000000, "")
	e.glContribute(g.ID, 25000)
	decodeInto[glGoal](t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"archived": true}), 200)
	d := e.glDash("a")
	glWantMoney(t, "allocated incl archived", d.AllocatedToGoals, 25000)
	glWantMoney(t, "free negative", d.FreeMoney, -15000)
}

func TestGoalsIsolation(t *testing.T) {
	e := newSrcEnvDefault(t)
	e.create("Bank", "bank", cents(100000))
	g := e.glCreate("Mine", 100000, "")
	c := e.glContribute(g.ID, 4000)

	if l := decodeInto[glList](t, e.b("GET", "/goals?includeArchived=true", nil), 200); len(l.Items) != 0 {
		t.Fatalf("B sees A's goals: %+v", l.Items)
	}
	wantProblem(t, e.b("GET", "/goals/"+g.ID, nil), 404)
	wantProblem(t, e.b("PATCH", "/goals/"+g.ID, map[string]any{"name": "hijack"}), 404)
	wantProblem(t, e.b("POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(100)}), 404)
	wantProblem(t, e.b("DELETE", "/goals/"+g.ID+"/contributions/"+c.ID, nil), 404)
	wantProblem(t, e.b("DELETE", "/goals/"+g.ID, nil), 404)

	got := e.glGet(g.ID)
	if got.Name != "Mine" || len(got.Contributions) != 1 {
		t.Fatalf("A's goal modified: %+v", got)
	}
	glWantMoney(t, "A allocated", e.glDash("a").AllocatedToGoals, 4000)
	glWantMoney(t, "B allocated", e.glDash("b").AllocatedToGoals, 0)
	glWantMoney(t, "B free", e.glDash("b").FreeMoney, 0)
}

func TestGoalsRequireAuth(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Mine", 100000, "")
	c := e.glContribute(g.ID, 100)
	id := "/goals/" + g.ID
	calls := []struct {
		method, path string
		body         any
	}{
		{"GET", "/goals", nil},
		{"POST", "/goals", map[string]any{"name": "x", "target": eur(1)}},
		{"GET", id, nil},
		{"PATCH", id, map[string]any{"name": "x"}},
		{"DELETE", id, nil},
		{"POST", id + "/contributions", map[string]any{"amount": eur(1)}},
		{"DELETE", id + "/contributions/" + c.ID, nil},
	}
	for _, c := range calls {
		t.Run(c.method+" "+c.path, func(t *testing.T) {
			wantProblem(t, e.req("", c.method, c.path, c.body), 401)
		})
	}
}

func TestGoalsConcurrentWithdrawals(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 500000, "")
	e.glContribute(g.ID, 100000)

	const n = 5
	statuses := make([]int, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := e.req(e.tokA, "POST", "/goals/"+g.ID+"/contributions", map[string]any{"amount": eur(-60000)})
			statuses[i] = r.StatusCode
		}()
	}
	wg.Wait()

	ok, conflict := 0, 0
	for _, s := range statuses {
		switch s {
		case http.StatusCreated:
			ok++
		case http.StatusConflict:
			conflict++
		}
	}
	if ok != 1 || conflict != n-1 {
		t.Fatalf("statuses = %v, want exactly one 201 and %d 409", statuses, n-1)
	}
	got := e.glGet(g.ID)
	glWantMoney(t, "saved", got.Saved, 40000)
	if len(got.Contributions) != 2 {
		t.Fatalf("contributions = %d, want 2", len(got.Contributions))
	}
}
