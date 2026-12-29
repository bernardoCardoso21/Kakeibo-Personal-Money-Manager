package app_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

type itStream struct {
	CategoryID    string     `json:"categoryId"`
	Name          string     `json:"name"`
	Color         string     `json:"color"`
	Icon          string     `json:"icon"`
	Total         srcMoney   `json:"total"`
	ByMonth       []srcMoney `json:"byMonth"`
	Average       *srcMoney  `json:"average"`
	ChangePercent *float64   `json:"changePercent"`
}

type itTrend struct {
	Start   string     `json:"start"`
	End     string     `json:"end"`
	Months  []string   `json:"months"`
	Streams []itStream `json:"streams"`
}

const itPath = "/summary/income-trend"

func (e *srcEnv) itGet(query string) itTrend {
	e.t.Helper()
	return decodeInto[itTrend](e.t, e.a("GET", itPath+query, nil), 200)
}

func (e *srcEnv) itIncome(sourceID, categoryID, date string, c int64, kind string) {
	e.t.Helper()
	body := txIncomeBody(sourceID, categoryID, c, kind)
	body["date"] = date
	e.txCreate(body)
}

func (s itStream) cents() []int64 {
	out := make([]int64, len(s.ByMonth))
	for i, m := range s.ByMonth {
		out[i] = m.AmountCents
	}
	return out
}

func itNames(tr itTrend) string {
	out := make([]string, len(tr.Streams))
	for i, s := range tr.Streams {
		out[i] = s.Name
	}
	return strings.Join(out, ",")
}

func TestIncomeTrendDefaults(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	tr := e.itGet("")
	if tr.Start != "2026-01" || tr.End != "2026-12" || len(tr.Months) != 12 || tr.Months[0] != "2026-01" || tr.Months[11] != "2026-12" {
		t.Fatalf("window = %+v", tr)
	}
}

func TestIncomeTrendStreams(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src, other := e.create("Bank", "bank", cents(1000000)), e.create("Cash", "cash", nil)
	salary, cards := e.categoryNamed("Salary"), e.categoryNamed("Cardmarket sales")

	e.itIncome(src.ID, cards.ID, "2026-07-02", 1000, "extra")
	e.itIncome(src.ID, cards.ID, "2026-07-20", 500, "regular")
	e.itIncome(src.ID, cards.ID, "2026-10-05", 3000, "extra")
	e.itIncome(src.ID, cards.ID, "2026-12-01", 99900, "extra")
	for _, m := range []string{"06", "07", "08", "09", "10", "11"} {
		e.itIncome(src.ID, salary.ID, "2026-"+m+"-25", 185000, "regular")
	}
	e.budExpense(src.ID, e.txCat("expense"), "2026-10-10", 700)
	wantStatus(t, e.a("POST", "/transfers", map[string]any{
		"amount": eur(400), "date": "2026-10-11", "fromSourceId": src.ID, "toSourceId": other.ID,
	}), 201)
	wantStatus(t, e.a("POST", "/sources/"+other.ID+"/adjust", map[string]any{"actualBalance": eur(900000)}), 200)

	tr := e.itGet("?end=2026-12&months=7")
	if got := itNames(tr); got != "Salary,Cardmarket sales" {
		t.Fatalf("streams = %s", got)
	}
	s, c := tr.Streams[0], tr.Streams[1]
	if want := []int64{185000, 185000, 185000, 185000, 185000, 185000, 0}; !slices.Equal(s.cents(), want) {
		t.Errorf("salary = %v, want %v", s.cents(), want)
	}
	if s.Total != eur(1110000) || s.Average == nil || *s.Average != eur(185000) || s.ChangePercent == nil || *s.ChangePercent != 0 {
		t.Errorf("salary = %+v", s)
	}
	if want := []int64{0, 1500, 0, 0, 3000, 0, 99900}; !slices.Equal(c.cents(), want) {
		t.Errorf("cards = %v, want %v", c.cents(), want)
	}
	if c.Total != eur(104400) || c.Average == nil || *c.Average != eur(750) || c.ChangePercent == nil || *c.ChangePercent != 100 {
		t.Errorf("cards = %+v", c)
	}
	if c.CategoryID != cards.ID || c.Color != cards.Color || c.Icon != cards.Icon {
		t.Errorf("cards category = %+v, want %+v", c, cards)
	}
}

