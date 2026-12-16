package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"
	_ "time/tzdata"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/BernardoCardoso/kakeibo/server/internal/app"
	"github.com/BernardoCardoso/kakeibo/server/internal/config"
	"github.com/BernardoCardoso/kakeibo/server/internal/jobs"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/migrations"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// Before migrations, so a process pointed at the wrong database changes nothing there.
	if err := service.CheckDemoIsolation(ctx, pool, cfg.DemoMode); err != nil {
		if errors.Is(err, service.ErrNotDemoDatabase) {
			err = fmt.Errorf("%w: run cmd/seed with DEMO_MODE=true against the demo database first", err)
		}
		return err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	provider, err := migrations.NewProvider(sqlDB)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return err
	}
	_ = sqlDB.Close()

	created, err := service.BootstrapOwner(ctx, pool, cfg.OwnerEmail, cfg.OwnerPassword)
	if err != nil {
		return err
	}
	if created {
		logger.Info("owner account created", "email", cfg.OwnerEmail)
	}

	handler, err := app.New(pool, app.Options{
		JWTSecret:    cfg.JWTSecret,
		CookieSecure: cfg.CookieSecure,
		Location:     cfg.Location,
		JobSecret:    cfg.JobSecret,
		DemoMode:     cfg.DemoMode,
	})
	if err != nil {
		return err
	}
	daily := service.NewRecurring(pool, time.Now, cfg.Location).RunDue
	if cfg.DemoMode {
		demo := service.NewDemo(pool, time.Now, cfg.Location)
		recurring := daily
		daily = func(ctx context.Context) (service.JobResult, error) {
			if err := demo.Reset(ctx); err != nil {
				return service.JobResult{}, err
			}
			return recurring(ctx)
		}
	}
	go jobs.Recurring{
		Run: daily,
		Now: time.Now,
		Loc: cfg.Location,
		Log: logger,
	}.Start(ctx)
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
		MaxHeaderBytes:    64 << 10,
	}
	logger.Info("listening", "addr", srv.Addr)
	return srv.ListenAndServe()
}
