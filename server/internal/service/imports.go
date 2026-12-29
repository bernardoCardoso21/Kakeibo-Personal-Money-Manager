package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

type Imports struct {
	pool *pgxpool.Pool
}

func NewImports(pool *pgxpool.Pool) *Imports { return &Imports{pool: pool} }

type ImportStatus string

const (
	ImportNew               ImportStatus = "new"
	ImportImported          ImportStatus = "imported"
	ImportPossibleDuplicate ImportStatus = "possibleDuplicate"
	ImportError             ImportStatus = "error"
)

type ImportPreview struct {
	Columns []string
	Sample  [][]string
	Mapping csvimport.Mapping
	Rows    []ImportPreviewRow
}

// ImportPreviewRow is a row of the file. With status error only Line and Err are meaningful.
type ImportPreviewRow struct {
	csvimport.Row
	Status      ImportStatus
	Key         string
	Suggestion  ImportSuggestion
	DuplicateOf *ImportDuplicate
}

// ImportSuggestion is how to record a row. IncomeKind is nil for expenses.
type ImportSuggestion struct {
	CategoryID uuid.UUID
	IncomeKind *txn.IncomeKind
}

type ImportDuplicate struct {
	ID   uuid.UUID
	Date time.Time
	Note *string
}

// ImportRow is a row to store. Amount is signed from the point of view of the imported source.
type ImportRow struct {
	Key           string
	Type          txn.Type
	Date          time.Time
	Amount        money.Money
	Note          *string
	CategoryID    *uuid.UUID
	IncomeKind    *txn.IncomeKind
	AddsToBudget  *bool
	OtherSourceID *uuid.UUID
}

type ImportInput struct {
	SourceID uuid.UUID
	FileName string
	Mapping  csvimport.Mapping
	Rows     []ImportRow
}

// ImportResult has no ID when nothing was stored.
type ImportResult struct {
	ID                *uuid.UUID
	Imported, Skipped int
}

// storedMapping fixes the JSON of saved mappings. It must keep the fields of csvimport.Mapping to convert to it.
type storedMapping struct {
	Delimiter   string               `json:"delimiter"`
	HeaderLine  int                  `json:"headerLine"`
	Date        int                  `json:"date"`
	DateFormat  csvimport.DateFormat `json:"dateFormat"`
	Description int                  `json:"description"`
	DecimalSep  string               `json:"decimalSep"`
	Amount      *int                 `json:"amount,omitempty"`
	Debit       *int                 `json:"debit,omitempty"`
	Credit      *int                 `json:"credit,omitempty"`
}

// Preview reads the file and classifies its rows without storing anything.
func (s *Imports) Preview(ctx context.Context, userID, sourceID uuid.UUID, content string, mapping *csvimport.Mapping) (ImportPreview, error) {
	var out ImportPreview
	err := inSnapshot(ctx, s.pool, func(q *db.Queries) error {
		source, err := q.GetSource(ctx, db.GetSourceParams{UserID: userID, ID: sourceID})
		if errors.Is(err, pgx.ErrNoRows) {
			return &ValidationError{"sourceId", "does not exist"}
		}
		if err != nil {
			return err
		}
		if source.Source.ArchivedAt.Valid {
			return &ConflictError{"The source is archived; unarchive it before importing."}
		}
		var saved *csvimport.Mapping
		if mapping == nil {
			if saved, err = savedMapping(ctx, q, userID, sourceID); err != nil {
				return err
			}
		}
		table, used, err := parseImport(content, mapping, saved)
		if err != nil {
			return importError(err)
		}
		out = ImportPreview{Columns: table.Columns, Sample: table.Sample, Mapping: used}
		out.Rows, err = classify(ctx, q, userID, sourceID, table.Rows)
		return err
	})
	return out, err
}

