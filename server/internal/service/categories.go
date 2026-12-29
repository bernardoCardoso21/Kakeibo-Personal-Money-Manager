package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/tax"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Categories struct {
	pool *pgxpool.Pool
}

func NewCategories(pool *pgxpool.Pool) *Categories { return &Categories{pool: pool} }

// CategoryFields carries a create or a partial update; nil fields are left unchanged (or defaulted on create).
type CategoryFields struct {
	Name      *string
	Kind      *string
	Color     *string
	Icon      *string
	SortOrder *int
	SetTax    bool // on update, replaces the tax settings; a nil Tax clears them
	Tax       *CategoryTax
}

// CategoryTax is a rate on an income category; on an expense category it marks tax payments and has no rate.
type CategoryTax struct {
	RateBps *int
	From    time.Time
}

func (t *CategoryTax) validate(kind string) error {
	switch {
	case t.From.IsZero():
		return &ValidationError{"tax.from", "is required"}
	case kind == "expense" && t.RateBps != nil:
		return &ValidationError{"tax.rateBps", "applies to income categories only"}
	case kind == "income" && t.RateBps == nil:
		return &ValidationError{"tax.rateBps", "is required for income categories"}
	case t.RateBps != nil && (*t.RateBps < 1 || *t.RateBps > tax.MaxRateBps):
		return &ValidationError{"tax.rateBps", "must be 1 to 10000"}
	}
	return validYear("tax.from", t.From)
}

func (f *CategoryFields) validate() error {
	if f.Name != nil {
		n := strings.TrimSpace(*f.Name)
		if n == "" || utf8.RuneCountInString(n) > 60 {
			return &ValidationError{"name", "must be 1 to 60 characters"}
		}
		f.Name = &n
	}
	if f.Kind != nil && *f.Kind != "expense" && *f.Kind != "income" {
		return &ValidationError{"kind", "must be expense or income"}
	}
	if f.Color != nil && (*f.Color == "" || utf8.RuneCountInString(*f.Color) > 32) {
		return &ValidationError{"color", "must be 1 to 32 characters"}
	}
	if f.Icon != nil && (*f.Icon == "" || utf8.RuneCountInString(*f.Icon) > 64) {
		return &ValidationError{"icon", "must be 1 to 64 characters"}
	}
	if f.SortOrder != nil && (*f.SortOrder < math.MinInt32 || *f.SortOrder > math.MaxInt32) {
		return &ValidationError{"sortOrder", "is out of range"}
	}
	return nil
}

func (s *Categories) List(ctx context.Context, userID uuid.UUID, kind *string, includeArchived bool) ([]db.Category, error) {
	if kind != nil && *kind != "expense" && *kind != "income" {
		return nil, &ValidationError{"kind", "must be expense or income"}
	}
	return db.New(s.pool).ListCategories(ctx, db.ListCategoriesParams{
		UserID: userID, Kind: text(kind), IncludeArchived: includeArchived,
	})
}

func (s *Categories) Create(ctx context.Context, userID uuid.UUID, f CategoryFields) (db.Category, error) {
	if f.Name == nil {
		return db.Category{}, &ValidationError{"name", "is required"}
	}
	if f.Kind == nil {
		return db.Category{}, &ValidationError{"kind", "is required"}
	}
	if err := f.validate(); err != nil {
		return db.Category{}, err
	}
	p := db.CreateCategoryParams{
		UserID: userID, Name: *f.Name, Kind: *f.Kind, Color: text(f.Color), Icon: text(f.Icon), SortOrder: int4(f.SortOrder),
	}
	if f.Tax != nil {
		if err := f.Tax.validate(*f.Kind); err != nil {
			return db.Category{}, err
		}
		p.TaxRateBps, p.TaxPayments, p.TaxFrom = int4(f.Tax.RateBps), *f.Kind == "expense", pgDate(f.Tax.From)
	}
	c, err := db.New(s.pool).CreateCategory(ctx, p)
	return c, categoryError(err)
}

func (s *Categories) Update(ctx context.Context, userID, id uuid.UUID, f CategoryFields) (db.Category, error) {
	if f.Name == nil && f.Color == nil && f.Icon == nil && f.SortOrder == nil && !f.SetTax {
		return db.Category{}, &ValidationError{"body", "must set at least one field"}
	}
	if err := f.validate(); err != nil {
		return db.Category{}, err
	}
	q := db.New(s.pool)
	p := db.UpdateCategoryParams{
		Name: text(f.Name), Color: text(f.Color), Icon: text(f.Icon), SortOrder: int4(f.SortOrder),
		SetTax: f.SetTax, UserID: userID, ID: id,
	}
	if f.Tax != nil {
		// A category's kind never changes, so reading it outside the update is safe.
		current, err := q.GetCategory(ctx, db.GetCategoryParams{UserID: userID, ID: id})
		if err != nil {
			return db.Category{}, categoryError(err)
		}
		if err := f.Tax.validate(current.Kind); err != nil {
			return db.Category{}, err
		}
		p.TaxRateBps, p.TaxPayments, p.TaxFrom = int4(f.Tax.RateBps), current.Kind == "expense", pgDate(f.Tax.From)
	}
	c, err := q.UpdateCategory(ctx, p)
	return c, categoryError(err)
}

func (s *Categories) Archive(ctx context.Context, userID, id uuid.UUID) (db.Category, error) {
	q := db.New(s.pool)
	c, err := q.ArchiveCategory(ctx, db.ArchiveCategoryParams{UserID: userID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := q.GetCategory(ctx, db.GetCategoryParams{UserID: userID, ID: id}); err != nil {
			return db.Category{}, categoryError(err)
		}
		return db.Category{}, &ConflictError{"System categories cannot be archived."}
	}
	return c, categoryError(err)
}

func categoryError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "categories_active_name_key" {
		return &ConflictError{"A category of this kind with that name already exists."}
	}
	return err
}

func int4(v *int) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: int32(*v), Valid: true}
}
