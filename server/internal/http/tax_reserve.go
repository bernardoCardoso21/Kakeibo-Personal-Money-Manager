package http

import (
	"context"
	"errors"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

func (a *API) GetTaxReserve(context.Context, gen.GetTaxReserveRequestObject) (gen.GetTaxReserveResponseObject, error) {
	return nil, errors.New("not implemented")
}