func savedMapping(ctx context.Context, q *db.Queries, userID, sourceID uuid.UUID) (*csvimport.Mapping, error) {
	raw, err := q.GetImportMapping(ctx, db.GetImportMappingParams{UserID: userID, SourceID: sourceID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var stored storedMapping
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, err
	}
	m := csvimport.Mapping(stored)
	return &m, nil
}

// parseImport reads content with the requested mapping, else the saved one if it still fits, else a detected one.
func parseImport(content string, requested, saved *csvimport.Mapping) (csvimport.Table, csvimport.Mapping, error) {
	if requested != nil {
		table, err := csvimport.Parse(content, *requested)
		return table, *requested, err
	}
	if saved != nil {
		table, err := csvimport.Parse(content, *saved)
		if err == nil && slices.ContainsFunc(table.Rows, func(r csvimport.Row) bool { return r.Err == "" }) {
			return table, *saved, nil
		}
	}
	detected, err := csvimport.Detect(content)
	if err != nil {
		return csvimport.Table{}, csvimport.Mapping{}, err
	}
	table, err := csvimport.Parse(content, detected)
	return table, detected, err
}

func importError(err error) error {
	switch {
	case errors.Is(err, csvimport.ErrTooLarge):
		return &ValidationError{"content", "must be at most 2 MiB"}
	case errors.Is(err, csvimport.ErrTooManyRows):
		return &ValidationError{"content", fmt.Sprintf("must have at most %d rows", csvimport.MaxRows)}
	case errors.Is(err, csvimport.ErrEmpty):
		return &ValidationError{"content", "has no data rows"}
	}
	return domainError(err)
}

func classify(ctx context.Context, q *db.Queries, userID, sourceID uuid.UUID, rows []csvimport.Row) ([]ImportPreviewRow, error) {
	keys := csvimport.Keys(sourceID, rows)
	known, err := q.ListImportedKeys(ctx, db.ListImportedKeysParams{UserID: userID, Keys: keys})
	if err != nil {
		return nil, err
	}
	imported := make(map[string]bool, len(known))
	for _, k := range known {
		imported[k] = true
	}
	duplicates, err := findDuplicates(ctx, q, userID, sourceID, rows, func(i int) bool { return imported[keys[i]] })
	if err != nil {
		return nil, err
	}
	suggest, err := suggestions(ctx, q, userID, rows)
	if err != nil {
		return nil, err
	}
	out := make([]ImportPreviewRow, len(rows))
	for i, r := range rows {
		out[i] = ImportPreviewRow{Row: r, Key: keys[i], Status: ImportNew}
		if r.Err != "" {
			out[i].Status = ImportError
			continue
		}
		out[i].Suggestion = suggest(r)
		if imported[keys[i]] {
			out[i].Status = ImportImported
		} else if d, ok := duplicates[i]; ok {
			out[i].Status, out[i].DuplicateOf = ImportPossibleDuplicate, &d
		}
	}
	return out, nil
}

// findDuplicates maps row index to the existing transaction the row may repeat.
func findDuplicates(ctx context.Context, q *db.Queries, userID, sourceID uuid.UUID, rows []csvimport.Row, skip func(i int) bool) (map[int]ImportDuplicate, error) {
	var from, to time.Time
	for _, r := range rows {
		if r.Err != "" {
			continue
		}
		if from.IsZero() || r.Date.Before(from) {
			from = r.Date
		}
		if r.Date.After(to) {
			to = r.Date
		}
	}
	if from.IsZero() {
		return nil, nil
	}
	candidates, err := q.ListDuplicateCandidates(ctx, db.ListDuplicateCandidatesParams{
		UserID: userID, SourceID: sourceID,
		FromDate: pgDate(from.AddDate(0, 0, -csvimport.DuplicateDays)), ToDate: pgDate(to.AddDate(0, 0, csvimport.DuplicateDays)),
	})
	if err != nil {
		return nil, err
	}
	existing := make([]csvimport.Existing, len(candidates))
	byID := make(map[uuid.UUID]ImportDuplicate, len(candidates))
	for i, c := range candidates {
		existing[i] = csvimport.Existing{ID: c.ID, Date: c.Date.Time, Cents: c.DeltaCents}
		d := ImportDuplicate{ID: c.ID, Date: c.Date.Time}
		if c.Note.Valid {
			d.Note = &c.Note.String
		}
		byID[c.ID] = d
	}
	out := map[int]ImportDuplicate{}
	for i, id := range csvimport.MatchDuplicates(rows, skip, existing) {
		out[i] = byID[id]
	}
	return out, nil
}

// suggestions returns how to record a row: like the latest transaction with its description, else under "Other".
func suggestions(ctx context.Context, q *db.Queries, userID uuid.UUID, rows []csvimport.Row) (func(csvimport.Row) ImportSuggestion, error) {
	seen := map[string]bool{}
	descriptions := []string{}
	for _, r := range rows {
		if r.Err == "" && r.Description != "" && !seen[r.Description] {
			seen[r.Description] = true
			descriptions = append(descriptions, r.Description)
		}
	}
	matches, err := q.SuggestImportCategories(ctx, db.SuggestImportCategoriesParams{UserID: userID, Descriptions: descriptions})
	if err != nil {
		return nil, err
	}
	otherExpense, err := q.FallbackCategory(ctx, db.FallbackCategoryParams{UserID: userID, Kind: string(txn.ExpenseCategory)})
	if err != nil {
		return nil, err
	}
	otherIncome, err := q.FallbackCategory(ctx, db.FallbackCategoryParams{UserID: userID, Kind: string(txn.IncomeCategory)})
	if err != nil {
		return nil, err
	}
	type key struct {
		t           txn.Type
		description string
	}
	found := make(map[key]ImportSuggestion, len(matches))
	for _, m := range matches {
		s := ImportSuggestion{CategoryID: m.CategoryID.UUID}
		if m.IncomeKind.Valid {
			kind := txn.IncomeKind(m.IncomeKind.String)
			s.IncomeKind = &kind
		}
		found[key{txn.Type(m.Type), m.Description}] = s
	}
	return func(r csvimport.Row) ImportSuggestion {
		t, fallback := txn.Expense, ImportSuggestion{CategoryID: otherExpense}
		if r.Cents > 0 {
			regular := txn.Regular
			t, fallback = txn.Income, ImportSuggestion{CategoryID: otherIncome, IncomeKind: &regular}
		}
		if s, ok := found[key{t, r.Description}]; ok {
			return s
		}
		return fallback
	}, nil
}

// Create stores the rows in one database transaction, skipping the ones already imported.
func (s *Imports) Create(ctx context.Context, userID uuid.UUID, in ImportInput) (ImportResult, error) {
	fileName := strings.TrimSpace(in.FileName)
	if fileName == "" || utf8.RuneCountInString(fileName) > 255 {
		return ImportResult{}, &ValidationError{"fileName", "must be 1 to 255 characters"}
	}
	if hasControl(fileName) {
		return ImportResult{}, &ValidationError{"fileName", "must not contain control characters"}
	}
	if err := in.Mapping.Validate(); err != nil {
		return ImportResult{}, domainError(err)
	}
	mapping, err := json.Marshal(storedMapping(in.Mapping))
	if err != nil {
		return ImportResult{}, err
	}
	txs, err := importTxns(in)
	if err != nil {
		return ImportResult{}, err
	}
	var out ImportResult
	err = inTx(ctx, s.pool, func(q *db.Queries) error {
		wanted := map[uuid.UUID]string{in.SourceID: "sourceId"}
		for i, r := range in.Rows {
			if r.OtherSourceID != nil && wanted[*r.OtherSourceID] == "" {
				wanted[*r.OtherSourceID] = rowField(i, "otherSourceId")
			}
		}
		if err := lockSources(ctx, q, userID, nil, wanted); err != nil {
			return err
		}
		if err := checkImportCategories(ctx, q, userID, txs); err != nil {
			return err
		}
		if err := q.SaveImportMapping(ctx, db.SaveImportMappingParams{UserID: userID, SourceID: in.SourceID, Mapping: mapping}); err != nil {
			return err
		}
		id, err := q.CreateImport(ctx, db.CreateImportParams{UserID: userID, SourceID: in.SourceID, FileName: fileName})
		if err != nil {
			return err
		}
		imported, err := insertImported(ctx, q, userID, id, in.Rows, txs)
		if err != nil {
			return err
		}
		out = ImportResult{ID: &id, Imported: imported, Skipped: len(txs) - imported}
		if imported == 0 {
			out.ID = nil
			_, err = q.DeleteImport(ctx, db.DeleteImportParams{UserID: userID, ID: id})
		}
		return err
	})
	if err != nil {
		return ImportResult{}, err
	}
	return out, nil
}

func hasControl(s string) bool { return strings.ContainsFunc(s, unicode.IsControl) }

func rowField(i int, field string) string { return fmt.Sprintf("rows[%d].%s", i, field) }

// rowError names row i in a validation or conflict error.
func rowError(i int, err error) error {
	var ve *ValidationError
	if errors.As(err, &ve) {
		return &ValidationError{rowField(i, ve.Field), ve.Message}
	}
	var ce *ConflictError
	if errors.As(err, &ce) {
		return &ConflictError{fmt.Sprintf("rows[%d]: %s", i, ce.Detail)}
	}
	return err
}

func importTxns(in ImportInput) ([]txn.Txn, error) {
	if len(in.Rows) == 0 || len(in.Rows) > csvimport.MaxRows {
		return nil, &ValidationError{"rows", fmt.Sprintf("must have 1 to %d rows", csvimport.MaxRows)}
	}
	out := make([]txn.Txn, len(in.Rows))
	seen := make(map[string]bool, len(in.Rows))
	for i, r := range in.Rows {
		if seen[r.Key] {
			return nil, &ValidationError{rowField(i, "key"), "must not repeat"}
		}
		seen[r.Key] = true
		t, err := r.txn(in.SourceID)
		if err != nil {
			return nil, rowError(i, err)
		}
		out[i] = t
	}
	return out, nil
}

var importKey = regexp.MustCompile(`^[0-9a-f]{64}$`)

func (r ImportRow) txn(sourceID uuid.UUID) (txn.Txn, error) {
	if !importKey.MatchString(r.Key) {
		return txn.Txn{}, &ValidationError{"key", "must be the key from the preview"}
	}
	if r.Note != nil && hasControl(*r.Note) {
		return txn.Txn{}, &ValidationError{"note", "must not contain control characters"}
	}
	cents := r.Amount.Cents()
	switch {
	case cents == 0:
		return txn.Txn{}, &ValidationError{"amount.amountCents", "must not be zero"}
	case r.Type == txn.Expense && cents > 0:
		return txn.Txn{}, &ValidationError{"type", "must be income or transfer for a positive amount"}
	case r.Type == txn.Income && cents < 0:
		return txn.Txn{}, &ValidationError{"type", "must be expense or transfer for a negative amount"}
	}
	amount := money.New(max(cents, -cents), r.Amount.Currency())
	switch r.Type {
	case txn.Expense, txn.Income:
		return r.entry(sourceID, amount)
	case txn.Transfer:
		return r.transfer(sourceID, amount)
	}
	return txn.Txn{}, &ValidationError{"type", "must be expense, income or transfer"}
}

func (r ImportRow) entry(sourceID uuid.UUID, amount money.Money) (txn.Txn, error) {
	if r.OtherSourceID != nil {
		return txn.Txn{}, &ValidationError{"otherSourceId", "only applies to transfers"}
	}
	if r.CategoryID == nil {
		return txn.Txn{}, &ValidationError{"categoryId", "is required"}
	}
	kind, adds := r.IncomeKind, r.AddsToBudget
	if r.Type == txn.Income {
		// NewEntry lets extra incomes add to the budget by default; an import only does so when asked.
		if kind == nil {
			regular := txn.Regular
			kind = &regular
		}
		if adds == nil {
			adds = new(bool)
		}
	}
	t, err := txn.NewEntry(txn.EntryInput{
		Type: r.Type, Amount: amount, Date: r.Date, SourceID: sourceID, CategoryID: *r.CategoryID,
		IncomeKind: kind, AddsToBudget: adds, Note: r.Note,
	})
	return t, domainError(err)
}

func (r ImportRow) transfer(sourceID uuid.UUID, amount money.Money) (txn.Txn, error) {
	switch {
	case r.CategoryID != nil:
		return txn.Txn{}, &ValidationError{"categoryId", "does not apply to transfers"}
	case r.IncomeKind != nil:
		return txn.Txn{}, &ValidationError{"incomeKind", "only applies to incomes"}
	case r.AddsToBudget != nil:
		return txn.Txn{}, &ValidationError{"addsToBudget", "only applies to extra incomes"}
	case r.OtherSourceID == nil:
		return txn.Txn{}, &ValidationError{"otherSourceId", "is required for transfers"}
	case *r.OtherSourceID == sourceID:
		return txn.Txn{}, &ValidationError{"otherSourceId", "must differ from the source"}
	}
	in := txn.TransferInput{From: sourceID, To: *r.OtherSourceID, Amount: amount, Date: r.Date, Note: r.Note}
	if r.Amount.IsPositive() {
		in.From, in.To = in.To, in.From
	}
	t, err := txn.NewTransfer(in)
	return t, domainError(err)
}

func checkImportCategories(ctx context.Context, q *db.Queries, userID uuid.UUID, txs []txn.Txn) error {
	type use struct {
		id uuid.UUID
		t  txn.Type
	}
	checked := map[use]bool{}
	for i, t := range txs {
		if t.CategoryID == nil || checked[use{*t.CategoryID, t.Type}] {
			continue
		}
		if err := checkCategory(ctx, q, userID, t); err != nil {
			return rowError(i, err)
		}
		checked[use{*t.CategoryID, t.Type}] = true
	}
	return nil
}

// insertImported stores txs, which match rows by index, and returns how many were not imported before.
func insertImported(ctx context.Context, q *db.Queries, userID, importID uuid.UUID, rows []ImportRow, txs []txn.Txn) (int, error) {
	params := make([]db.CreateImportedTransactionsParams, len(txs))
	for i, t := range txs {
		params[i] = db.CreateImportedTransactionsParams{
			UserID: userID, Type: string(t.Type), AmountCents: t.Amount.Cents(), Date: date(t),
			SourceID: t.SourceID, ToSourceID: nullUUID(t.ToSourceID), CategoryID: nullUUID(t.CategoryID),
			IncomeKind: incomeKind(t.IncomeKind), AddsToBudget: t.AddsToBudget, Note: text(t.Note),
			ImportID: nullUUID(&importID), ImportKey: pgtype.Text{String: rows[i].Key, Valid: true},
		}
	}
	imported := 0
	var failed error
	q.CreateImportedTransactions(ctx, params).QueryRow(func(_ int, _ uuid.UUID, err error) {
		switch {
		case err == nil:
			imported++
		case failed == nil && !errors.Is(err, pgx.ErrNoRows):
			failed = err
		}
	})
	return imported, failed
}

// List returns the latest imports, newest first.
func (s *Imports) List(ctx context.Context, userID uuid.UUID) ([]db.ListImportsRow, error) {
	return db.New(s.pool).ListImports(ctx, userID)
}

// Undo deletes every transaction the import created, including ones edited since, and its record.
func (s *Imports) Undo(ctx context.Context, userID, id uuid.UUID) error {
	return inTx(ctx, s.pool, func(q *db.Queries) error {
		// Deleting a source reaches the import before its transactions, so lock them in that order too.
		if _, err := q.LockImport(ctx, db.LockImportParams{UserID: userID, ID: id}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		rows, err := q.LockImportTransactions(ctx, db.LockImportTransactionsParams{UserID: userID, ImportID: nullUUID(&id)})
		if err != nil {
			return err
		}
		held := map[uuid.UUID]string{}
		for _, r := range rows {
			held[r.SourceID] = ""
			if r.ToSourceID.Valid {
				held[r.ToSourceID.UUID] = ""
			}
		}
		if err := lockSources(ctx, q, userID, held, nil); err != nil {
			return err
		}
		if err := q.DeleteImportTransactions(ctx, db.DeleteImportTransactionsParams{UserID: userID, ImportID: nullUUID(&id)}); err != nil {
			return err
		}
		n, err := q.DeleteImport(ctx, db.DeleteImportParams{UserID: userID, ID: id})
		if err == nil && n == 0 {
			return ErrNotFound
		}
		return err
	})
}
