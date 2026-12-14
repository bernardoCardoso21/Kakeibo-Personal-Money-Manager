package service_test

import (
	"context"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
	"github.com/BernardoCardoso/kakeibo/server/internal/testdb"
)

func TestBootstrapOwnerIsIdempotent(t *testing.T) {
	pool := testdb.New(t)
	ctx := context.Background()

	created, err := service.BootstrapOwner(ctx, pool, "Owner@Example.com", "s3cret-pass")
	if err != nil {
		t.Fatal(err)
	}
	if !created {
		t.Fatal("first bootstrap did not create the owner")
	}
	created, err = service.BootstrapOwner(ctx, pool, "owner@example.com", "other")
	if err != nil || created {
		t.Fatalf("second bootstrap: created=%v err=%v", created, err)
	}
	created, err = service.BootstrapOwner(ctx, pool, "someone@example.com", "other")
	if err != nil || created {
		t.Fatalf("bootstrap with users present: created=%v err=%v", created, err)
	}

	var n int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM users").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("users = %d, want 1", n)
	}
	u, err := db.New(pool).GetUserByEmail(ctx, "owner@example.com")
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := auth.VerifyPassword(u.PasswordHash, "s3cret-pass"); err != nil || !ok {
		t.Fatalf("owner password does not verify: ok=%v err=%v", ok, err)
	}
}

func TestBootstrapOwnerSkipsWithoutCredentials(t *testing.T) {
	pool := testdb.New(t)
	created, err := service.BootstrapOwner(context.Background(), pool, "", "")
	if err != nil || created {
		t.Fatalf("created=%v err=%v", created, err)
	}
}
