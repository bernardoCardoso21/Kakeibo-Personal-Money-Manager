package app_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
)

// Two refreshes racing with the same token: one rotates, the other is reuse and revokes the family.
func TestConcurrentRefreshWithSameToken(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	tk := e.mobileLogin()
	body, _ := json.Marshal(map[string]string{"refreshToken": tk.RefreshToken, "client": "mobile"})

	var wg sync.WaitGroup
	statuses := make([]int, 2)
	rotated := make([]string, 2)
	for i := range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Post(e.srv.URL+"/auth/refresh", "application/json", bytes.NewReader(body))
			if err != nil {
				return
			}
			defer func() { _ = resp.Body.Close() }()
			statuses[i] = resp.StatusCode
			var out tokens
			_ = json.NewDecoder(resp.Body).Decode(&out)
			rotated[i] = out.RefreshToken
		}()
	}
	wg.Wait()

	ok, unauthorized := 0, 0
	var next string
	for i, s := range statuses {
		switch s {
		case 200:
			ok++
			next = rotated[i]
		case 401:
			unauthorized++
		}
	}
	if ok != 1 || unauthorized != 1 {
		t.Fatalf("statuses = %v, want one 200 and one 401", statuses)
	}
	wantProblem(t, e.mobileRefresh(next), 401)
}

func TestInvalidFlyClientIPFallsBackToPeer(t *testing.T) {
	t.Parallel()
	e := newAuthEnv(t, nil)
	for range 5 {
		e.login("", "wrong", map[string]string{"Fly-Client-IP": "not-an-ip"})
	}
	wantProblem(t, e.login("", authPassword, map[string]string{"Fly-Client-IP": "also-garbage"}), 429)
	wantProblem(t, e.login("", authPassword, nil), 429)
}

func TestOversizedBodyOnProtectedEndpoint(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	huge := `{"name":"` + strings.Repeat("a", 2<<20) + `","kind":"bank"}`
	wantProblem(t, e.a("POST", "/sources", huge), http.StatusRequestEntityTooLarge)
}

// FR-20: archiving keeps the history and the computed balance.
func TestArchivedSourceKeepsHistoryAndBalance(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	s := e.create("Millennium", "bank", cents(10000))
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+s.ID+"/adjust", map[string]any{"actualBalance": eur(7000)}), 200)

	ar := decodeInto[srcSource](t, e.a("POST", "/sources/"+s.ID+"/archive", nil), 200)
	if ar.Balance.AmountCents != 7000 {
		t.Fatalf("archived balance = %d, want 7000", ar.Balance.AmountCents)
	}
	if n := e.txCount(s.ID); n != 1 {
		t.Fatalf("transactions after archive = %d, want 1", n)
	}
	if got := e.get(s.ID); got.Balance.AmountCents != 7000 || got.ArchivedAt == nil {
		t.Fatalf("GET archived source = %+v", got)
	}
	wantProblem(t, e.a("DELETE", "/sources/"+s.ID, nil), 409)
}

func TestBalancesAreIsolatedBetweenUsers(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	a := e.create("A bank", "bank", cents(1000))
	bResp := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "B bank", "kind": "bank", "openingBalance": eur(2000)}), 201)
	decodeInto[srcAdjust](t, e.a("POST", "/sources/"+a.ID+"/adjust", map[string]any{"actualBalance": eur(500)}), 200)

	var list struct{ Items []srcSource }
	if err := json.Unmarshal(e.b("GET", "/sources", nil).body, &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].ID != bResp.ID || list.Items[0].Balance.AmountCents != 2000 {
		t.Fatalf("B's list = %+v, want only B's source at 2000", list.Items)
	}
	if got := e.get(a.ID); got.Balance.AmountCents != 500 {
		t.Fatalf("A's balance = %d, want 500", got.Balance.AmountCents)
	}
}
