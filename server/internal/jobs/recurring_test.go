package jobs_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/jobs"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func lisbon(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("Europe/Lisbon")
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestNextRun(t *testing.T) {
	loc := lisbon(t)
	at := func(y int, m time.Month, d, h, min int) time.Time { return time.Date(y, m, d, h, min, 0, 0, loc) }
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{"mid-morning runs next day", at(2026, 12, 14, 10, 0), at(2026, 12, 15, 0, 5)},
		{"just after midnight runs today", at(2026, 12, 14, 0, 4), at(2026, 12, 14, 0, 5)},
		{"exactly at the run time waits a day", at(2026, 12, 14, 0, 5), at(2026, 12, 15, 0, 5)},
		{"year end", at(2026, 12, 31, 23, 59), at(2027, 1, 1, 0, 5)},
		{"day before spring forward", at(2027, 3, 27, 12, 0), at(2027, 3, 28, 0, 5)},
		{"day before fall back", at(2027, 10, 30, 12, 0), at(2027, 10, 31, 0, 5)},
		{"now given in UTC", time.Date(2026, 7, 14, 22, 30, 0, 0, time.UTC), at(2026, 7, 15, 0, 5)},
		{"UTC instant already past local midnight", time.Date(2026, 7, 14, 23, 2, 0, 0, time.UTC), at(2026, 7, 15, 0, 5)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := jobs.NextRun(tc.now, loc); !got.Equal(tc.want) {
				t.Fatalf("NextRun(%v) = %v, want %v", tc.now, got, tc.want)
			}
		})
	}
}

type fakeTimer struct {
	mu    sync.Mutex
	waits []time.Duration
	ch    chan time.Time
}

func (f *fakeTimer) After(d time.Duration) <-chan time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.waits = append(f.waits, d)
	return f.ch
}

func (f *fakeTimer) waitsSoFar() []time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]time.Duration(nil), f.waits...)
}

func TestStartCatchesUpThenRunsOnEachTick(t *testing.T) {
	loc := lisbon(t)
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, loc)
	timer := &fakeTimer{ch: make(chan time.Time)}
	runs := make(chan struct{}, 10)
	calls := 0
	j := jobs.Recurring{
		Run: func(context.Context) (service.JobResult, error) {
			calls++
			runs <- struct{}{}
			if calls == 2 {
				return service.JobResult{}, errors.New("boom")
			}
			return service.JobResult{RulesProcessed: 1, TransactionsPosted: 1}, nil
		},
		Now:   func() time.Time { return now },
		Loc:   loc,
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		After: timer.After,
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { j.Start(ctx); close(done) }()

	wait := func(what string) {
		t.Helper()
		select {
		case <-runs:
		case <-time.After(5 * time.Second):
			t.Fatalf("no run for %s", what)
		}
	}
	wait("startup catch-up")
	timer.ch <- now
	wait("first tick")
	timer.ch <- now
	wait("tick after a failed run")

	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Start did not return after cancel")
	}
	waits := timer.waitsSoFar()
	if len(waits) == 0 || waits[0] != 14*time.Hour+5*time.Minute {
		t.Fatalf("first wait = %v, want 14h05m until 00:05", waits)
	}
}

func TestStartReturnsWhenCancelledBeforeTick(t *testing.T) {
	loc := lisbon(t)
	timer := &fakeTimer{ch: make(chan time.Time)}
	ran := make(chan struct{}, 1)
	j := jobs.Recurring{
		Run: func(context.Context) (service.JobResult, error) {
			ran <- struct{}{}
			return service.JobResult{}, nil
		},
		Now:   time.Now,
		Loc:   loc,
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		After: timer.After,
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { j.Start(ctx); close(done) }()
	select {
	case <-ran:
	case <-time.After(5 * time.Second):
		t.Fatal("no startup run")
	}
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("Start did not return after cancel")
	}
}
