package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
)

type Config struct {
	Port          string
	DatabaseURL   string
	JWTSecret     []byte
	OwnerEmail    string
	OwnerPassword string
	Location      *time.Location
	CookieSecure  bool
	JobSecret     []byte
	DemoMode      bool
}

func Load() (Config, error) {
	cfg := Config{
		Port:          getenv("PORT", "8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		JWTSecret:     []byte(os.Getenv("JWT_SECRET")),
		OwnerEmail:    os.Getenv("OWNER_EMAIL"),
		OwnerPassword: os.Getenv("OWNER_PASSWORD"),
		JobSecret:     []byte(os.Getenv("JOB_SECRET")),
	}
	var errs []error
	if cfg.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is not set"))
	}
	if len(cfg.JWTSecret) < auth.MinSecretLen {
		errs = append(errs, fmt.Errorf("JWT_SECRET must be at least %d bytes", auth.MinSecretLen))
	}
	if n := len(cfg.JobSecret); n > 0 && n < auth.MinSecretLen {
		errs = append(errs, fmt.Errorf("JOB_SECRET must be at least %d bytes when set", auth.MinSecretLen))
	}
	tz := getenv("APP_TIMEZONE", "Europe/Lisbon")
	loc, err := time.LoadLocation(tz)
	if err != nil {
		errs = append(errs, fmt.Errorf("APP_TIMEZONE %q: %w", tz, err))
	}
	cfg.Location = loc
	cfg.CookieSecure, err = strconv.ParseBool(getenv("COOKIE_SECURE", "true"))
	if err != nil {
		errs = append(errs, fmt.Errorf("COOKIE_SECURE: %w", err))
	}
	cfg.DemoMode, err = strconv.ParseBool(getenv("DEMO_MODE", "false"))
	if err != nil {
		errs = append(errs, fmt.Errorf("DEMO_MODE: %w", err))
	}
	if cfg.DemoMode {
		cfg.OwnerEmail, cfg.OwnerPassword = "", ""
	}
	return cfg, errors.Join(errs...)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
