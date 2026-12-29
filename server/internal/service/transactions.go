package service

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Transactions struct {
	pool *pgxpool.Pool
}

func NewTransactions(pool *pgxpool.Pool) *Transactions { return &Transactions{pool: pool} }

const archivedSourceDetail = "The transaction involves an archived source; unarchive it first."

func (s *Transactions) Get(ctx context.Context, userID, id uuid.UUID) (db.Transaction, error) {
	t, err := db.New(s.pool).GetTransaction(ctx, db.GetTransactionParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Transaction{}, ErrNotFound
	}
	return t, err
}

// Create records an expense or an income.
func (s *Transactions) Create(ctx context.Context, userID uuid.UUID, in txn.EntryInput) (db.Transaction, error) {
	t, err := txn.NewEntry(in)
	if err != nil {
		return db.Transaction{}, domainError(err)
	}
	return s.insert(ctx, userID, t)
}

// CreateTransfer moves money between two of the user's active sources.
func (s *Transactions) CreateTransfer(ctx context.Context, userID uuid.UUID, in txn.TransferInput) (db.Transaction, error) {
	t, err := txn.NewTransfer(in)
	if err != nil {
		return db.Transaction{}, domainError(err)
	}
	out, err := s.insert(ctx, userID, t)
	var ve *ValidationError
	if errors.As(err, &ve) && ve.Field == "sourceId" {
		ve.Field = "fromSourceId"
	}
	return out, err
}

func (s *Transactions) insert(ctx context.Context, userID uuid.UUID, t txn.Txn) (db.Transaction, error) {
	var out db.Transaction
	err := s.inTx(ctx, func(q *db.Queries) error {
		if err := lockSources(ctx, q, userID, nil, sourcesOf(t)); err != nil {
			return err
		}
		if err := checkCategory(ctx, q, userID, t); err != nil {
			return err
		}
		var err error
		out, err = q.CreateTransaction(ctx, db.CreateTransactionParams{
			UserID: userID, Type: string(t.Type), AmountCents: t.Amount.Cents(), Date: date(t),
			SourceID: t.SourceID, ToSourceID: nullUUID(t.ToSourceID), CategoryID: nullUUID(t.CategoryID),
			IncomeKind: incomeKind(t.IncomeKind), AddsToBudget: t.AddsToBudget, Note: text(t.Note),
		})
		return err
	})
	return out, err
}

