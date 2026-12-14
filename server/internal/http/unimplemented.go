package http

import (
	"context"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

// Operations from later phases. Remove a method here when its phase implements it.
func (*API) ListGoals(context.Context, gen.ListGoalsRequestObject) (gen.ListGoalsResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateGoal(context.Context, gen.CreateGoalRequestObject) (gen.CreateGoalResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) DeleteGoal(context.Context, gen.DeleteGoalRequestObject) (gen.DeleteGoalResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetGoal(context.Context, gen.GetGoalRequestObject) (gen.GetGoalResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UpdateGoal(context.Context, gen.UpdateGoalRequestObject) (gen.UpdateGoalResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateContribution(context.Context, gen.CreateContributionRequestObject) (gen.CreateContributionResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) DeleteContribution(context.Context, gen.DeleteContributionRequestObject) (gen.DeleteContributionResponseObject, error) {
	return nil, errNotImplemented
}
