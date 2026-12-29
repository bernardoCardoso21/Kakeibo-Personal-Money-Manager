package service

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/tax"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type TaxedCategory struct {
	ID            uuid.UUID
	Name          string
	Color         string
	RateBps       int
	From          time.Time
	IncomeCents   int64
	SetAsideCents int64
}

type TaxReserve struct {
	tax.Reserve
	Categories []TaxedCategory
}

func (s *Summaries) TaxReserve(ctx context.Context, userID uuid.UUID) (TaxReserve, error) {
	var out TaxReserve
	err := inSnapshot(ctx, s.pool, func(q *db.Queries) (err error) {
		out, err = loadTaxReserve(ctx, q, userID)
		return err
	})
	return out, err
}

func loadTaxReserve(ctx context.Context, q *db.Queries, userID uuid.UUID) (TaxReserve, error) {
	rows, err := q.ListTaxedCategories(ctx, userID)
	if err != nil {
		return TaxReserve{}, err
	}
	payments, err := q.TaxPaymentsTotal(ctx, userID)
	if err != nil {
		return TaxReserve{}, err
	}
	out := TaxReserve{Categories: make([]TaxedCategory, len(rows))}
	setAsides := make([]int64, len(rows))
	for i, r := range rows {
		if r.IncomeCents > maxMonthTotalCents {
			return TaxReserve{}, tax.ErrTooLarge
		}
		rate := int(r.TaxRateBps.Int32)
		setAsides[i] = tax.SetAside(r.IncomeCents, rate)
		out.Categories[i] = TaxedCategory{
			ID: r.ID, Name: r.Name, Color: r.Color, RateBps: rate, From: r.TaxFrom.Time,
			IncomeCents: r.IncomeCents, SetAsideCents: setAsides[i],
		}
	}
	out.Reserve, err = tax.Compute(setAsides, payments)
	return out, err
}
