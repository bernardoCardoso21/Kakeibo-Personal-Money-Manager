package http

import (
	"context"
	"errors"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

func (a *API) GetForecast(context.Context, gen.GetForecastRequestObject) (gen.GetForecastResponseObject, error) {
	return nil, errors.New("not implemented")
}
