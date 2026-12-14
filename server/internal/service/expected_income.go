package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

// ExpectedIncome sums the active recurring income rules with an occurrence in m after today
// that has not been posted yet (SPEC §4.4). It reads through q, the dashboard's snapshot, so an
// occurrence posted mid-request is counted once. Phase 5 replaces NoExpectedIncome.
type ExpectedIncome interface {
	ExpectedIncome(ctx context.Context, q *db.Queries, userID uuid.UUID, m budget.Month, today time.Time) (int64, error)
}

type NoExpectedIncome struct{}

func (NoExpectedIncome) ExpectedIncome(context.Context, *db.Queries, uuid.UUID, budget.Month, time.Time) (int64, error) {
	return 0, nil
}
