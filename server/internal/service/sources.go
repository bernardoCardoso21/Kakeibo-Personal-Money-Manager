package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Sources struct {
	pool *pgxpool.Pool
	now  func() time.Time
	loc  *time.Location
}

func NewSources(pool *pgxpool.Pool, now func() time.Time, loc *time.Location) *Sources {
	return &Sources{pool: pool, now: now, loc: loc}
}

// SourceFields carries a create or a partial update; nil fields are left unchanged (or defaulted on create).
type SourceFields struct {
	Name           *string
	Kind           *string
	OpeningBalance *money.Money
	Color          *string
	Icon           *string
}

// MaxAbsCents bounds stored amounts (±€10 trillion) so balance sums cannot overflow int64.
const MaxAbsCents = 1_000_000_000_000_000

func validAmount(field string, m money.Money) error {
	if m.Currency() != money.EUR {
		return &ValidationError{field + ".currency", "must be EUR"}
	}
	if c := m.Cents(); c > MaxAbsCents || c < -MaxAbsCents {
		return &ValidationError{field + ".amountCents", "must be within ±1000000000000000"}
	}
	return nil
}

func (f *SourceFields) empty() bool {
	return f.Name == nil && f.Kind == nil && f.OpeningBalance == nil && f.Color == nil && f.Icon == nil
}

var sourceKinds = map[string]bool{"bank": true, "marketplace": true, "platform": true, "cash": true, "savings": true}

func (f *SourceFields) validate() error {
	if f.Name != nil {
		n := strings.TrimSpace(*f.Name)
		if n == "" || utf8.RuneCountInString(n) > 100 {
			return &ValidationError{"name", "must be 1 to 100 characters"}
		}
		f.Name = &n
	}
	if f.Kind != nil && !sourceKinds[*f.Kind] {
		return &ValidationError{"kind", "must be one of bank, marketplace, platform, cash, savings"}
	}
	if f.OpeningBalance != nil {
		if err := validAmount("openingBalance", *f.OpeningBalance); err != nil {
			return err
		}
	}
	if f.Color != nil && (*f.Color == "" || utf8.RuneCountInString(*f.Color) > 32) {
		return &ValidationError{"color", "must be 1 to 32 characters"}
	}
	if f.Icon != nil && (*f.Icon == "" || utf8.RuneCountInString(*f.Icon) > 64) {
		return &ValidationError{"icon", "must be 1 to 64 characters"}
	}
	return nil
}

func (s *Sources) List(ctx context.Context, userID uuid.UUID, includeArchived bool) ([]db.ListSourcesRow, error) {
	return db.New(s.pool).ListSources(ctx, db.ListSourcesParams{UserID: userID, IncludeArchived: includeArchived})
}

func (s *Sources) Get(ctx context.Context, userID, id uuid.UUID) (db.GetSourceRow, error) {
	return getSource(ctx, db.New(s.pool), userID, id)
}

func (s *Sources) Create(ctx context.Context, userID uuid.UUID, f SourceFields) (db.GetSourceRow, error) {
	if f.Name == nil {
		return db.GetSourceRow{}, &ValidationError{"name", "is required"}
	}
	if f.Kind == nil {
		return db.GetSourceRow{}, &ValidationError{"kind", "is required"}
	}
	if err := f.validate(); err != nil {
		return db.GetSourceRow{}, err
	}
	var opening int64
	if f.OpeningBalance != nil {
		opening = f.OpeningBalance.Cents()
	}
	q := db.New(s.pool)
	id, err := q.CreateSource(ctx, db.CreateSourceParams{
		UserID: userID, Name: *f.Name, Kind: *f.Kind, OpeningBalanceCents: opening,
		Color: text(f.Color), Icon: text(f.Icon),
	})
	if err != nil {
		return db.GetSourceRow{}, err
	}
	return getSource(ctx, q, userID, id)
}

