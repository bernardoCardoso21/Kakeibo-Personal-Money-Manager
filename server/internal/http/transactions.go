package http

import (
	"context"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
)

func (a *API) CreateTransaction(ctx context.Context, req gen.CreateTransactionRequestObject) (gen.CreateTransactionResponseObject, error) {
	b := req.Body
	t, err := a.Transactions.Create(ctx, userID(ctx), txn.EntryInput{
		Type: txn.Type(b.Type), Amount: *fromMoney(&b.Amount), Date: b.Date.Time,
		SourceID: b.SourceId, CategoryID: b.CategoryId, IncomeKind: incomeKind(b.IncomeKind),
		AddsToBudget: b.AddsToBudget, Note: b.Note,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateTransaction201JSONResponse(toTransaction(t)), nil
}

func (a *API) GetTransaction(ctx context.Context, req gen.GetTransactionRequestObject) (gen.GetTransactionResponseObject, error) {
	t, err := a.Transactions.Get(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.GetTransaction200JSONResponse(toTransaction(t)), nil
}

func (a *API) UpdateTransaction(ctx context.Context, req gen.UpdateTransactionRequestObject) (gen.UpdateTransactionResponseObject, error) {
	b := req.Body
	p := txn.Patch{
		Amount: fromMoney(b.Amount), SourceID: b.SourceId, ToSourceID: b.ToSourceId, CategoryID: b.CategoryId,
		IncomeKind: incomeKind(b.IncomeKind), AddsToBudget: b.AddsToBudget,
	}
	if b.Date != nil {
		p.Date = &b.Date.Time
	}
	if b.Note.IsSpecified() {
		p.NoteSet = true
		if !b.Note.IsNull() {
			n := b.Note.MustGet()
			p.Note = &n
		}
	}
	t, err := a.Transactions.Update(ctx, userID(ctx), req.Id, p)
	if err != nil {
		return nil, err
	}
	return gen.UpdateTransaction200JSONResponse(toTransaction(t)), nil
}

func (a *API) DeleteTransaction(ctx context.Context, req gen.DeleteTransactionRequestObject) (gen.DeleteTransactionResponseObject, error) {
	if err := a.Transactions.Delete(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.DeleteTransaction204Response{}, nil
}

func incomeKind(k *gen.IncomeKind) *txn.IncomeKind {
	if k == nil {
		return nil
	}
	v := txn.IncomeKind(*k)
	return &v
}

func (a *API) CreateTransfer(ctx context.Context, req gen.CreateTransferRequestObject) (gen.CreateTransferResponseObject, error) {
	b := req.Body
	t, err := a.Transactions.CreateTransfer(ctx, userID(ctx), txn.TransferInput{
		From: b.FromSourceId, To: b.ToSourceId, Amount: *fromMoney(&b.Amount), Date: b.Date.Time, Note: b.Note,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateTransfer201JSONResponse(toTransaction(t)), nil
}

func (a *API) ListTransactions(ctx context.Context, req gen.ListTransactionsRequestObject) (gen.ListTransactionsResponseObject, error) {
	p := req.Params
	lq := service.ListQuery{
		Filter:   txn.Filter{MinCents: p.MinCents, MaxCents: p.MaxCents},
		SourceID: p.SourceId, CategoryID: p.CategoryId, Text: p.Q, Cursor: p.Cursor, Limit: p.Limit,
	}
	if p.From != nil {
		lq.From = &p.From.Time
	}
	if p.To != nil {
		lq.To = &p.To.Time
	}
	if p.Type != nil {
		t := string(*p.Type)
		lq.Type = &t
	}
	page, err := a.Transactions.List(ctx, userID(ctx), lq)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Transaction, len(page.Items))
	for i, t := range page.Items {
		items[i] = toTransaction(t)
	}
	resp := gen.ListTransactions200JSONResponse{Items: items, NextCursor: page.NextCursor}
	if page.Totals != nil {
		resp.Totals = &gen.TransactionTotals{
			Spent: eurMoney(page.Totals.SpentCents), Received: eurMoney(page.Totals.ReceivedCents),
		}
	}
	return resp, nil
}
