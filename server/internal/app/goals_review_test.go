package app_test

import "testing"

func TestGoalsDatesOutsideSupportedYearsAreRejected(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	path := "/goals/" + g.ID + "/contributions"
	for _, d := range []string{"0000-01-01", "10000-01-01"} {
		wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(100), "date": d}), 400)
		wantProblem(t, e.a("POST", "/goals", map[string]any{"name": "x", "target": eur(1000), "deadline": d}), 400)
		wantProblem(t, e.a("PATCH", "/goals/"+g.ID, map[string]any{"deadline": d}), 400)
	}
	if got := e.glGet(g.ID); got.Saved.AmountCents != 0 || len(got.Contributions) != 0 {
		t.Fatalf("invalid contributions stored: %+v", got)
	}
}

func TestGoalsSavedTotalIsBounded(t *testing.T) {
	e := newSrcEnvDefault(t)
	g := e.glCreate("Trip", 100000, "")
	path := "/goals/" + g.ID + "/contributions"
	e.glContribute(g.ID, 1_000_000_000_000_000)
	wantProblem(t, e.a("POST", path, map[string]any{"amount": eur(1)}), 409)
	glWantMoney(t, "saved", e.glGet(g.ID).Saved, 1_000_000_000_000_000)
	e.glContribute(g.ID, -1)
	e.glContribute(g.ID, 1)
}
