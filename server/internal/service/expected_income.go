package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
)

// ExpectedIncome sums the active recurring income rules with an occurrence in m after today
// that has not been posted yet (SPEC §4.4). Phase 5 replaces NoExpectedIncome with the real one.
type ExpectedIncome interface {
	ExpectedIncome(ctx context.Context, userID uuid.UUID, m budget.Month, today time.Time) (int64, error)
}

type NoExpectedIncome struct{}

func (NoExpectedIncome) ExpectedIncome(context.Context, uuid.UUID, budget.Month, time.Time) (int64, error) {
	return 0, nil
}
