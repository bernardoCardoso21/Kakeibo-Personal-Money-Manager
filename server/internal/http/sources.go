package http

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/gen"
	"github.com/BernardoCardoso/kakeibo/server/internal/service"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

func (a *API) ListSources(ctx context.Context, req gen.ListSourcesRequestObject) (gen.ListSourcesResponseObject, error) {
	include := req.Params.IncludeArchived != nil && *req.Params.IncludeArchived
	rows, err := a.Sources.List(ctx, userID(ctx), include)
	if err != nil {
		return nil, err
	}
	items := make([]gen.Source, len(rows))
	for i, r := range rows {
		items[i] = toSource(r.Source, r.BalanceCents)
	}
	return gen.ListSources200JSONResponse{Items: items}, nil
}

func (a *API) CreateSource(ctx context.Context, req gen.CreateSourceRequestObject) (gen.CreateSourceResponseObject, error) {
	b := req.Body
	kind := string(b.Kind)
	row, err := a.Sources.Create(ctx, userID(ctx), service.SourceFields{
		Name: &b.Name, Kind: &kind, OpeningBalance: fromMoney(b.OpeningBalance), Color: b.Color, Icon: b.Icon,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateSource201JSONResponse(toSource(row.Source, row.BalanceCents)), nil
}

func (a *API) GetSource(ctx context.Context, req gen.GetSourceRequestObject) (gen.GetSourceResponseObject, error) {
	row, err := a.Sources.Get(ctx, userID(ctx), req.Id)
	if err != nil {
		return nil, err
	}
	return gen.GetSource200JSONResponse(toSource(row.Source, row.BalanceCents)), nil
}

func (a *API) UpdateSource(ctx context.Context, req gen.UpdateSourceRequestObject) (gen.UpdateSourceResponseObject, error) {
	b := req.Body
	f := service.SourceFields{Name: b.Name, OpeningBalance: fromMoney(b.OpeningBalance), Color: b.Color, Icon: b.Icon}
	if b.Kind != nil {
		k := string(*b.Kind)
		f.Kind = &k
	}
	row, err := a.Sources.Update(ctx, userID(ctx), req.Id, f)
	if err != nil {
		return nil, err
	}
	return gen.UpdateSource200JSONResponse(toSource(row.Source, row.BalanceCents)), nil
}

func (a *API) DeleteSource(ctx context.Context, req gen.DeleteSourceRequestObject) (gen.DeleteSourceResponseObject, error) {
	if err := a.Sources.Delete(ctx, userID(ctx), req.Id); err != nil {
		return nil, err
	}
	return gen.DeleteSource204Response{}, nil
}

func (a *API) ArchiveSource(ctx context.Context, req gen.ArchiveSourceRequestObject) (gen.ArchiveSourceResponseObject, error) {
	row, err := a.Sources.SetArchived(ctx, userID(ctx), req.Id, true)
	if err != nil {
		return nil, err
	}
	return gen.ArchiveSource200JSONResponse(toSource(row.Source, row.BalanceCents)), nil
}

func (a *API) UnarchiveSource(ctx context.Context, req gen.UnarchiveSourceRequestObject) (gen.UnarchiveSourceResponseObject, error) {
	row, err := a.Sources.SetArchived(ctx, userID(ctx), req.Id, false)
	if err != nil {
		return nil, err
	}
	return gen.UnarchiveSource200JSONResponse(toSource(row.Source, row.BalanceCents)), nil
}

func (a *API) AdjustSource(ctx context.Context, req gen.AdjustSourceRequestObject) (gen.AdjustSourceResponseObject, error) {
	b := req.Body
	in := service.AdjustInput{Actual: *fromMoney(&b.ActualBalance), Note: b.Note}
	if b.Date != nil {
		in.Date = &b.Date.Time
	}
	row, t, err := a.Sources.Adjust(ctx, userID(ctx), req.Id, in)
	if err != nil {
		return nil, err
	}
	res := gen.AdjustSource200JSONResponse{Source: toSource(row.Source, row.BalanceCents)}
	if t != nil {
		tr := toTransaction(*t)
		res.Transaction = &tr
	}
	return res, nil
}

func fromMoney(m *gen.Money) *money.Money {
	if m == nil {
		return nil
	}
	v := money.New(m.AmountCents, money.Currency(m.Currency))
	return &v
}

func toMoney(cents int64, currency string) gen.Money {
	return gen.Money{AmountCents: cents, Currency: gen.Currency(currency)}
}

func toSource(s db.Source, balanceCents int64) gen.Source {
	return gen.Source{
		Id:             s.ID,
		Name:           s.Name,
		Kind:           gen.SourceKind(s.Kind),
		OpeningBalance: toMoney(s.OpeningBalanceCents, s.Currency),
		Balance:        toMoney(balanceCents, s.Currency),
		Color:          s.Color,
		Icon:           s.Icon,
		ArchivedAt:     timePtr(s.ArchivedAt),
		CreatedAt:      s.CreatedAt.Time,
		UpdatedAt:      s.UpdatedAt.Time,
	}
}

func toTransaction(t db.Transaction) gen.Transaction {
	out := gen.Transaction{
		Id:              t.ID,
		Type:            gen.TransactionType(t.Type),
		Amount:          toMoney(t.AmountCents, string(money.EUR)),
		Date:            openapi_types.Date{Time: t.Date.Time},
		SourceId:        t.SourceID,
		ToSourceId:      uuidPtr(t.ToSourceID),
		CategoryId:      uuidPtr(t.CategoryID),
		RecurringRuleId: uuidPtr(t.RecurringRuleID),
		AddsToBudget:    t.AddsToBudget,
		Note:            textPtr(t.Note),
		CreatedAt:       t.CreatedAt.Time,
		UpdatedAt:       t.UpdatedAt.Time,
	}
	if t.Direction.Valid {
		d := gen.AdjustmentDirection(t.Direction.String)
		out.Direction = &d
	}
	if t.IncomeKind.Valid {
		k := gen.IncomeKind(t.IncomeKind.String)
		out.IncomeKind = &k
	}
	if t.OccurrenceDate.Valid {
		out.OccurrenceDate = &openapi_types.Date{Time: t.OccurrenceDate.Time}
	}
	return out
}

func timePtr(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func uuidPtr(u uuid.NullUUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	return &u.UUID
}

func textPtr(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}
