package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func (a *API) GetForecast(ctx context.Context, req gen.GetForecastRequestObject) (gen.GetForecastResponseObject, error) {
	months := 6
	if req.Params.Months != nil {
		months = *req.Params.Months
	}
	f, err := a.Summaries.Forecast(ctx, userID(ctx), months)
	if err != nil {
		return nil, err
	}
	return gen.GetForecast200JSONResponse(toForecast(f)), nil
}

func toForecast(f service.Forecast) gen.Forecast {
	out := gen.Forecast{
		Today:          openapi_types.Date{Time: f.Today},
		OpeningBalance: eurMoney(f.OpeningCents),
		AveragedMonths: f.Result.AveragedMonths,
		Months:         make([]gen.ForecastMonth, len(f.Result.Months)),
	}
	if f.Result.AveragedMonths > 0 {
		income, expense := eurMoney(f.Result.Average.IncomeCents), eurMoney(f.Result.Average.ExpenseCents)
		out.AverageIncome, out.AverageExpense = &income, &expense
	}
	for i, m := range f.Result.Months {
		items := f.Items[m.Month]
		fm := gen.ForecastMonth{
			Month:            m.Month.String(),
			CommittedIncome:  eurMoney(m.Committed.IncomeCents),
			CommittedExpense: eurMoney(m.Committed.ExpenseCents),
			ProjectedIncome:  eurMoney(m.Projected.IncomeCents),
			ProjectedExpense: eurMoney(m.Projected.ExpenseCents),
			Balance:          eurMoney(m.BalanceCents),
			CommittedBalance: eurMoney(m.CommittedBalanceCents),
			Items:            make([]gen.ForecastItem, len(items)),
		}
		for j, it := range items {
			fm.Items[j] = gen.ForecastItem{
				Date: openapi_types.Date{Time: it.Date}, Type: gen.RecurringType(it.Type), Amount: eurMoney(it.AmountCents),
				SourceId: it.SourceID, CategoryId: it.CategoryID, Note: it.Note, RuleId: it.RuleID,
			}
		}
		out.Months[i] = fm
	}
	return out
}
