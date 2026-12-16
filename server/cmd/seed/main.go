// Command seed loads the fake demo dataset into the demo database and marks it as the demo database.
// It refuses to run unless DEMO_MODE=true, and the service refuses databases that hold real users.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/config"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(); err != nil {
		logger.Error("seed failed", "err", err)
		os.Exit(1)
	}
	logger.Info("demo data loaded")
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if !cfg.DemoMode {
		return errors.New("DEMO_MODE must be true to seed demo data")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	return service.NewDemo(pool, time.Now, cfg.Location).Reset(ctx)
}
