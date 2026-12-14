package service

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

// BootstrapOwner creates the owner account when the users table is empty. created is false otherwise.
func BootstrapOwner(ctx context.Context, pool *pgxpool.Pool, email, password string) (created bool, err error) {
	email = normalizeEmail(email)
	if email == "" || password == "" {
		return false, nil
	}
	q := db.New(pool)
	n, err := q.CountUsers(ctx)
	if err != nil || n > 0 {
		return false, err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return false, err
	}
	if _, err := q.CreateFirstUser(ctx, db.CreateFirstUserParams{Email: email, PasswordHash: hash}); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
