package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

const (
	srcPassword = "correct horse battery staple"
	srcEmailA   = "a@example.com"
	srcEmailB   = "b@example.com"
)

type srcMoney struct {
	AmountCents int64  `json:"amountCents"`
	Currency    string `json:"currency"`
}

type srcSource struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Kind           string     `json:"kind"`
	OpeningBalance srcMoney   `json:"openingBalance"`
	Balance        srcMoney   `json:"balance"`
	Color          string     `json:"color"`
	Icon           string     `json:"icon"`
	ArchivedAt     *time.Time `json:"archivedAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

type srcTx struct {
	ID        string   `json:"id"`
	Type      string   `json:"type"`
	Amount    srcMoney `json:"amount"`
	Direction string   `json:"direction"`
	Date      string   `json:"date"`
	SourceID  string   `json:"sourceId"`
	Note      string   `json:"note"`
}

type srcAdjust struct {
	Source      srcSource `json:"source"`
	Transaction *srcTx    `json:"transaction"`
}

type srcEnv struct {
	t      *testing.T
	pool   *pgxpool.Pool
	srv    *httptest.Server
	clock  *fakeClock
	client *http.Client
	userA  uuid.UUID
	userB  uuid.UUID
	tokA   string
	tokB   string
}

func newSrcEnv(t *testing.T, start time.Time, loc *time.Location) *srcEnv {
	t.Helper()
	pool := testdb.New(t)
	clock := &fakeClock{t: start}
	opts := app.Options{JWTSecret: []byte(authSecret), Now: clock.Now, LoginLimit: 1000}
	if loc != nil {
		opts.Location = loc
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
	return e
}

func newSrcEnvDefault(t *testing.T) *srcEnv {
	return newSrcEnv(t, time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC), nil)
}

func (e *srcEnv) loginAs(email string) string {
	e.t.Helper()
	r := e.req("", "POST", "/auth/login", map[string]string{"email": email, "password": srcPassword, "client": "mobile"})
	wantStatus(e.t, r, 200)
	var tk tokens
	if err := json.Unmarshal(r.body, &tk); err != nil || tk.AccessToken == "" {
		e.t.Fatalf("login decode: %v %s", err, r.body)
	}
	return tk.AccessToken
}

func (e *srcEnv) req(tok, method, path string, body any) reply {
	e.t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			e.t.Fatal(err)
		}
		rd = bytes.NewReader(raw)
	}
	rq, err := http.NewRequest(method, e.srv.URL+path, rd)
	if err != nil {
		e.t.Fatal(err)
	}
	if rd != nil {
		rq.Header.Set("Content-Type", "application/json")
	}
	if tok != "" {
		rq.Header.Set("Authorization", "Bearer "+tok)
	}
	resp, err := e.client.Do(rq)
	if err != nil {
		e.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return reply{resp, raw}
}

func (e *srcEnv) a(method, path string, body any) reply { return e.req(e.tokA, method, path, body) }
func (e *srcEnv) b(method, path string, body any) reply { return e.req(e.tokB, method, path, body) }

func eur(c int64) srcMoney { return srcMoney{AmountCents: c, Currency: "EUR"} }

func decodeInto[T any](t *testing.T, r reply, status int) T {
	t.Helper()
	wantStatus(t, r, status)
	var v T
	if err := json.Unmarshal(r.body, &v); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	return v
}

func (e *srcEnv) create(name, kind string, opening *int64) srcSource {
	e.t.Helper()
	body := map[string]any{"name": name, "kind": kind}
	if opening != nil {
		body["openingBalance"] = eur(*opening)
	}
	return decodeInto[srcSource](e.t, e.a("POST", "/sources", body), 201)
}

func cents(c int64) *int64 { return &c }

func (e *srcEnv) get(id string) srcSource {
	e.t.Helper()
	return decodeInto[srcSource](e.t, e.a("GET", "/sources/"+id, nil), 200)
}

func (e *srcEnv) exec(sql string, args ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(context.Background(), sql, args...); err != nil {
		e.t.Fatalf("exec %q: %v", sql, err)
	}
}

func (e *srcEnv) txCount(sourceID string) int {
	e.t.Helper()
	var n int
	err := e.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM transactions WHERE source_id = $1 OR to_source_id = $1`, sourceID).Scan(&n)
	if err != nil {
		e.t.Fatal(err)
	}
	return n
}

