package app_test

import (
	"strings"
	"testing"
	"time"
)

type catCategory struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Color      string     `json:"color"`
	Icon       string     `json:"icon"`
	IsSystem   bool       `json:"isSystem"`
	SortOrder  int        `json:"sortOrder"`
	ArchivedAt *time.Time `json:"archivedAt"`
}

type catList struct {
	Items []catCategory `json:"items"`
}

func (e *srcEnv) listCategories(query string) []catCategory {
	e.t.Helper()
	return decodeInto[catList](e.t, e.a("GET", "/categories"+query, nil), 200).Items
}

func (e *srcEnv) createCategory(name, kind string) catCategory {
	e.t.Helper()
	return decodeInto[catCategory](e.t, e.a("POST", "/categories", map[string]any{"name": name, "kind": kind}), 201)
}

func (e *srcEnv) categoryNamed(name string) catCategory {
	e.t.Helper()
	for _, c := range e.listCategories("?includeArchived=true") {
		if c.Name == name {
			return c
		}
	}
	e.t.Fatalf("category %q not found", name)
	return catCategory{}
}

func names(cs []catCategory) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Name
	}
	return strings.Join(out, ",")
}

func TestListCategoriesSeeded(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)

	all := e.listCategories("")
	const want = "Food,TCGs,Trips,Subscriptions,Health,Utilities,Other,Salary,Cardmarket sales,Metafy,Other income"
	if got := names(all); got != want {
		t.Fatalf("names = %s, want %s", got, want)
	}
	for _, c := range all {
		if !c.IsSystem || c.ArchivedAt != nil || c.Color == "" || c.Icon == "" || c.ID == "" {
			t.Errorf("seeded category %+v", c)
		}
	}
	if got := names(e.listCategories("?kind=income")); got != "Salary,Cardmarket sales,Metafy,Other income" {
		t.Errorf("income = %s", got)
	}
	if got := names(e.listCategories("?kind=expense")); !strings.HasPrefix(got, "Food,") || strings.Contains(got, "Salary") {
		t.Errorf("expense = %s", got)
	}
	wantProblem(t, e.a("GET", "/categories?kind=gift", nil), 400)
}

func TestCreateCategory(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)

	gym := decodeInto[catCategory](t, e.a("POST", "/categories", map[string]any{"name": "  Gym  ", "kind": "expense"}), 201)
	if gym.Name != "Gym" || gym.Kind != "expense" || gym.IsSystem || gym.ArchivedAt != nil {
		t.Fatalf("gym = %+v", gym)
	}
	if gym.Color == "" || gym.Icon == "" {
		t.Errorf("defaults missing: %+v", gym)
	}
	if got := names(e.listCategories("?kind=expense")); !strings.HasSuffix(got, ",Utilities,Gym,Other") {
		t.Errorf("new category should sort after the others but before Other, got %s", got)
	}
	e.createCategory("Volley", "expense")
	if got := names(e.listCategories("?kind=expense")); !strings.HasSuffix(got, ",Gym,Volley,Other") {
		t.Errorf("second new category should follow the first, before Other, got %s", got)
	}
	e.createCategory("Bonus", "income")
	if got := names(e.listCategories("?kind=income")); !strings.HasSuffix(got, ",Metafy,Bonus,Other income") {
		t.Errorf("new income category should sort before Other income, got %s", got)
	}

	vb := decodeInto[catCategory](t, e.a("POST", "/categories",
		map[string]any{"name": "Volleyball", "kind": "expense", "color": "#123456", "icon": "ball", "sortOrder": 15}), 201)
	if vb.Color != "#123456" || vb.Icon != "ball" || vb.SortOrder != 15 {
		t.Errorf("volleyball = %+v", vb)
	}
	if got := names(e.listCategories("?kind=expense")); !strings.HasPrefix(got, "Food,Volleyball,TCGs") {
		t.Errorf("explicit sortOrder ignored: %s", got)
	}
}

func TestCreateCategoryValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	for name, body := range map[string]any{
		"blank name":    map[string]any{"name": "   ", "kind": "expense"},
		"empty name":    map[string]any{"name": "", "kind": "expense"},
		"long name":     map[string]any{"name": strings.Repeat("x", 61), "kind": "expense"},
		"unknown kind":  map[string]any{"name": "Gym", "kind": "gift"},
		"missing kind":  map[string]any{"name": "Gym"},
		"empty colour":  map[string]any{"name": "Gym", "kind": "expense", "color": ""},
		"long icon":     map[string]any{"name": "Gym", "kind": "expense", "icon": strings.Repeat("i", 65)},
		"malformed":     `{"name":`,
		"type mismatch": map[string]any{"name": 5, "kind": "expense"},
	} {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/categories", body), 400)
		})
	}
}

