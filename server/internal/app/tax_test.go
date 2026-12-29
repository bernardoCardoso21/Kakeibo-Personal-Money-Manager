package app_test

import (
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
