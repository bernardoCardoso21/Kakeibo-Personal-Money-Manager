package config_test

import (
	"strings"
	"testing"

	"github.com/BernardoCardoso/kakeibo/server/internal/config"
)

const goodSecret = "0123456789abcdef0123456789abcdef"

func setBase(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("PORT", "")
	t.Setenv("APP_TIMEZONE", "")
	t.Setenv("COOKIE_SECURE", "")
	t.Setenv("OWNER_EMAIL", "")
	t.Setenv("OWNER_PASSWORD", "")
	t.Setenv("JOB_SECRET", "")
	t.Setenv("DEMO_MODE", "")
}

func TestLoadDefaults(t *testing.T) {
	setBase(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" {
		t.Errorf("Port = %q", cfg.Port)
	}
	if cfg.Location.String() != "Europe/Lisbon" {
		t.Errorf("Location = %v", cfg.Location)
	}
	if !cfg.CookieSecure {
		t.Error("CookieSecure defaults to false, want true")
	}
	if string(cfg.JWTSecret) != goodSecret {
		t.Error("JWTSecret not loaded")
	}
}

func TestLoadOverrides(t *testing.T) {
	setBase(t)
	t.Setenv("APP_TIMEZONE", "Asia/Tokyo")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("OWNER_EMAIL", "owner@example.com")
	t.Setenv("OWNER_PASSWORD", "pw")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Location.String() != "Asia/Tokyo" || cfg.CookieSecure ||
		cfg.OwnerEmail != "owner@example.com" || cfg.OwnerPassword != "pw" {
		t.Fatalf("overrides not applied: %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	for name, tc := range map[string]struct{ key, value, want string }{
		"missing database url": {"DATABASE_URL", "", "DATABASE_URL"},
		"missing jwt secret":   {"JWT_SECRET", "", "JWT_SECRET"},
		"short jwt secret":     {"JWT_SECRET", "short", "JWT_SECRET"},
		"bad timezone":         {"APP_TIMEZONE", "Mars/Olympus", "APP_TIMEZONE"},
		"bad cookie flag":      {"COOKIE_SECURE", "maybe", "COOKIE_SECURE"},
		"short job secret":     {"JOB_SECRET", "short", "JOB_SECRET"},
	} {
		t.Run(name, func(t *testing.T) {
			setBase(t)
			t.Setenv(tc.key, tc.value)
			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want mention of %s", err, tc.want)
			}
		})
	}
}

func TestLoadJobSecret(t *testing.T) {
	setBase(t)
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.JobSecret) != 0 {
		t.Errorf("JobSecret = %q, want empty when unset", cfg.JobSecret)
	}
	t.Setenv("JOB_SECRET", goodSecret)
	if cfg, err = config.Load(); err != nil {
		t.Fatal(err)
	}
	if string(cfg.JobSecret) != goodSecret {
		t.Errorf("JobSecret = %q", cfg.JobSecret)
	}
}

func TestLoadDemoModeIgnoresOwnerBootstrap(t *testing.T) {
	setBase(t)
	t.Setenv("OWNER_EMAIL", "owner@example.com")
	t.Setenv("OWNER_PASSWORD", "pw")
	cfg, err := config.Load()
	if err != nil || cfg.DemoMode || cfg.OwnerEmail == "" {
		t.Fatalf("normal mode: demo=%v owner=%q err=%v", cfg.DemoMode, cfg.OwnerEmail, err)
	}
	t.Setenv("DEMO_MODE", "true")
	cfg, err = config.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.DemoMode || cfg.OwnerEmail != "" || cfg.OwnerPassword != "" {
		t.Fatalf("demo mode: demo=%v owner=%q/%q, want owner credentials dropped", cfg.DemoMode, cfg.OwnerEmail, cfg.OwnerPassword)
	}
}

func TestLoadRejectsBadDemoMode(t *testing.T) {
	setBase(t)
	t.Setenv("DEMO_MODE", "sure")
	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "DEMO_MODE") {
		t.Fatalf("err = %v, want mention of DEMO_MODE", err)
	}
}
