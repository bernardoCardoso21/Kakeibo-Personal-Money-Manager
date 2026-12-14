package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

// Recurring posts due recurring occurrences once at start (catch-up) and then daily at 00:05 in Loc.
type Recurring struct {
	Run   func(context.Context) (service.JobResult, error)
	Now   func() time.Time
	Loc   *time.Location
	Log   *slog.Logger
	After func(time.Duration) <-chan time.Time // default time.After
}

// NextRun is the first 00:05 in loc strictly after now.
func NextRun(now time.Time, loc *time.Location) time.Time { return time.Time{} }

// Start runs until ctx is cancelled.
func (j Recurring) Start(ctx context.Context) {}
