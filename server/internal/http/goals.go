package http

import (
	"context"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

func (a *API) ListGoals(ctx context.Context, req gen.ListGoalsRequestObject) (gen.ListGoalsResponseObject, error) {
	include := req.Params.IncludeArchived != nil && *req.Params.IncludeArchived
	rows, err := a.Goals.List(ctx, userID(ctx), include)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Goal, len(rows))
	for i, r := range rows {
		items[i] = toGoal(r)
	}
	return gen.ListGoals200JSONResponse{Items: items}, nil
}

func (a *API) CreateGoal(ctx context.Context, req gen.CreateGoalRequestObject) (gen.CreateGoalResponseObject, error) {
	b := req.Body
	v, err := a.Goals.Create(ctx, userID(ctx), service.GoalFields{
		Name: &b.Name, Target: fromMoney(&b.Target), Deadline: datePtr(b.Deadline), Color: b.Color, Icon: b.Icon,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateGoal201JSONResponse(toGoal(v)), nil
}

func (a *API) GetGoal(ctx context.Context, req gen.GetGoalRequestObject) (gen.GetGoalResponseObject, error) {
	d, err := a.Goals.Get(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	g := toGoal(d.GoalView)
	cs := make([]gen.Contribution, len(d.Contributions))
	for i, c := range d.Contributions {
		cs[i] = toContribution(c)
	}
	return gen.GetGoal200JSONResponse(gen.GoalDetail{
		ArchivedAt: g.ArchivedAt, Color: g.Color, Contributions: cs, CreatedAt: g.CreatedAt, Deadline: g.Deadline,
		Icon: g.Icon, Id: g.Id, Name: g.Name, Percent: g.Percent, Remaining: g.Remaining,
		RequiredPerMonth: g.RequiredPerMonth, Saved: g.Saved, Target: g.Target, UpdatedAt: g.UpdatedAt,
	}), nil
}

func (a *API) UpdateGoal(ctx context.Context, req gen.UpdateGoalRequestObject) (gen.UpdateGoalResponseObject, error) {
	b := req.Body
	f := service.GoalFields{
		Name: b.Name, Target: fromMoney(b.Target), Color: b.Color, Icon: b.Icon, Archived: b.Archived,
		SetDeadline: b.Deadline.IsSpecified(),
	}
	if d, err := b.Deadline.Get(); err == nil {
		f.Deadline = &d.Time
	}
	v, err := a.Goals.Update(ctx, userID(ctx), req.Id, f)
	if err != nil {
		return nil, err
	}
	return gen.UpdateGoal200JSONResponse(toGoal(v)), nil
}

func (a *API) DeleteGoal(ctx context.Context, req gen.DeleteGoalRequestObject) (gen.DeleteGoalResponseObject, error) {
	if err := a.Goals.Delete(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.DeleteGoal204Response{}, nil
}

func (a *API) CreateContribution(ctx context.Context, req gen.CreateContributionRequestObject) (gen.CreateContributionResponseObject, error) {
	b := req.Body
	c, err := a.Goals.Contribute(ctx, userID(ctx), req.Id, service.ContributionInput{
		Amount: money.New(b.Amount.AmountCents, money.Currency(b.Amount.Currency)), Date: datePtr(b.Date), Note: b.Note,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateContribution201JSONResponse(toContribution(c)), nil
}

func (a *API) DeleteContribution(ctx context.Context, req gen.DeleteContributionRequestObject) (gen.DeleteContributionResponseObject, error) {
	if err := a.Goals.DeleteContribution(ctx, userID(ctx), req.Id, req.Cid); err != nil {
		return nil, err
	}
	return gen.DeleteContribution204Response{}, nil
}

func datePtr(d *openapi_types.Date) *time.Time {
	if d == nil {
		return nil
	}
	return &d.Time
}

func toGoal(v service.GoalView) gen.Goal {
	g := v.Goal
	out := gen.Goal{
		Id: g.ID, Name: g.Name, Target: eurMoney(g.TargetCents), Saved: eurMoney(v.SavedCents),
		Remaining: eurMoney(v.RemainingCents), Percent: float32(v.Percent), Color: g.Color, Icon: g.Icon,
		ArchivedAt: timePtr(g.ArchivedAt), CreatedAt: g.CreatedAt.Time, UpdatedAt: g.UpdatedAt.Time,
	}
	if g.Deadline.Valid {
		out.Deadline = &openapi_types.Date{Time: g.Deadline.Time}
	}
	if v.RequiredPerMonthCents != nil {
		m := eurMoney(*v.RequiredPerMonthCents)
		out.RequiredPerMonth = &m
	}
	return out
}

func toContribution(c db.GoalContribution) gen.Contribution {
	out := gen.Contribution{
		Id: c.ID, GoalId: c.GoalID, Amount: eurMoney(c.AmountCents),
		Date: openapi_types.Date{Time: c.Date.Time}, CreatedAt: c.CreatedAt.Time,
	}
	if c.Note.Valid {
		out.Note = &c.Note.String
	}
	return out
}
