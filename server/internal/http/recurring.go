package http

import (
	"context"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/recurrence"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

func (a *API) ListRecurringRules(ctx context.Context, _ gen.ListRecurringRulesRequestObject) (gen.ListRecurringRulesResponseObject, error) {
	rows, err := a.Recurring.List(ctx, userID(ctx))
	if err != nil {
		return nil, err
	}
	items := make([]gen.RecurringRule, len(rows))
	for i, r := range rows {
		items[i] = toRecurringRule(r)
	}
	return gen.ListRecurringRules200JSONResponse{Items: items}, nil
}

func (a *API) CreateRecurringRule(ctx context.Context, req gen.CreateRecurringRuleRequestObject) (gen.CreateRecurringRuleResponseObject, error) {
	b := req.Body
	in := service.RecurringInput{
		Type: txn.Type(b.Type), Amount: *fromMoney(&b.Amount), SourceID: b.SourceId, CategoryID: b.CategoryId,
		IncomeKind: incomeKind(b.IncomeKind), Note: b.Note, Frequency: recurrence.Frequency(b.Frequency),
		Interval: b.Interval, DayOfMonth: b.DayOfMonth, Weekday: b.Weekday, StartDate: b.StartDate.Time,
	}
	if b.EndDate != nil {
		in.EndDate = &b.EndDate.Time
	}
	r, err := a.Recurring.Create(ctx, userID(ctx), in)
	if err != nil {
		return nil, err
	}
	return gen.CreateRecurringRule201JSONResponse(toRecurringRule(r)), nil
}

func (a *API) GetRecurringRule(ctx context.Context, req gen.GetRecurringRuleRequestObject) (gen.GetRecurringRuleResponseObject, error) {
	r, err := a.Recurring.Get(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.GetRecurringRule200JSONResponse(toRecurringRule(r)), nil
}

func (a *API) UpdateRecurringRule(ctx context.Context, req gen.UpdateRecurringRuleRequestObject) (gen.UpdateRecurringRuleResponseObject, error) {
	b := req.Body
	p := service.RecurringPatch{
		Amount: fromMoney(b.Amount), SourceID: b.SourceId, CategoryID: b.CategoryId,
		IncomeKind: incomeKind(b.IncomeKind), Interval: b.Interval,
	}
	if b.Frequency != nil {
		f := recurrence.Frequency(*b.Frequency)
		p.Frequency = &f
	}
	if b.Note.IsSpecified() {
		p.NoteSet = true
		if !b.Note.IsNull() {
			n := b.Note.MustGet()
			p.Note = &n
		}
	}
	if b.DayOfMonth.IsSpecified() {
		p.DayOfMonthSet = true
		if !b.DayOfMonth.IsNull() {
			d := b.DayOfMonth.MustGet()
			p.DayOfMonth = &d
		}
	}
	if b.Weekday.IsSpecified() {
		p.WeekdaySet = true
		if !b.Weekday.IsNull() {
			w := b.Weekday.MustGet()
			p.Weekday = &w
		}
	}
	if b.EndDate.IsSpecified() {
		p.EndDateSet = true
		if !b.EndDate.IsNull() {
			e := b.EndDate.MustGet().Time
			p.EndDate = &e
		}
	}
	r, err := a.Recurring.Update(ctx, userID(ctx), req.Id, p)
	if err != nil {
		return nil, err
	}
	return gen.UpdateRecurringRule200JSONResponse(toRecurringRule(r)), nil
}

func (a *API) DeleteRecurringRule(ctx context.Context, req gen.DeleteRecurringRuleRequestObject) (gen.DeleteRecurringRuleResponseObject, error) {
	if err := a.Recurring.Delete(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.DeleteRecurringRule204Response{}, nil
}

func (a *API) PauseRecurringRule(ctx context.Context, req gen.PauseRecurringRuleRequestObject) (gen.PauseRecurringRuleResponseObject, error) {
	r, err := a.Recurring.Pause(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.PauseRecurringRule200JSONResponse(toRecurringRule(r)), nil
}

func (a *API) ResumeRecurringRule(ctx context.Context, req gen.ResumeRecurringRuleRequestObject) (gen.ResumeRecurringRuleResponseObject, error) {
	r, err := a.Recurring.Resume(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.ResumeRecurringRule200JSONResponse(toRecurringRule(r)), nil
}

func (a *API) ListUpcomingRecurring(ctx context.Context, req gen.ListUpcomingRecurringRequestObject) (gen.ListUpcomingRecurringResponseObject, error) {
	days := 30
	if req.Params.Days != nil {
		days = *req.Params.Days
	}
	items, err := a.Recurring.Upcoming(ctx, userID(ctx), days)
	if err != nil {
		return nil, err
	}
	return gen.ListUpcomingRecurring200JSONResponse{Items: toUpcoming(items)}, nil
}

// RunRecurringJob is reached only with a valid X-Job-Secret (see requireAuth).
func (a *API) RunRecurringJob(ctx context.Context, _ gen.RunRecurringJobRequestObject) (gen.RunRecurringJobResponseObject, error) {
	res, err := a.Recurring.RunDue(ctx)
	if err != nil {
		return nil, err
	}
	return gen.RunRecurringJob200JSONResponse{RulesProcessed: res.RulesProcessed, TransactionsPosted: res.TransactionsPosted}, nil
}

func toRecurringRule(r db.RecurringRule) gen.RecurringRule {
	out := gen.RecurringRule{
		Id:          r.ID,
		Type:        gen.RecurringType(r.Type),
		Amount:      toMoney(r.AmountCents, string(money.EUR)),
		SourceId:    r.SourceID,
		CategoryId:  r.CategoryID,
		Note:        textPtr(r.Note),
		Frequency:   gen.Frequency(r.Frequency),
		Interval:    int(r.IntervalCount),
		StartDate:   openapi_types.Date{Time: r.StartDate.Time},
		NextRunDate: openapi_types.Date{Time: r.NextRunDate.Time},
		Paused:      r.Paused,
		CreatedAt:   r.CreatedAt.Time,
		UpdatedAt:   r.UpdatedAt.Time,
	}
	if r.IncomeKind.Valid {
		k := gen.IncomeKind(r.IncomeKind.String)
		out.IncomeKind = &k
	}
	if r.DayOfMonth.Valid {
		d := int(r.DayOfMonth.Int16)
		out.DayOfMonth = &d
	}
	if r.Weekday.Valid {
		w := int(r.Weekday.Int16)
		out.Weekday = &w
	}
	if r.EndDate.Valid {
		out.EndDate = &openapi_types.Date{Time: r.EndDate.Time}
	}
	return out
}

func toUpcoming(items []service.Upcoming) []gen.UpcomingOccurrence {
	out := make([]gen.UpcomingOccurrence, len(items))
	for i, u := range items {
		out[i] = gen.UpcomingOccurrence{
			RuleId:     u.Rule.ID,
			Date:       openapi_types.Date{Time: u.Date},
			Type:       gen.RecurringType(u.Rule.Type),
			Amount:     toMoney(u.Rule.AmountCents, string(money.EUR)),
			SourceId:   u.Rule.SourceID,
			CategoryId: u.Rule.CategoryID,
			Note:       textPtr(u.Rule.Note),
		}
	}
	return out
}
