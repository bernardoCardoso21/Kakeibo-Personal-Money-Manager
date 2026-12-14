package auth_test

import (
	"encoding/base64"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
)

func TestNewRefreshToken(t *testing.T) {
	plain, hash, err := auth.NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := base64.RawURLEncoding.DecodeString(plain)
	if err != nil {
		t.Fatalf("token is not base64url: %v", err)
	}
	if len(raw) != 32 {
		t.Fatalf("token has %d random bytes, want 32", len(raw))
	}
	if hash == plain {
		t.Fatal("hash equals the plain token")
	}
	if got := auth.HashRefreshToken(plain); got != hash {
		t.Fatalf("HashRefreshToken = %q, want %q", got, hash)
	}
	other, _, _ := auth.NewRefreshToken()
	if other == plain {
		t.Fatal("two refresh tokens are equal")
	}
}
