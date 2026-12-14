package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

// Recurring posts due recurring occurrences once at start (catch-up) and then daily at 00:05 in Loc.
// Each run posts everything due up to today, so a missed or late tick is caught up by the next one.
type Recurring struct {
	Run   func(context.Context) (service.JobResult, error)
	Now   func() time.Time
	Loc   *time.Location
	Log   *slog.Logger
	After func(time.Duration) <-chan time.Time // default time.After
}

// NextRun is the first 00:05 in loc strictly after now. Lisbon's DST changes happen at 01:00 and 02:00,
// so 00:05 exists every day.
func NextRun(now time.Time, loc *time.Location) time.Time {
	local := now.In(loc)
	y, m, d := local.Date()
	next := time.Date(y, m, d, 0, 5, 0, 0, loc)
	if !next.After(local) {
		next = time.Date(y, m, d+1, 0, 5, 0, 0, loc)
	}
	return next
}

// Start runs until ctx is cancelled.
func (j Recurring) Start(ctx context.Context) {
	after := j.After
	if after == nil {
		after = time.After
	}
	for {
		j.runOnce(ctx)
		now := j.Now()
		select {
		case <-ctx.Done():
			return
		case <-after(NextRun(now, j.Loc).Sub(now)):
		}
	}
}

func (j Recurring) runOnce(ctx context.Context) {
	res, err := j.Run(ctx)
	if err != nil {
		j.Log.Error("recurring job failed", "err", err, "rulesProcessed", res.RulesProcessed,
			"transactionsPosted", res.TransactionsPosted)
		return
	}
	j.Log.Info("recurring job finished", "rulesProcessed", res.RulesProcessed, "transactionsPosted", res.TransactionsPosted)
}
