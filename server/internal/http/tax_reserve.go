package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

func (a *API) GetTaxReserve(ctx context.Context, _ gen.GetTaxReserveRequestObject) (gen.GetTaxReserveResponseObject, error) {
	r, err := a.Summaries.TaxReserve(ctx, userID(ctx))
	if err != nil {
		return nil, err
	}
	out := gen.GetTaxReserve200JSONResponse{
		Reserve:    eurMoney(r.ReserveCents),
		SetAside:   eurMoney(r.SetAsideCents),
		Payments:   eurMoney(r.PaymentsCents),
		Categories: make([]gen.TaxedCategory, len(r.Categories)),
	}
	for i, c := range r.Categories {
		out.Categories[i] = gen.TaxedCategory{
			CategoryId: c.ID, Name: c.Name, Color: c.Color, RateBps: c.RateBps, From: openapi_types.Date{Time: c.From},
			Income: eurMoney(c.IncomeCents), SetAside: eurMoney(c.SetAsideCents),
		}
	}
	return out, nil
}
