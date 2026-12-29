package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func (a *API) ListNamedBudgets(ctx context.Context, req gen.ListNamedBudgetsRequestObject) (gen.ListNamedBudgetsResponseObject, error) {
	include := req.Params.IncludeArchived != nil && *req.Params.IncludeArchived
	rows, err := a.NamedBudgets.List(ctx, userID(ctx), datePtr(req.Params.Date), include)
	if err != nil {
		return nil, err
	}
	items := make([]gen.NamedBudget, len(rows))
	for i, r := range rows {
		items[i] = toNamedBudget(r)
	}
	return gen.ListNamedBudgets200JSONResponse{Items: items}, nil
}

func (a *API) CreateNamedBudget(ctx context.Context, req gen.CreateNamedBudgetRequestObject) (gen.CreateNamedBudgetResponseObject, error) {
	b := req.Body
	period := string(b.Period)
	v, err := a.NamedBudgets.Create(ctx, userID(ctx), service.NamedBudgetFields{
		Name: &b.Name, Amount: fromMoney(&b.Amount), CategoryIDs: &b.CategoryIds,
		Period: &period, IntervalWeeks: b.IntervalWeeks, StartWeek: datePtr(b.StartWeek),
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateNamedBudget201JSONResponse(toNamedBudget(v)), nil
}

func (a *API) GetNamedBudget(ctx context.Context, req gen.GetNamedBudgetRequestObject) (gen.GetNamedBudgetResponseObject, error) {
	v, err := a.NamedBudgets.Get(ctx, userID(ctx), req.Id, datePtr(req.Params.Date))
	if err != nil {
		return nil, err
	}
	return gen.GetNamedBudget200JSONResponse(toNamedBudget(v)), nil
}

func (a *API) UpdateNamedBudget(ctx context.Context, req gen.UpdateNamedBudgetRequestObject) (gen.UpdateNamedBudgetResponseObject, error) {
	b := req.Body
	f := service.NamedBudgetFields{
		Name: b.Name, Amount: fromMoney(b.Amount), CategoryIDs: b.CategoryIds,
		IntervalWeeks: b.IntervalWeeks, StartWeek: datePtr(b.StartWeek), Archived: b.Archived,
	}
	if b.Period != nil {
		p := string(*b.Period)
		f.Period = &p
	}
	v, err := a.NamedBudgets.Update(ctx, userID(ctx), req.Id, f)
	if err != nil {
		return nil, err
	}
	return gen.UpdateNamedBudget200JSONResponse(toNamedBudget(v)), nil
}

func (a *API) DeleteNamedBudget(ctx context.Context, req gen.DeleteNamedBudgetRequestObject) (gen.DeleteNamedBudgetResponseObject, error) {
	if err := a.NamedBudgets.Delete(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.DeleteNamedBudget204Response{}, nil
}

func toNamedBudget(v service.NamedBudgetView) gen.NamedBudget {
	b := v.Budget
	out := gen.NamedBudget{
		Id: b.ID, Name: b.Name, Amount: eurMoney(b.AmountCents), CategoryIds: v.CategoryIDs,
		Period: gen.NamedBudgetPeriod(b.Period), From: openapi_types.Date{Time: v.From}, To: openapi_types.Date{Time: v.To},
		Spent: eurMoney(v.SpentCents), Remaining: eurMoney(v.RemainingCents),
		Percent: float32(v.Percent), Status: gen.BudgetStatus(v.Status),
		ArchivedAt: timePtr(b.ArchivedAt), CreatedAt: b.CreatedAt.Time, UpdatedAt: b.UpdatedAt.Time,
	}
	if b.IntervalWeeks.Valid {
		n := int(b.IntervalWeeks.Int16)
		out.IntervalWeeks = &n
	}
	if b.StartWeek.Valid {
		out.StartWeek = &openapi_types.Date{Time: b.StartWeek.Time}
	}
	return out
}
