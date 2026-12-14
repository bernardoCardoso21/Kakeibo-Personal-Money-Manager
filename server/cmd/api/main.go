package main

import (
	"context"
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
	})
	if err != nil {
		return err
	}
	go jobs.Recurring{
		Run: service.NewRecurring(pool, time.Now, cfg.Location).RunDue,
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
