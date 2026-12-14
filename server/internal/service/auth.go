package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Auth struct {
	pool       *pgxpool.Pool
	tokens     *auth.TokenIssuer
	refreshTTL time.Duration
	now        func() time.Time
}

func NewAuth(pool *pgxpool.Pool, tokens *auth.TokenIssuer, refreshTTL time.Duration, now func() time.Time) *Auth {
	return &Auth{pool: pool, tokens: tokens, refreshTTL: refreshTTL, now: now}
}

type Session struct {
	AccessToken      string
	AccessExpiresIn  time.Duration
	RefreshToken     string
	RefreshExpiresIn time.Duration
}

func (a *Auth) Login(ctx context.Context, email, password string) (Session, error) {
	if strings.TrimSpace(email) == "" {
		return Session{}, &ValidationError{"email", "is required"}
	}
	if password == "" || len(password) > 1024 {
		return Session{}, &ValidationError{"password", "must be 1 to 1024 bytes"}
	}
	u, err := db.New(a.pool).GetUserByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, pgx.ErrNoRows) {
		auth.DummyVerify(password)
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, err
	}
	ok, err := auth.VerifyPassword(u.PasswordHash, password)
	if err != nil {
		return Session{}, err
	}
	if !ok {
		return Session{}, ErrUnauthorized
	}
	return a.issue(ctx, db.New(a.pool), u.ID, uuid.New())
}

// Refresh rotates a refresh token. Presenting a revoked token revokes its whole family (reuse detection).
func (a *Auth) Refresh(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrUnauthorized
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return Session{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)

	rt, err := q.GetRefreshTokenForUpdate(ctx, auth.HashRefreshToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return Session{}, ErrUnauthorized
	}
	if err != nil {
		return Session{}, err
	}
	now := a.now()
	if rt.RevokedAt.Valid {
		if err := q.RevokeRefreshTokenFamily(ctx, db.RevokeRefreshTokenFamilyParams{Now: ts(now), FamilyID: rt.FamilyID}); err != nil {
			return Session{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return Session{}, err
		}
		return Session{}, ErrUnauthorized
	}
	if !now.Before(rt.ExpiresAt.Time) {
		return Session{}, ErrUnauthorized
	}
	if err := q.RevokeRefreshToken(ctx, db.RevokeRefreshTokenParams{Now: ts(now), ID: rt.ID}); err != nil {
		return Session{}, err
	}
	s, err := a.issue(ctx, q, rt.UserID, rt.FamilyID)
	if err != nil {
		return Session{}, err
	}
	return s, tx.Commit(ctx)
}

// Logout revokes the token's family. Unknown or empty tokens are ignored.
func (a *Auth) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}
	tx, err := a.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	rt, err := q.GetRefreshTokenForUpdate(ctx, auth.HashRefreshToken(token))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := q.RevokeRefreshTokenFamily(ctx, db.RevokeRefreshTokenFamilyParams{Now: ts(a.now()), FamilyID: rt.FamilyID}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (a *Auth) Me(ctx context.Context, userID uuid.UUID) (db.User, error) {
	u, err := db.New(a.pool).GetUserByID(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return db.User{}, ErrUnauthorized
	}
	return u, err
}

func (a *Auth) issue(ctx context.Context, q *db.Queries, userID, familyID uuid.UUID) (Session, error) {
	access, _, err := a.tokens.Issue(userID)
	if err != nil {
		return Session{}, err
	}
	plain, hash, err := auth.NewRefreshToken()
	if err != nil {
		return Session{}, err
	}
	expires := a.now().Add(a.refreshTTL)
	if err := q.CreateRefreshToken(ctx, db.CreateRefreshTokenParams{
		UserID: userID, FamilyID: familyID, TokenHash: hash, ExpiresAt: ts(expires),
	}); err != nil {
		return Session{}, err
	}
	return Session{
		AccessToken:      access,
		AccessExpiresIn:  a.tokens.TTL(),
		RefreshToken:     plain,
		RefreshExpiresIn: a.refreshTTL,
	}, nil
}

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }
