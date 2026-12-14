package auth_test

import (
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/auth"
)

func TestLimiterAllowsUpToLimitPerWindow(t *testing.T) {
	clk := &fakeClock{time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	l := auth.NewLimiter(5, time.Minute, clk.Now)
	for i := range 5 {
		if ok, _ := l.Allow("1.2.3.4"); !ok {
			t.Fatalf("attempt %d blocked", i+1)
		}
		clk.t = clk.t.Add(time.Second)
	}
	ok, retry := l.Allow("1.2.3.4")
	if ok {
		t.Fatal("6th attempt within the window allowed")
	}
	if want := 55 * time.Second; retry != want {
		t.Fatalf("retryAfter = %v, want %v", retry, want)
	}
	if ok, _ := l.Allow("5.6.7.8"); !ok {
		t.Fatal("another key was blocked")
	}
}

func TestLimiterRecoversAfterWindow(t *testing.T) {
	clk := &fakeClock{time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	l := auth.NewLimiter(2, time.Minute, clk.Now)
	l.Allow("k")
	l.Allow("k")
	if ok, _ := l.Allow("k"); ok {
		t.Fatal("3rd attempt allowed")
	}
	clk.t = clk.t.Add(time.Minute)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("attempt after the window blocked")
	}
}

func TestLimiterBlockedAttemptsDoNotExtendWindow(t *testing.T) {
	clk := &fakeClock{time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)}
	l := auth.NewLimiter(1, time.Minute, clk.Now)
	l.Allow("k")
	clk.t = clk.t.Add(30 * time.Second)
	l.Allow("k")
	clk.t = clk.t.Add(30 * time.Second)
	if ok, _ := l.Allow("k"); !ok {
		t.Fatal("blocked attempt extended the window")
	}
}