func TestCategoryNamesAreUniquePerKind(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)

	wantProblem(t, e.a("POST", "/categories", map[string]any{"name": "food", "kind": "expense"}), 409)
	wantProblem(t, e.a("POST", "/categories", map[string]any{"name": " FOOD ", "kind": "expense"}), 409)
	e.createCategory("Food", "income")

	gym := e.createCategory("Gym", "expense")
	wantProblem(t, e.a("PATCH", "/categories/"+gym.ID, map[string]any{"name": "TCGs"}), 409)
	wantStatus(t, e.a("PATCH", "/categories/"+gym.ID, map[string]any{"name": "gym"}), 200)

	wantStatus(t, e.a("POST", "/categories/"+gym.ID+"/archive", nil), 200)
	again := e.createCategory("Gym", "expense")
	if again.ID == gym.ID {
		t.Fatal("expected a new category")
	}

	wantStatus(t, e.b("POST", "/categories", map[string]any{"name": "Gym", "kind": "expense"}), 201)
}

func TestUpdateCategory(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	food := e.categoryNamed("Food")

	got := decodeInto[catCategory](t, e.a("PATCH", "/categories/"+food.ID,
		map[string]any{"name": " Groceries ", "color": "#000000", "icon": "cart", "sortOrder": 5}), 200)
	if got.Name != "Groceries" || got.Color != "#000000" || got.Icon != "cart" || got.SortOrder != 5 {
		t.Fatalf("updated = %+v", got)
	}
	if !got.IsSystem || got.Kind != "expense" || got.ID != food.ID {
		t.Errorf("system flag, kind or id changed: %+v", got)
	}

	only := decodeInto[catCategory](t, e.a("PATCH", "/categories/"+food.ID, map[string]any{"color": "#ffffff"}), 200)
	if only.Name != "Groceries" || only.Icon != "cart" || only.Color != "#ffffff" {
		t.Errorf("partial update touched other fields: %+v", only)
	}

	wantProblem(t, e.a("PATCH", "/categories/"+food.ID, map[string]any{}), 400)
	wantProblem(t, e.a("PATCH", "/categories/"+food.ID, map[string]any{"name": "  "}), 400)
	wantProblem(t, e.a("PATCH", "/categories/"+food.ID, map[string]any{"color": ""}), 400)
	wantProblem(t, e.a("PATCH", "/categories/00000000-0000-4000-8000-000000000000", map[string]any{"name": "X"}), 404)
	wantProblem(t, e.a("PATCH", "/categories/not-a-uuid", map[string]any{"name": "X"}), 400)
}

func TestSystemCategoriesCannotBeDeleted(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	food := e.categoryNamed("Food")
	wantProblem(t, e.a("DELETE", "/categories/"+food.ID, nil), 405)
	e.categoryNamed("Food")
}

func TestArchiveCategory(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	trips := e.createCategory("Trips abroad", "expense")

	first := decodeInto[catCategory](t, e.a("POST", "/categories/"+trips.ID+"/archive", nil), 200)
	if first.ArchivedAt == nil {
		t.Fatalf("archivedAt not set: %+v", first)
	}
	e.clock.Advance(time.Minute)
	second := decodeInto[catCategory](t, e.a("POST", "/categories/"+trips.ID+"/archive", nil), 200)
	if second.ArchivedAt == nil || !second.ArchivedAt.Equal(*first.ArchivedAt) {
		t.Errorf("archiving twice changed archivedAt: %v then %v", first.ArchivedAt, second.ArchivedAt)
	}

	if strings.Contains(names(e.listCategories("")), "Trips abroad") {
		t.Error("archived category listed by default")
	}
	if !strings.Contains(names(e.listCategories("?includeArchived=true")), "Trips abroad") {
		t.Error("archived category missing with includeArchived")
	}
	wantProblem(t, e.a("POST", "/categories/00000000-0000-4000-8000-000000000000/archive", nil), 404)
}

func TestCategoriesAreIsolatedBetweenUsers(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	gym := e.createCategory("Gym", "expense")
	food := e.categoryNamed("Food")

	for _, id := range []string{gym.ID, food.ID} {
		wantProblem(t, e.b("PATCH", "/categories/"+id, map[string]any{"name": "Mine"}), 404)
		wantProblem(t, e.b("POST", "/categories/"+id+"/archive", nil), 404)
	}
	r := decodeInto[catList](t, e.b("GET", "/categories?includeArchived=true", nil), 200)
	if len(r.Items) != 11 {
		t.Fatalf("user B sees %d categories, want their own 11", len(r.Items))
	}
	for _, c := range r.Items {
		if c.ID == gym.ID || c.ID == food.ID {
			t.Errorf("user B sees user A's category %s", c.Name)
		}
	}
	if got := e.categoryNamed("Food"); got.Name != "Food" || got.ArchivedAt != nil {
		t.Errorf("user A's Food changed: %+v", got)
	}
}

func TestSystemCategoriesCannotBeArchived(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	for _, name := range []string{"Food", "Other", "Salary", "Other income"} {
		c := e.categoryNamed(name)
		wantProblem(t, e.a("POST", "/categories/"+c.ID+"/archive", nil), 409)
		if got := e.categoryNamed(name); got.ArchivedAt != nil {
			t.Errorf("%s archived: %+v", name, got)
		}
	}
	renamed := decodeInto[catCategory](t, e.a("PATCH", "/categories/"+e.categoryNamed("Food").ID, map[string]any{"name": "Groceries"}), 200)
	wantProblem(t, e.a("POST", "/categories/"+renamed.ID+"/archive", nil), 409)
}
