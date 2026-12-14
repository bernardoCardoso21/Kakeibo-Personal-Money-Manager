package http

import (
	"context"

	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
)

// Operations from later phases. Remove a method here when its phase implements it.
func (*API) GetBudget(context.Context, gen.GetBudgetRequestObject) (gen.GetBudgetResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) PutBudget(context.Context, gen.PutBudgetRequestObject) (gen.PutBudgetResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ListCategories(context.Context, gen.ListCategoriesRequestObject) (gen.ListCategoriesResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateCategory(context.Context, gen.CreateCategoryRequestObject) (gen.CreateCategoryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UpdateCategory(context.Context, gen.UpdateCategoryRequestObject) (gen.UpdateCategoryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ArchiveCategory(context.Context, gen.ArchiveCategoryRequestObject) (gen.ArchiveCategoryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetDashboard(context.Context, gen.GetDashboardRequestObject) (gen.GetDashboardResponseObject, error) {
	return nil, errNotImplemented
}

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

func (*API) RunRecurringJob(context.Context, gen.RunRecurringJobRequestObject) (gen.RunRecurringJobResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ListRecurringRules(context.Context, gen.ListRecurringRulesRequestObject) (gen.ListRecurringRulesResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateRecurringRule(context.Context, gen.CreateRecurringRuleRequestObject) (gen.CreateRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ListUpcomingRecurring(context.Context, gen.ListUpcomingRecurringRequestObject) (gen.ListUpcomingRecurringResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) DeleteRecurringRule(context.Context, gen.DeleteRecurringRuleRequestObject) (gen.DeleteRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetRecurringRule(context.Context, gen.GetRecurringRuleRequestObject) (gen.GetRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UpdateRecurringRule(context.Context, gen.UpdateRecurringRuleRequestObject) (gen.UpdateRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) PauseRecurringRule(context.Context, gen.PauseRecurringRuleRequestObject) (gen.PauseRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ResumeRecurringRule(context.Context, gen.ResumeRecurringRuleRequestObject) (gen.ResumeRecurringRuleResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ListSources(context.Context, gen.ListSourcesRequestObject) (gen.ListSourcesResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateSource(context.Context, gen.CreateSourceRequestObject) (gen.CreateSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) DeleteSource(context.Context, gen.DeleteSourceRequestObject) (gen.DeleteSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetSource(context.Context, gen.GetSourceRequestObject) (gen.GetSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UpdateSource(context.Context, gen.UpdateSourceRequestObject) (gen.UpdateSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) AdjustSource(context.Context, gen.AdjustSourceRequestObject) (gen.AdjustSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ArchiveSource(context.Context, gen.ArchiveSourceRequestObject) (gen.ArchiveSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UnarchiveSource(context.Context, gen.UnarchiveSourceRequestObject) (gen.UnarchiveSourceResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetDaySummary(context.Context, gen.GetDaySummaryRequestObject) (gen.GetDaySummaryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetMonthSummary(context.Context, gen.GetMonthSummaryRequestObject) (gen.GetMonthSummaryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetWeekSummary(context.Context, gen.GetWeekSummaryRequestObject) (gen.GetWeekSummaryResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) ListTransactions(context.Context, gen.ListTransactionsRequestObject) (gen.ListTransactionsResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateTransaction(context.Context, gen.CreateTransactionRequestObject) (gen.CreateTransactionResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) DeleteTransaction(context.Context, gen.DeleteTransactionRequestObject) (gen.DeleteTransactionResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) GetTransaction(context.Context, gen.GetTransactionRequestObject) (gen.GetTransactionResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) UpdateTransaction(context.Context, gen.UpdateTransactionRequestObject) (gen.UpdateTransactionResponseObject, error) {
	return nil, errNotImplemented
}

func (*API) CreateTransfer(context.Context, gen.CreateTransferRequestObject) (gen.CreateTransferResponseObject, error) {
	return nil, errNotImplemented
}
