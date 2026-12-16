package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	DemoEmail = "demo@example.com"
	DemoSeed  = 1
)

var ErrNotDemoDatabase = errors.New("this database is not marked as the demo database")

type Demo struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewDemo(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *Demo {
	return &Demo{pool: pool, now: now, loc: loc}
}

func (d *Demo) Reset(ctx context.Context) error { return errors.New("not implemented") }

func CheckDemoIsolation(ctx context.Context, pool *pgxpool.Pool, demoMode bool) error {
	return errors.New("not implemented")
}

func (a *Auth) DemoLogin(ctx context.Context) (Session, error) {
	return Session{}, errors.New("not implemented")
}