func (s *Transactions) Update(ctx context.Context, userID, id uuid.UUID, p txn.Patch) (db.Transaction, error) {
	var out db.Transaction
	err := s.inTx(ctx, func(q *db.Queries) error {
		row, err := q.LockTransaction(ctx, db.LockTransactionParams{UserID: userID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		cur := fromRow(row)
		next, err := cur.Apply(p)
		if err != nil {
			return domainError(err)
		}
		if err := lockSources(ctx, q, userID, sourcesOf(cur), sourcesOf(next)); err != nil {
			return err
		}
		if p.CategoryID != nil && (cur.CategoryID == nil || *cur.CategoryID != *p.CategoryID) {
			if err := checkCategory(ctx, q, userID, next); err != nil {
				return err
			}
		}
		out, err = q.UpdateTransaction(ctx, db.UpdateTransactionParams{
			AmountCents: next.Amount.Cents(), Date: date(next), SourceID: next.SourceID,
			ToSourceID: nullUUID(next.ToSourceID), CategoryID: nullUUID(next.CategoryID),
			IncomeKind: incomeKind(next.IncomeKind), AddsToBudget: next.AddsToBudget, Note: text(next.Note),
			UserID: userID, ID: id,
		})
		return err
	})
	return out, err
}

func (s *Transactions) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.inTx(ctx, func(q *db.Queries) error {
		row, err := q.LockTransaction(ctx, db.LockTransactionParams{UserID: userID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := lockSources(ctx, q, userID, sourcesOf(fromRow(row)), nil); err != nil {
			return err
		}
		return q.DeleteTransaction(ctx, db.DeleteTransactionParams{UserID: userID, ID: id})
	})
}

func (s *Transactions) inTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(db.New(tx)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// lockSources locks every source in held (already referenced) and wanted (requested by the client), in id order
// so concurrent writers cannot deadlock. A missing wanted source is a client error; any archived one is a conflict.
func lockSources(ctx context.Context, q *db.Queries, userID uuid.UUID, held, wanted map[uuid.UUID]string) error {
	ids := make([]uuid.UUID, 0, len(held)+len(wanted))
	for id := range held {
		ids = append(ids, id)
	}
	for id := range wanted {
		if _, ok := held[id]; !ok {
			ids = append(ids, id)
		}
	}
	slices.SortFunc(ids, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	for _, id := range ids {
		archivedAt, err := q.LockSource(ctx, db.LockSourceParams{UserID: userID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) {
			if _, ok := held[id]; ok {
				return ErrNotFound
			}
			return &ValidationError{wanted[id], "does not exist"}
		}
		if err != nil {
			return err
		}
		if archivedAt.Valid {
			return &ConflictError{archivedSourceDetail}
		}
	}
	return nil
}

func sourcesOf(t txn.Txn) map[uuid.UUID]string {
	m := map[uuid.UUID]string{t.SourceID: "sourceId"}
	if t.ToSourceID != nil {
		m[*t.ToSourceID] = "toSourceId"
	}
	return m
}

func checkCategory(ctx context.Context, q *db.Queries, userID uuid.UUID, t txn.Txn) error {
	if t.CategoryID == nil {
		return nil
	}
	c, err := q.LockCategoryShare(ctx, db.LockCategoryShareParams{UserID: userID, ID: *t.CategoryID})
	if errors.Is(err, pgx.ErrNoRows) {
		return &ValidationError{"categoryId", "does not exist"}
	}
	if err != nil {
		return err
	}
	if err := txn.CheckCategory(t.Type, txn.CategoryKind(c.Kind)); err != nil {
		return domainError(err)
	}
	if c.ArchivedAt.Valid {
		return &ConflictError{"The category is archived."}
	}
	return nil
}

func fromRow(r db.Transaction) txn.Txn {
	t := txn.Txn{
		Type: txn.Type(r.Type), Amount: money.EURCents(r.AmountCents), Direction: balance.Direction(r.Direction.String),
		Date: r.Date.Time, SourceID: r.SourceID, AddsToBudget: r.AddsToBudget,
	}
	if r.ToSourceID.Valid {
		t.ToSourceID = &r.ToSourceID.UUID
	}
	if r.CategoryID.Valid {
		t.CategoryID = &r.CategoryID.UUID
	}
	if r.IncomeKind.Valid {
		k := txn.IncomeKind(r.IncomeKind.String)
		t.IncomeKind = &k
	}
	if r.Note.Valid {
		t.Note = &r.Note.String
	}
	return t
}

func domainError(err error) error {
	var ve *txn.ValidationError
	if errors.As(err, &ve) {
		return &ValidationError{ve.Field, ve.Message}
	}
	return err
}

func date(t txn.Txn) pgtype.Date { return pgtype.Date{Time: t.Date, Valid: true} }

func nullUUID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}

func incomeKind(k *txn.IncomeKind) pgtype.Text {
	if k == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(*k), Valid: true}
}

type ListQuery struct {
	txn.Filter
	Type       *string
	SourceID   *uuid.UUID
	CategoryID *uuid.UUID
	Text       *string
	Cursor     *string
	Limit      *int
}

type Page struct {
	Items      []db.Transaction
	NextCursor *string
	Totals     *Totals
}

// Totals sums expenses and incomes over every row the filters match.
type Totals struct {
	SpentCents    int64
	ReceivedCents int64
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// filterParams validates the filters and turns them into the parameters the list, its totals and the export share.
func (lq ListQuery) filterParams(userID uuid.UUID) (db.SumTransactionsParams, error) {
	var none db.SumTransactionsParams
	if err := lq.Validate(); err != nil {
		return none, domainError(err)
	}
	if lq.Type != nil && !slices.Contains([]txn.Type{txn.Expense, txn.Income, txn.Transfer, txn.Adjustment}, txn.Type(*lq.Type)) {
		return none, &ValidationError{"type", "must be expense, income, transfer or adjustment"}
	}
	p := db.SumTransactionsParams{
		UserID: userID, Type: text(lq.Type), SourceID: nullUUID(lq.SourceID), CategoryID: nullUUID(lq.CategoryID),
		MinCents: pgInt8(lq.MinCents), MaxCents: pgInt8(lq.MaxCents),
	}
	if lq.From != nil {
		p.FromDate = pgtype.Date{Time: *lq.From, Valid: true}
	}
	if lq.To != nil {
		p.ToDate = pgtype.Date{Time: *lq.To, Valid: true}
	}
	if lq.Text != nil {
		t := strings.TrimSpace(*lq.Text)
		if utf8.RuneCountInString(t) > 200 {
			return none, &ValidationError{"q", "must be at most 200 characters"}
		}
		if t != "" {
			p.Pattern = pgtype.Text{String: "%" + likeEscaper.Replace(t) + "%", Valid: true}
		}
	}
	return p, nil
}

// List returns one page in (date desc, id desc) order, keyed on the last row of the previous page.
func (s *Transactions) List(ctx context.Context, userID uuid.UUID, lq ListQuery) (Page, error) {
	f, err := lq.filterParams(userID)
	if err != nil {
		return Page{}, err
	}
	limit := 50
	if lq.Limit != nil {
		if *lq.Limit < 1 || *lq.Limit > 200 {
			return Page{}, &ValidationError{"limit", "must be between 1 and 200"}
		}
		limit = *lq.Limit
	}
	p := db.ListTransactionsParams{
		UserID: f.UserID, FromDate: f.FromDate, ToDate: f.ToDate, Type: f.Type, SourceID: f.SourceID,
		CategoryID: f.CategoryID, MinCents: f.MinCents, MaxCents: f.MaxCents, Pattern: f.Pattern,
		RowLimit: int32(limit + 1),
	}
	if lq.Cursor != nil {
		c, err := txn.DecodeCursor(*lq.Cursor)
		if err != nil {
			return Page{}, domainError(err)
		}
		p.CursorDate = pgtype.Date{Time: c.Date, Valid: true}
		p.CursorID = uuid.NullUUID{UUID: c.ID, Valid: true}
	}
	q := db.New(s.pool)
	rows, err := q.ListTransactions(ctx, p)
	if err != nil {
		return Page{}, err
	}
	page := Page{Items: make([]db.Transaction, 0, min(len(rows), limit))}
	if lq.Cursor == nil {
		sum, err := q.SumTransactions(ctx, f)
		if err != nil {
			return Page{}, err
		}
		page.Totals = &Totals{SpentCents: sum.SpentCents, ReceivedCents: sum.ReceivedCents}
	}
	for i, r := range rows {
		if i == limit {
			last := page.Items[limit-1]
			next := txn.Cursor{Date: last.Date.Time, ID: last.ID}.Encode()
			page.NextCursor = &next
			break
		}
		page.Items = append(page.Items, r.Transaction)
	}
	return page, nil
}

func pgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}
