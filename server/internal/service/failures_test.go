package service_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

// A database failure must surface as an internal error, never be masked as 401, 404 or 409.
func TestDatabaseFailuresAreNotMisreported(t *testing.T) {
	pool := testdb.New(t)
	pool.Close()
	ctx := context.Background()
	tokens, err := auth.NewTokenIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	a := service.NewAuth(pool, tokens, time.Hour, time.Now)
	s := service.NewSources(pool, time.Now, time.UTC)
	uid, id := uuid.New(), uuid.New()
	name, kind := "Bank", "bank"

	calls := map[string]func() error{
		"bootstrap": func() error { _, err := service.BootstrapOwner(ctx, pool, "o@example.com", "pw"); return err },
		"login":     func() error { _, err := a.Login(ctx, "o@example.com", "pw"); return err },
		"refresh":   func() error { _, err := a.Refresh(ctx, "token"); return err },
		"logout":    func() error { return a.Logout(ctx, "token") },
		"me":        func() error { _, err := a.Me(ctx, uid); return err },
		"list":      func() error { _, err := s.List(ctx, uid, false); return err },
		"get":       func() error { _, err := s.Get(ctx, uid, id); return err },
		"create": func() error {
			_, err := s.Create(ctx, uid, service.SourceFields{Name: &name, Kind: &kind})
			return err
		},
		"update":  func() error { _, err := s.Update(ctx, uid, id, service.SourceFields{Name: &name}); return err },
		"archive": func() error { _, err := s.SetArchived(ctx, uid, id, true); return err },
		"delete":  func() error { return s.Delete(ctx, uid, id) },
		"adjust": func() error {
			_, _, err := s.Adjust(ctx, uid, id, service.AdjustInput{Actual: money.EURCents(1)})
			return err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			err := call()
			var conflict *service.ConflictError
			var invalid *service.ValidationError
			switch {
			case err == nil:
				t.Fatal("want an error from a closed pool")
			case errors.Is(err, service.ErrNotFound), errors.Is(err, service.ErrUnauthorized),
				errors.As(err, &conflict), errors.As(err, &invalid):
				t.Fatalf("database failure reported as a client error: %v", err)
			}
		})
	}
}

func TestErrorMessages(t *testing.T) {
	if got := (&service.ValidationError{Field: "name", Message: "is required"}).Error(); got != "name: is required" {
		t.Errorf("ValidationError = %q", got)
	}
	if got := (&service.ConflictError{Detail: "archive it"}).Error(); got != "conflict: archive it" {
		t.Errorf("ConflictError = %q", got)
	}
}

func TestLoginValidatesInput(t *testing.T) {
	pool := testdb.New(t)
	tokens, err := auth.NewTokenIssuer([]byte("0123456789abcdef0123456789abcdef"), time.Minute, time.Now)
	if err != nil {
		t.Fatal(err)
	}
	a := service.NewAuth(pool, tokens, time.Hour, time.Now)
	for name, in := range map[string][2]string{
		"empty email":    {"", "pw"},
		"empty password": {"o@example.com", ""},
		"long password":  {"o@example.com", strings.Repeat("x", 1025)},
	} {
		t.Run(name, func(t *testing.T) {
			var invalid *service.ValidationError
			if _, err := a.Login(context.Background(), in[0], in[1]); !errors.As(err, &invalid) {
				t.Fatalf("err = %v, want ValidationError", err)
			}
		})
	}
}