func (e *srcEnv) categoryID(user uuid.UUID, kind string) uuid.UUID {
	e.t.Helper()
	var id uuid.UUID
	err := e.pool.QueryRow(context.Background(),
		`SELECT id FROM categories WHERE user_id = $1 AND kind = $2 LIMIT 1`, user, kind).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

func TestSourcesAcceptanceCreateAndAdjust(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)

	r := e.a("POST", "/sources", map[string]any{"name": "Bank 1", "kind": "bank", "openingBalance": eur(100000)})
	wantStatus(t, r, 201)
	if bytes.Contains(r.body, []byte("archivedAt")) && !bytes.Contains(r.body, []byte(`"archivedAt":null`)) {
		t.Fatalf("new source must not have archivedAt: %s", r.body)
	}
	var raw map[string]any
	if err := json.Unmarshal(r.body, &raw); err != nil {
		t.Fatal(err)
	}
	if v, ok := raw["archivedAt"]; ok && v != nil {
		t.Fatalf("archivedAt set on new source: %v", v)
	}
	var s srcSource
	if err := json.Unmarshal(r.body, &s); err != nil {
		t.Fatal(err)
	}
	if s.ID == "" || s.Name != "Bank 1" || s.Kind != "bank" {
		t.Fatalf("unexpected source: %+v", s)
	}
	if s.Balance != eur(100000) || s.OpeningBalance != eur(100000) {
		t.Fatalf("balance/opening = %+v/%+v", s.Balance, s.OpeningBalance)
	}
	if s.Color == "" || s.Icon == "" || s.CreatedAt.IsZero() || s.UpdatedAt.IsZero() {
		t.Fatalf("missing defaults: %+v", s)
	}

	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(95000)}), 200)
	if res.Source.Balance.AmountCents != 95000 {
		t.Fatalf("balance after adjust = %+v", res.Source.Balance)
	}
	tx := res.Transaction
	if tx == nil || tx.Type != "adjustment" || tx.Direction != "decrease" || tx.Amount.AmountCents != 5000 || tx.SourceID != s.ID {
		t.Fatalf("unexpected adjustment tx: %+v", tx)
	}
	if n := e.txCount(s.ID); n != 1 {
		t.Fatalf("tx rows = %d, want 1", n)
	}

	r2 := e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(95000)})
	wantStatus(t, r2, 200)
	var raw2 map[string]any
	if err := json.Unmarshal(r2.body, &raw2); err != nil {
		t.Fatal(err)
	}
	if v, ok := raw2["transaction"]; ok && v != nil {
		t.Fatalf("matching adjust must not return transaction: %s", r2.body)
	}
	if n := e.txCount(s.ID); n != 1 {
		t.Fatalf("tx rows after no-op adjust = %d, want 1", n)
	}

	res3 := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(96000)}), 200)
	if res3.Transaction == nil || res3.Transaction.Direction != "increase" || res3.Transaction.Amount.AmountCents != 1000 {
		t.Fatalf("unexpected increase tx: %+v", res3.Transaction)
	}
	if res3.Source.Balance.AmountCents != 96000 || e.get(s.ID).Balance.AmountCents != 96000 {
		t.Fatalf("balance after increase = %+v", res3.Source.Balance)
	}
}