// Update edits a source. Archived sources are read-only history and return a conflict.
func (s *Sources) Update(ctx context.Context, userID, id uuid.UUID, f SourceFields) (db.GetSourceRow, error) {
	if f.empty() {
		return db.GetSourceRow{}, &ValidationError{"body", "must set at least one field"}
	}
	if err := f.validate(); err != nil {
		return db.GetSourceRow{}, err
	}
	p := db.UpdateSourceParams{
		Name: text(f.Name), Kind: text(f.Kind), Color: text(f.Color), Icon: text(f.Icon),
		UserID: userID, ID: id,
	}
	if f.OpeningBalance != nil {
		p.OpeningBalanceCents = pgtype.Int8{Int64: f.OpeningBalance.Cents(), Valid: true}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return db.GetSourceRow{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)
	if err := lockActiveSource(ctx, q, userID, id, "The source is archived; unarchive it before editing."); err != nil {
		return db.GetSourceRow{}, err
	}
	if _, err := q.UpdateSource(ctx, p); err != nil {
		return db.GetSourceRow{}, err
	}
	row, err := getSource(ctx, q, userID, id)
	if err != nil {
		return db.GetSourceRow{}, err
	}
	return row, tx.Commit(ctx)
}

func lockActiveSource(ctx context.Context, q *db.Queries, userID, id uuid.UUID, archivedDetail string) error {
	archivedAt, err := q.LockSource(ctx, db.LockSourceParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if archivedAt.Valid {
		return &ConflictError{archivedDetail}
	}
	return nil
}

func (s *Sources) SetArchived(ctx context.Context, userID, id uuid.UUID, archived bool) (db.GetSourceRow, error) {
	q := db.New(s.pool)
	n, err := q.SetSourceArchived(ctx, db.SetSourceArchivedParams{Archived: archived, UserID: userID, ID: id})
	if err != nil {
		return db.GetSourceRow{}, err
	}
	if n == 0 {
		return db.GetSourceRow{}, ErrNotFound
	}
	return getSource(ctx, q, userID, id)
}

// Delete hard-deletes a source with no transactions. The foreign keys from transactions enforce the rule.
func (s *Sources) Delete(ctx context.Context, userID, id uuid.UUID) error {
	n, err := db.New(s.pool).DeleteSource(ctx, db.DeleteSourceParams{UserID: userID, ID: id})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		if pgErr.TableName == "recurring_rules" {
			return &ConflictError{"The source is used by recurring rules; delete them or archive the source instead."}
		}
		return &ConflictError{"The source has transactions; archive it instead."}
	}
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

type AdjustInput struct {
	Actual money.Money
	Date   *time.Time // local calendar date; nil means today in APP_TIMEZONE
	Note   *string
}

// Adjust reconciles a source to its actual balance with one adjustment transaction, or none when it already matches.
func (s *Sources) Adjust(ctx context.Context, userID, id uuid.UUID, in AdjustInput) (db.GetSourceRow, *db.Transaction, error) {
	if err := validAmount("actualBalance", in.Actual); err != nil {
		return db.GetSourceRow{}, nil, err
	}
	if in.Note != nil && utf8.RuneCountInString(*in.Note) > 500 {
		return db.GetSourceRow{}, nil, &ValidationError{"note", "must be at most 500 characters"}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return db.GetSourceRow{}, nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	q := db.New(tx)

	if err := lockActiveSource(ctx, q, userID, id, "The source is archived; unarchive it before adjusting."); err != nil {
		return db.GetSourceRow{}, nil, err
	}
	current, err := q.SourceBalance(ctx, db.SourceBalanceParams{UserID: userID, ID: id})
	if err != nil {
		return db.GetSourceRow{}, nil, err
	}
	adj, needed, err := balance.AdjustmentFor(money.EURCents(current), in.Actual)
	if err != nil {
		return db.GetSourceRow{}, nil, fmt.Errorf("adjust: %w", err)
	}
	var created *db.Transaction
	if needed {
		date := s.today()
		if in.Date != nil {
			date = *in.Date
		}
		t, err := q.CreateAdjustment(ctx, db.CreateAdjustmentParams{
			UserID: userID, SourceID: id, AmountCents: adj.Amount.Cents(),
			Direction: pgtype.Text{String: string(adj.Direction), Valid: true},
			Date:      pgtype.Date{Time: date, Valid: true},
			Note:      text(in.Note),
		})
		if err != nil {
			return db.GetSourceRow{}, nil, err
		}
		created = &t
	}
	row, err := getSource(ctx, q, userID, id)
	if err != nil {
		return db.GetSourceRow{}, nil, err
	}
	return row, created, tx.Commit(ctx)
}

func (s *Sources) today() time.Time {
	y, m, d := s.now().In(s.loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func getSource(ctx context.Context, q *db.Queries, userID, id uuid.UUID) (db.GetSourceRow, error) {
	row, err := q.GetSource(ctx, db.GetSourceParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.GetSourceRow{}, ErrNotFound
	}
	return row, err
}

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}