func TestIncomeTrendWindowEdges(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	cat := e.txCat("income")
	for date, c := range map[string]int64{"2026-07-31": 1, "2026-08-01": 10, "2026-10-31": 100, "2026-11-01": 1000} {
		e.itIncome(src.ID, cat, date, c, "regular")
	}
	tr := e.itGet("?end=2026-10&months=3")
	if len(tr.Streams) != 1 || !slices.Equal(tr.Streams[0].cents(), []int64{10, 0, 100}) {
		t.Fatalf("streams = %+v", tr.Streams)
	}
}

func TestIncomeTrendArchivedCategory(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	used, unused := e.createCategory("Tutoring", "income"), e.createCategory("Unused", "income")
	e.itIncome(src.ID, used.ID, "2026-11-10", 2500, "regular")
	wantStatus(t, e.a("POST", "/categories/"+used.ID+"/archive", nil), 200)
	wantStatus(t, e.a("POST", "/categories/"+unused.ID+"/archive", nil), 200)
	if got := itNames(e.itGet("")); got != "Tutoring" {
		t.Fatalf("streams = %q, want Tutoring", got)
	}
}

func TestIncomeTrendEmpty(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	raw := decodeInto[map[string]json.RawMessage](t, e.a("GET", itPath, nil), 200)
	if string(raw["streams"]) != "[]" {
		t.Fatalf("streams = %s, want []", raw["streams"])
	}
}

func TestIncomeTrendOmitsMissingFigures(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.itIncome(src.ID, e.txCat("income"), "2026-11-10", 900, "regular")
	e.itIncome(src.ID, e.txCat("income"), "2027-02-10", 900, "regular")

	keys := func(query string) map[string]json.RawMessage {
		tr := decodeInto[struct {
			Streams []map[string]json.RawMessage `json:"streams"`
		}](t, e.a("GET", itPath+query, nil), 200)
		if len(tr.Streams) != 1 {
			t.Fatalf("%s streams = %v", query, tr.Streams)
		}
		return tr.Streams[0]
	}
	short := keys("?end=2026-11&months=3")
	if _, ok := short["average"]; !ok {
		t.Error("average missing for complete months")
	}
	if v, ok := short["changePercent"]; ok {
		t.Errorf("changePercent = %s with 3 months, want absent", v)
	}
	future := keys("?end=2027-03&months=3")
	for _, k := range []string{"average", "changePercent"} {
		if v, ok := future[k]; ok {
			t.Errorf("%s = %s for a future window, want absent", k, v)
		}
	}
}

func TestIncomeTrendLisbonMonth(t *testing.T) {
	t.Parallel()
	e := newBudEnv(t, time.Date(2026, 6, 30, 23, 30, 0, 0, time.UTC), nil, nil)
	if tr := e.itGet(""); tr.End != "2026-07" {
		t.Fatalf("end = %s, want 2026-07 (Lisbon)", tr.End)
	}
}

func TestIncomeTrendInvalid(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	for _, q := range []string{"?months=2", "?months=25", "?months=abc", "?end=2026-13", "?end=abc", "?end=0001-05", "?end="} {
		t.Run(q, func(t *testing.T) { wantProblem(t, e.a("GET", itPath+q, nil), 400) })
	}
	wantStatus(t, e.a("GET", itPath+"?end=0001-12", nil), 200)
	wantStatus(t, e.a("GET", itPath+"?end=9999-12&months=24", nil), 200)
}

func TestIncomeTrendTooLarge(t *testing.T) {
	t.Parallel()
	for name, dates := range map[string][]string{"one month": {"2026-12-02"}, "across months": {"2026-11-02", "2026-12-02"}} {
		t.Run(name, func(t *testing.T) {
			e := newBudEnvDefault(t)
			src := e.create("Bank", "bank", cents(0))
			for _, d := range dates {
				e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind, adds_to_budget)
				        VALUES ($1, 'income', 5000000000000000000, $2, $3, $4, 'regular', false)`, e.userA, d, src.ID, e.txCat("income"))
			}
			wantProblem(t, e.a("GET", itPath, nil), 500)
		})
	}
}

func TestIncomeTrendIsolationAndAuth(t *testing.T) {
	t.Parallel()
	e := newBudEnvDefault(t)
	src := e.create("Bank", "bank", cents(0))
	e.itIncome(src.ID, e.txCat("income"), "2026-11-10", 900, "regular")
	if tr := decodeInto[itTrend](t, e.b("GET", itPath, nil), 200); len(tr.Streams) != 0 {
		t.Fatalf("B sees A's income: %+v", tr.Streams)
	}
	wantProblem(t, e.req("", "GET", itPath, nil), 401)
}