func TestSourcesAdjustDateDefaultsToLocalToday(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		start time.Time
		loc   string
		want  string
	}{
		{"lisbon summer crosses midnight", time.Date(2026, 6, 30, 23, 30, 0, 0, time.UTC), "", "2026-07-01"},
		{"lisbon winter same day", time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC), "", "2026-12-31"},
		{"tokyo next day", time.Date(2026, 12, 31, 20, 0, 0, 0, time.UTC), "Asia/Tokyo", "2027-01-01"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			var loc *time.Location
			if c.loc != "" {
				l, err := time.LoadLocation(c.loc)
				if err != nil {
					t.Skipf("tz data unavailable: %v", err)
				}
				loc = l
			}
			e := newSrcEnv(t, c.start, loc)
			s := e.create("Bank", "bank", cents(0))
			res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(100)}), 200)
			if res.Transaction == nil || res.Transaction.Date != c.want {
				t.Fatalf("date = %+v, want %s", res.Transaction, c.want)
			}
		})
	}
}

func TestSourcesAdjustExplicitDateAndNote(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	res := decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust",
		map[string]any{"actualBalance": eur(1500), "date": "2026-11-30", "note": "found a tenner"}), 200)
	if res.Transaction == nil || res.Transaction.Date != "2026-11-30" || res.Transaction.Note != "found a tenner" {
		t.Fatalf("unexpected tx: %+v", res.Transaction)
	}
	if res.Transaction.Direction != "increase" || res.Transaction.Amount.AmountCents != 500 {
		t.Fatalf("unexpected tx: %+v", res.Transaction)
	}
}

func TestSourcesAdjustValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	cases := map[string]any{
		"missing actualBalance": map[string]any{},
		"wrong currency":        map[string]any{"actualBalance": srcMoney{AmountCents: 1, Currency: "JPY"}},
		"bad date":              map[string]any{"actualBalance": eur(1), "date": "not-a-date"},
		"invalid json":          `{"actualBalance":`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/sources/"+s.ID+"/adjust", body), 400)
		})
	}
	if n := e.txCount(s.ID); n != 0 {
		t.Fatalf("invalid adjusts created %d transactions", n)
	}
}

func TestSourcesBalanceFormula(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A", "bank", cents(10000))
	b := e.create("B", "cash", cents(0))
	incCat := e.categoryID(e.userA, "income")
	expCat := e.categoryID(e.userA, "expense")

	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind)
		VALUES ($1,'income',2000,'2026-12-01',$2,$3,'regular')`, e.userA, a.ID, incCat)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id)
		VALUES ($1,'expense',500,'2026-12-02',$2,$3)`, e.userA, a.ID, expCat)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id)
		VALUES ($1,'transfer',300,'2026-12-03',$2,$3)`, e.userA, a.ID, b.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id)
		VALUES ($1,'transfer',100,'2026-12-04',$2,$3)`, e.userA, b.ID, a.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id)
		VALUES ($1,'adjustment',50,'increase','2026-12-05',$2)`, e.userA, a.ID)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id)
		VALUES ($1,'adjustment',20,'decrease','2026-12-06',$2)`, e.userA, b.ID)

	wantA := int64(10000 + 2000 - 500 - 300 + 100 + 50)
	wantB := int64(0 + 300 - 100 - 20)

	if got := e.get(a.ID).Balance; got != eur(wantA) {
		t.Fatalf("A balance = %+v, want %d", got, wantA)
	}
	if got := e.get(b.ID).Balance; got != eur(wantB) {
		t.Fatalf("B balance = %+v, want %d", got, wantB)
	}

	list := decodeInto[struct{ Items []srcSource }](t, e.a("GET", "/sources", nil), 200)
	got := map[string]int64{}
	for _, s := range list.Items {
		got[s.ID] = s.Balance.AmountCents
		if s.Balance.Currency != "EUR" {
			t.Fatalf("currency = %q", s.Balance.Currency)
		}
	}
	if got[a.ID] != wantA || got[b.ID] != wantB {
		t.Fatalf("list balances = %v, want A=%d B=%d", got, wantA, wantB)
	}
}

func TestSourcesCreateValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	cases := map[string]any{
		"missing name":      map[string]any{"kind": "bank"},
		"empty name":        map[string]any{"name": "", "kind": "bank"},
		"whitespace name":   map[string]any{"name": "   ", "kind": "bank"},
		"name too long":     map[string]any{"name": strings.Repeat("x", 101), "kind": "bank"},
		"missing kind":      map[string]any{"name": "X"},
		"invalid kind":      map[string]any{"name": "X", "kind": "crypto"},
		"non-EUR currency":  map[string]any{"name": "X", "kind": "bank", "openingBalance": srcMoney{AmountCents: 1, Currency: "JPY"}},
		"invalid json":      `{"name":`,
		"empty body":        ``,
		"opening not money": map[string]any{"name": "X", "kind": "bank", "openingBalance": "100"},
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			wantProblem(t, e.a("POST", "/sources", body), 400)
		})
	}
	list := decodeInto[struct{ Items []srcSource }](t, e.a("GET", "/sources", nil), 200)
	if len(list.Items) != 0 {
		t.Fatalf("invalid creates left %d sources", len(list.Items))
	}
}

func TestSourcesCreateBoundaryNameAccepted(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	name := strings.Repeat("x", 100)
	s := e.create(name, "savings", nil)
	if s.Name != name {
		t.Fatalf("name not preserved")
	}
}

func TestSourcesCreateAllKinds(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	for _, k := range []string{"bank", "marketplace", "platform", "cash", "savings"} {
		if s := e.create("S-"+k, k, nil); s.Kind != k {
			t.Fatalf("kind = %q, want %q", s.Kind, k)
		}
	}
}

func TestSourcesCreateOpeningDefaultsToZero(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Cash", "cash", nil)
	if s.OpeningBalance != eur(0) || s.Balance != eur(0) {
		t.Fatalf("opening/balance = %+v/%+v", s.OpeningBalance, s.Balance)
	}
}

func TestSourcesCreateNegativeOpeningAllowed(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Credit card", "bank", cents(-25000))
	if s.OpeningBalance != eur(-25000) || s.Balance != eur(-25000) {
		t.Fatalf("opening/balance = %+v/%+v", s.OpeningBalance, s.Balance)
	}
	if got := e.get(s.ID).Balance; got != eur(-25000) {
		t.Fatalf("persisted balance = %+v", got)
	}
}

func TestSourcesCreateCustomColorIcon(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := decodeInto[srcSource](t, e.a("POST", "/sources", map[string]any{"name": "X", "kind": "bank", "color": "#112233", "icon": "landmark"}), 201)
	if s.Color != "#112233" || s.Icon != "landmark" {
		t.Fatalf("color/icon = %q/%q", s.Color, s.Icon)
	}
}

func TestSourcesUpdate(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Old", "bank", cents(1000))
	e.clock.Advance(time.Minute)

	u := decodeInto[srcSource](t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"name": "New", "color": "#abcdef"}), 200)
	if u.Name != "New" || u.Color != "#abcdef" || u.Kind != "bank" || u.Balance.AmountCents != 1000 {
		t.Fatalf("unexpected update result: %+v", u)
	}
	if !u.UpdatedAt.After(s.UpdatedAt) {
		t.Fatalf("updatedAt not advanced: %v -> %v", s.UpdatedAt, u.UpdatedAt)
	}
	if g := e.get(s.ID); g.Name != "New" || g.Color != "#abcdef" {
		t.Fatalf("not persisted: %+v", g)
	}
}

