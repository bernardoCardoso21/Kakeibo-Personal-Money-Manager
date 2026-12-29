package http

import (
	"bytes"
	"context"

	"github.com/google/uuid"
	openapi_types "github.com/oapi-codegen/runtime/types"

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

func listFilter(
	from, to *openapi_types.Date, typ *gen.TransactionType, sourceID, categoryID *uuid.UUID, q *string, minCents, maxCents *int64,
) service.ListQuery {
	lq := service.ListQuery{
		Filter:   txn.Filter{MinCents: minCents, MaxCents: maxCents},
		SourceID: sourceID, CategoryID: categoryID, Text: q,
	}
	if from != nil {
		lq.From = &from.Time
	}
	if to != nil {
		lq.To = &to.Time
	}
	if typ != nil {
		t := string(*typ)
		lq.Type = &t
	}
	return lq
}

func (a *API) ListTransactions(ctx context.Context, req gen.ListTransactionsRequestObject) (gen.ListTransactionsResponseObject, error) {
	p := req.Params
	lq := listFilter(p.From, p.To, p.Type, p.SourceId, p.CategoryId, p.Q, p.MinCents, p.MaxCents)
	lq.Cursor, lq.Limit = p.Cursor, p.Limit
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

func (a *API) ExportTransactions(ctx context.Context, req gen.ExportTransactionsRequestObject) (gen.ExportTransactionsResponseObject, error) {
	p := req.Params
	lq := listFilter(p.From, p.To, p.Type, p.SourceId, p.CategoryId, p.Q, p.MinCents, p.MaxCents)
	body, err := a.Transactions.Export(ctx, userID(ctx), lq)
	if err != nil {
		return nil, err
	}
	return gen.ExportTransactions200TextcsvCharsetUtf8Response{
		Body:          bytes.NewReader(body),
		ContentLength: int64(len(body)),
		Headers: gen.ExportTransactions200ResponseHeaders{
			ContentDisposition: `attachment; filename="kakeibo-transactions.csv"`,
		},
	}, nil
}
