package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/budget"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func (a *API) GetBudget(ctx context.Context, req gen.GetBudgetRequestObject) (gen.GetBudgetResponseObject, error) {
	m, err := parseMonth(req.Month)
	if err != nil {
		return nil, err
	}
	b, err := a.Summaries.GetBudget(ctx, userID(ctx), m)
	if err != nil {
		return nil, err
	}
	return gen.GetBudget200JSONResponse(toMonthBudget(b)), nil
}

func (a *API) PutBudget(ctx context.Context, req gen.PutBudgetRequestObject) (gen.PutBudgetResponseObject, error) {
	m, err := parseMonth(req.Month)
	if err != nil {
		return nil, err
	}
	amt := req.Body.Amount
	b, err := a.Summaries.PutBudget(ctx, userID(ctx), m, money.New(amt.AmountCents, money.Currency(amt.Currency)))
	if err != nil {
		return nil, err
	}
	return gen.PutBudget200JSONResponse(toMonthBudget(b)), nil
}

func (a *API) GetDaySummary(ctx context.Context, req gen.GetDaySummaryRequestObject) (gen.GetDaySummaryResponseObject, error) {
	s, err := a.Summaries.Day(ctx, userID(ctx), req.Date.Time)
	if err != nil {
		return nil, err
	}
	return gen.GetDaySummary200JSONResponse(toPeriodSummary(s)), nil
}

func (a *API) GetWeekSummary(ctx context.Context, req gen.GetWeekSummaryRequestObject) (gen.GetWeekSummaryResponseObject, error) {
	w, err := budget.ParseWeek(req.Week)
	if err != nil {
		return nil, &service.ValidationError{Field: "week", Message: "must be an existing ISO week, YYYY-Www"}
	}
	s, err := a.Summaries.Week(ctx, userID(ctx), w)
	if err != nil {
		return nil, err
	}
	return gen.GetWeekSummary200JSONResponse(toPeriodSummary(s)), nil
}

func (a *API) GetMonthSummary(ctx context.Context, req gen.GetMonthSummaryRequestObject) (gen.GetMonthSummaryResponseObject, error) {
	m, err := parseMonth(req.Month)
	if err != nil {
		return nil, err
	}
	s, err := a.Summaries.Month(ctx, userID(ctx), m)
	if err != nil {
		return nil, err
	}
	return gen.GetMonthSummary200JSONResponse(toPeriodSummary(s)), nil
}

func (a *API) GetIncomeTrend(ctx context.Context, req gen.GetIncomeTrendRequestObject) (gen.GetIncomeTrendResponseObject, error) {
	var end *budget.Month
	if req.Params.End != nil {
		m, err := budget.ParseMonth(*req.Params.End)
		if err != nil {
			return nil, &service.ValidationError{Field: "end", Message: "must be YYYY-MM"}
		}
		end = &m
	}
	months := 12
	if req.Params.Months != nil {
		months = *req.Params.Months
	}
	t, err := a.Summaries.IncomeTrend(ctx, userID(ctx), end, months)
	if err != nil {
		return nil, err
	}
	return gen.GetIncomeTrend200JSONResponse(toIncomeTrend(t)), nil
}

func (a *API) GetDashboard(ctx context.Context, _ gen.GetDashboardRequestObject) (gen.GetDashboardResponseObject, error) {
	d, err := a.Summaries.Dashboard(ctx, userID(ctx))
	if err != nil {
		return nil, err
	}
	bar := d.IncomeBar
	out := gen.GetDashboard200JSONResponse{
		Today: openapi_types.Date{Time: d.Today},
		IncomeBar: gen.IncomeBar{
			Month:     bar.Month.String(),
			Received:  eurMoney(bar.Received),
			Expected:  eurMoney(bar.Expected),
			Capacity:  eurMoney(bar.Capacity),
			Spent:     eurMoney(bar.Spent),
			Remaining: eurMoney(bar.Remaining),
			Percent:   float32(bar.Percent),
			Status:    gen.BudgetStatus(bar.Status),
		},
		SafeToSpendToday: eurMoney(d.SafeToSpendCents),
		NetWorth:         eurMoney(d.NetWorthCents),
		AllocatedToGoals: eurMoney(d.AllocatedCents),
		FreeMoney:        eurMoney(d.FreeCents),
		MonthBudget: gen.MonthBudgetStatus{
			Effective: eurMoney(d.MonthBudget.EffectiveCents),
			Spent:     eurMoney(d.MonthBudget.SpentCents),
			Remaining: eurMoney(d.MonthBudget.RemainingCents),
			Percent:   float32(d.MonthBudget.Percent),
			Status:    gen.BudgetStatus(d.MonthBudget.Status),
		},
		UpcomingRecurring: toUpcoming(d.Upcoming),
	}
	if d.TaxReserveCents != nil {
		reserve := eurMoney(*d.TaxReserveCents)
		out.TaxReserve = &reserve
	}
	return out, nil
}