func TestSourcesUpdateOpeningBalanceChangesBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id)
		VALUES ($1,'adjustment',200,'increase','2026-12-01',$2)`, e.userA, s.ID)
	u := decodeInto[srcSource](t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"openingBalance": eur(5000)}), 200)
	if u.OpeningBalance != eur(5000) || u.Balance != eur(5200) {
		t.Fatalf("opening/balance = %+v/%+v", u.OpeningBalance, u.Balance)
	}
}

func TestSourcesUpdateErrors(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"kind": "crypto"}), 400)
	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, map[string]any{"name": ""}), 400)
	wantProblem(t, e.a("PATCH", "/sources/"+s.ID, `{"name":`), 400)
	wantProblem(t, e.a("PATCH", "/sources/"+uuid.NewString(), map[string]any{"name": "Z"}), 404)
	if g := e.get(s.ID); g.Name != "Bank" || g.Kind != "bank" {
		t.Fatalf("source mutated by invalid patch: %+v", g)
	}
}

func TestSourcesGetUnknownIs404(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("GET", "/sources/"+uuid.NewString(), nil), 404)
}

func TestSourcesListExcludesArchivedByDefault(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s1 := e.create("First", "bank", nil)
	s2 := e.create("Second", "cash", nil)
	s3 := e.create("Third", "savings", nil)
	wantStatus(t, e.a("POST", "/sources/"+s2.ID+"/archive", nil), 200)

	list := decodeInto[struct{ Items []srcSource }](t, e.a("GET", "/sources", nil), 200)
	if len(list.Items) != 2 || list.Items[0].ID != s1.ID || list.Items[1].ID != s3.ID {
		t.Fatalf("default list = %+v", list.Items)
	}

	all := decodeInto[struct{ Items []srcSource }](t, e.a("GET", "/sources?includeArchived=true", nil), 200)
	if len(all.Items) != 3 || all.Items[0].ID != s1.ID || all.Items[1].ID != s2.ID || all.Items[2].ID != s3.ID {
		t.Fatalf("full list order = %+v", all.Items)
	}
	if all.Items[1].ArchivedAt == nil || all.Items[0].ArchivedAt != nil || all.Items[2].ArchivedAt != nil {
		t.Fatalf("archivedAt flags wrong: %+v", all.Items)
	}
}

func TestSourcesListEmptyIsEmptyArray(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	r := e.a("GET", "/sources", nil)
	wantStatus(t, r, 200)
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(r.body, &raw); err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(raw["items"])) != "[]" {
		t.Fatalf("items = %s, want []", raw["items"])
	}
}

func TestSourcesArchiveUnarchive(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(700))

	ar := decodeInto[srcSource](t, e.a("POST", "/sources/"+s.ID+"/archive", nil), 200)
	if ar.ArchivedAt == nil {
		t.Fatal("archivedAt not set")
	}
	if ar.Balance.AmountCents != 700 {
		t.Fatalf("balance = %+v", ar.Balance)
	}
	e.clock.Advance(time.Minute)
	again := decodeInto[srcSource](t, e.a("POST", "/sources/"+s.ID+"/archive", nil), 200)
	if again.ArchivedAt == nil || !again.ArchivedAt.Equal(*ar.ArchivedAt) {
		t.Fatalf("archive not idempotent: %v -> %v", ar.ArchivedAt, again.ArchivedAt)
	}

	un := decodeInto[srcSource](t, e.a("POST", "/sources/"+s.ID+"/unarchive", nil), 200)
	if un.ArchivedAt != nil {
		t.Fatalf("archivedAt still set: %v", un.ArchivedAt)
	}
	if e.get(s.ID).ArchivedAt != nil {
		t.Fatal("unarchive not persisted")
	}
	wantStatus(t, e.a("POST", "/sources/"+s.ID+"/unarchive", nil), 200)
}

func TestSourcesArchiveUnknownIs404(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("POST", "/sources/"+uuid.NewString()+"/archive", nil), 404)
	wantProblem(t, e.a("POST", "/sources/"+uuid.NewString()+"/unarchive", nil), 404)
	wantProblem(t, e.a("POST", "/sources/"+uuid.NewString()+"/adjust", map[string]any{"actualBalance": eur(1)}), 404)
}

func TestSourcesAdjustArchivedIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	wantStatus(t, e.a("POST", "/sources/"+s.ID+"/archive", nil), 200)
	wantProblem(t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(2000)}), 409)
	if n := e.txCount(s.ID); n != 0 {
		t.Fatalf("tx rows = %d, want 0", n)
	}
	if got := e.get(s.ID).Balance.AmountCents; got != 1000 {
		t.Fatalf("balance changed to %d", got)
	}
}

func TestSourcesDeleteWithoutTransactions(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", nil)
	wantStatus(t, e.a("DELETE", "/sources/"+s.ID, nil), 204)
	wantProblem(t, e.a("GET", "/sources/"+s.ID, nil), 404)
	wantProblem(t, e.a("DELETE", "/sources/"+s.ID, nil), 404)
}

func TestSourcesDeleteWithTransactionsIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Bank", "bank", cents(1000))
	wantStatus(t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(900)}), 200)

	r := e.a("DELETE", "/sources/"+s.ID, nil)
	wantProblem(t, r, 409)
	var p struct {
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(r.body, &p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.ToLower(p.Detail), "archive") {
		t.Fatalf("detail %q should mention archive", p.Detail)
	}
	if got := e.get(s.ID); got.Balance.AmountCents != 900 {
		t.Fatalf("source changed: %+v", got)
	}
}

func TestSourcesDeleteTransferTargetIsConflict(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	from := e.create("From", "bank", cents(1000))
	to := e.create("To", "bank", nil)
	e.exec(`INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id)
		VALUES ($1,'transfer',500,'2026-12-01',$2,$3)`, e.userA, from.ID, to.ID)
	wantProblem(t, e.a("DELETE", "/sources/"+to.ID, nil), 409)
	if got := e.get(to.ID).Balance.AmountCents; got != 500 {
		t.Fatalf("target balance = %d, want 500", got)
	}
}

func TestSourcesDeleteUnknownIs404(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	wantProblem(t, e.a("DELETE", "/sources/"+uuid.NewString(), nil), 404)
}

func TestSourcesOwnershipIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Private", "bank", cents(4200))
	id := s.ID

	wantProblem(t, e.b("GET", "/sources/"+id, nil), 404)
	wantProblem(t, e.b("PATCH", "/sources/"+id, map[string]any{"name": "Hacked"}), 404)
	wantProblem(t, e.b("DELETE", "/sources/"+id, nil), 404)
	wantProblem(t, e.b("POST", "/sources/"+id+"/archive", nil), 404)
	wantProblem(t, e.b("POST", "/sources/"+id+"/unarchive", nil), 404)
	wantProblem(t, e.b("POST", "/sources/"+id+"/adjust", map[string]any{"actualBalance": eur(1)}), 404)

	for _, q := range []string{"/sources", "/sources?includeArchived=true"} {
		list := decodeInto[struct{ Items []srcSource }](t, e.b("GET", q, nil), 200)
		for _, it := range list.Items {
			if it.ID == id {
				t.Fatalf("A's source visible in B's list %s", q)
			}
		}
	}

	got := e.get(id)
	if got.Name != "Private" || got.Balance.AmountCents != 4200 || got.ArchivedAt != nil {
		t.Fatalf("A's source changed: %+v", got)
	}
	if n := e.txCount(id); n != 0 {
		t.Fatalf("tx rows = %d, want 0", n)
	}
}

func TestSourcesMalformedIDIs400(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	for _, c := range []struct {
		method, path string
		body         any
	}{
		{"GET", "/sources/not-a-uuid", nil},
		{"PATCH", "/sources/not-a-uuid", map[string]any{"name": "x"}},
		{"DELETE", "/sources/not-a-uuid", nil},
		{"POST", "/sources/not-a-uuid/archive", nil},
		{"POST", "/sources/not-a-uuid/unarchive", nil},
		{"POST", "/sources/not-a-uuid/adjust", map[string]any{"actualBalance": eur(1)}},
	} {
		t.Run(fmt.Sprintf("%s %s", c.method, c.path), func(t *testing.T) {
			wantProblem(t, e.a(c.method, c.path, c.body), 400)
		})
	}
}
