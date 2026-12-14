package auth_test

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
)

var secret = []byte("0123456789abcdef0123456789abcdef")

type fakeClock struct{ t time.Time }

func (c *fakeClock) Now() time.Time { return c.t }

func newIssuer(t *testing.T, clk *fakeClock) *auth.TokenIssuer {
	t.Helper()
	iss, err := auth.NewTokenIssuer(secret, 15*time.Minute, clk.Now)
	if err != nil {
		t.Fatal(err)
	}
	return iss
}

func TestNewTokenIssuerRejectsShortSecret(t *testing.T) {
	if _, err := auth.NewTokenIssuer([]byte("short"), time.Minute, time.Now); err == nil {
		t.Fatal("want error for a secret under 32 bytes")
	}
}

func TestAccessTokenRoundTrip(t *testing.T) {
	clk := &fakeClock{time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	iss := newIssuer(t, clk)
	uid := uuid.New()
	tok, exp, err := iss.Issue(uid)
	if err != nil {
		t.Fatal(err)
	}
	if want := clk.t.Add(15 * time.Minute); !exp.Equal(want) {
		t.Fatalf("expiry = %v, want %v", exp, want)
	}
	got, err := iss.Verify(tok)
	if err != nil {
		t.Fatal(err)
	}
	if got != uid {
		t.Fatalf("subject = %v, want %v", got, uid)
	}
}

func TestAccessTokenExpires(t *testing.T) {
	clk := &fakeClock{time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	iss := newIssuer(t, clk)
	tok, _, _ := iss.Issue(uuid.New())
	clk.t = clk.t.Add(15*time.Minute + time.Second)
	if _, err := iss.Verify(tok); !errors.Is(err, auth.ErrInvalidToken) {
		t.Fatalf("err = %v, want ErrInvalidToken", err)
	}
}

func TestAccessTokenRejectsTampering(t *testing.T) {
	clk := &fakeClock{time.Now()}
	iss := newIssuer(t, clk)
	tok, _, _ := iss.Issue(uuid.New())
	parts := strings.Split(tok, ".")

	other, _ := auth.NewTokenIssuer([]byte("ffffffffffffffffffffffffffffffff"), 15*time.Minute, clk.Now)
	foreign, _, _ := other.Issue(uuid.New())

	noneHeader := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	hs512Header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS512","typ":"JWT"}`))
	otherClaims := base64.RawURLEncoding.EncodeToString([]byte(`{"sub":"` + uuid.NewString() + `","exp":9999999999}`))

	for name, bad := range map[string]string{
		"empty":           "",
		"garbage":         "not.a.jwt",
		"wrong key":       foreign,
		"alg none":        noneHeader + "." + parts[1] + ".",
		"alg swapped":     hs512Header + "." + parts[1] + "." + parts[2],
		"claims swapped":  parts[0] + "." + otherClaims + "." + parts[2],
		"signature cut":   parts[0] + "." + parts[1] + ".",
		"two segments":    parts[0] + "." + parts[1],
		"subject not uid": signedWithSubject(t, clk, "admin"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := iss.Verify(bad); !errors.Is(err, auth.ErrInvalidToken) {
				t.Fatalf("err = %v, want ErrInvalidToken", err)
			}
		})
	}
}

func signedWithSubject(t *testing.T, clk *fakeClock, sub string) string {
	t.Helper()
	tok, err := auth.SignTestToken(secret, sub, clk.t.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	return tok
}