func parseMonth(s string) (budget.Month, error) {
	m, err := budget.ParseMonth(s)
	if err != nil {
		return budget.Month{}, &service.ValidationError{Field: "month", Message: "must be YYYY-MM"}
	}
	return m, nil
}

func eurMoney(cents int64) gen.Money { return toMoney(cents, string(money.EUR)) }

func toMonthBudget(b service.MonthBudget) gen.MonthBudget {
	out := gen.MonthBudget{
		Month:      b.Month.String(),
		Base:       eurMoney(b.Base.Cents),
		BaseSource: gen.BudgetSource(b.Base.Source),
		Extra:      eurMoney(b.ExtraCents),
		Effective:  eurMoney(b.EffectiveCents),
	}
	if b.Base.InheritedFrom != nil {
		from := b.Base.InheritedFrom.String()
		out.InheritedFrom = &from
	}
	return out
}

func toPeriodSummary(s service.PeriodSummary) gen.PeriodSummary {
	out := gen.PeriodSummary{
		Period: gen.Period{
			Kind: gen.PeriodKind(s.Kind), Key: s.Key,
			Start: openapi_types.Date{Time: s.Start}, End: openapi_types.Date{Time: s.End},
		},
		Income:     eurMoney(s.IncomeCents),
		Expense:    eurMoney(s.ExpenseCents),
		Net:        eurMoney(s.NetCents),
		Budget:     eurMoney(s.BudgetCents),
		Spent:      eurMoney(s.ExpenseCents),
		Remaining:  eurMoney(s.RemainingCents),
		Percent:    float32(s.Percent),
		Status:     gen.BudgetStatus(s.Status),
		ByCategory: make([]gen.CategoryAmount, len(s.ByCategory)),
		ByDay:      make([]gen.DayPoint, len(s.ByDay)),
	}
	for i, c := range s.ByCategory {
		out.ByCategory[i] = gen.CategoryAmount{
			CategoryId: c.ID, Name: c.Name, Color: c.Color, Icon: c.Icon,
			Amount: eurMoney(c.AmountCents), Percent: float32(c.Percent),
		}
	}
	for i, d := range s.ByDay {
		out.ByDay[i] = gen.DayPoint{
			Date: openapi_types.Date{Time: d.Date}, Income: eurMoney(d.IncomeCents),
			Expense: eurMoney(d.ExpenseCents), Budget: eurMoney(d.BudgetCents),
		}
	}
	return out
}

func toIncomeTrend(t service.IncomeTrend) gen.IncomeTrend {
	out := gen.IncomeTrend{
		Start:   t.Months[0].String(),
		End:     t.Months[len(t.Months)-1].String(),
		Months:  make([]string, len(t.Months)),
		Streams: make([]gen.IncomeStream, len(t.Streams)),
	}
	for i, m := range t.Months {
		out.Months[i] = m.String()
	}
	for i, s := range t.Streams {
		st := gen.IncomeStream{
			CategoryId: s.ID, Name: s.Name, Color: s.Color, Icon: s.Icon,
			Total: eurMoney(s.TotalCents), ByMonth: make([]gen.Money, len(s.ByMonth)),
		}
		for j, c := range s.ByMonth {
			st.ByMonth[j] = eurMoney(c)
		}
		if s.Stats.AverageCents != nil {
			avg := eurMoney(*s.Stats.AverageCents)
			st.Average = &avg
		}
		if s.Stats.ChangePercent != nil {
			change := float32(*s.Stats.ChangePercent)
			st.ChangePercent = &change
		}
		out.Streams[i] = st
	}
	return out
}
