package txn

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
)

type Type string

const (
	Expense    Type = "expense"
	Income     Type = "income"
	Transfer   Type = "transfer"
	Adjustment Type = "adjustment"
)

type IncomeKind string

const (
	Regular IncomeKind = "regular"
	Extra   IncomeKind = "extra"
)

type CategoryKind string

const (
	ExpenseCategory CategoryKind = "expense"
	IncomeCategory  CategoryKind = "income"
)

// MaxCents bounds stored amounts (€10 trillion) so balance sums cannot overflow int64.
const MaxCents = 1_000_000_000_000_000

const maxNoteRunes = 500

type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return e.Field + ": " + e.Message }

func invalid(field, msg string) error { return &ValidationError{Field: field, Message: msg} }

type Txn struct {
	Type         Type
	Amount       money.Money
	Direction    balance.Direction
	Date         time.Time
	SourceID     uuid.UUID
	ToSourceID   *uuid.UUID
	CategoryID   *uuid.UUID
	IncomeKind   *IncomeKind
	AddsToBudget bool
	Note         *string
}

type EntryInput struct {
	Type         Type
	Amount       money.Money
	Date         time.Time
	SourceID     uuid.UUID
	CategoryID   uuid.UUID
	IncomeKind   *IncomeKind
	AddsToBudget *bool
	Note         *string
}

// NewEntry validates an expense or an income. Extra incomes add to the budget unless told otherwise.
func NewEntry(in EntryInput) (Txn, error) {
	if in.Type != Expense && in.Type != Income {
		return Txn{}, invalid("type", "must be expense or income")
	}
	if in.Date.IsZero() {
		return Txn{}, invalid("date", "is required")
	}
	if err := checkAmount(in.Amount); err != nil {
		return Txn{}, err
	}
	note, err := normalizeNote(in.Note)
	if err != nil {
		return Txn{}, err
	}
	t := Txn{Type: in.Type, Amount: in.Amount, Date: in.Date, SourceID: in.SourceID, CategoryID: &in.CategoryID, Note: note}
	if in.Type == Expense {
		if in.IncomeKind != nil {
			return Txn{}, invalid("incomeKind", "only applies to incomes")
		}
		if in.AddsToBudget != nil {
			return Txn{}, invalid("addsToBudget", "only applies to extra incomes")
		}
		return t, nil
	}
	if in.IncomeKind == nil {
		return Txn{}, invalid("incomeKind", "is required for incomes")
	}
	if err := checkIncomeKind(*in.IncomeKind); err != nil {
		return Txn{}, err
	}
	kind := *in.IncomeKind
	t.IncomeKind = &kind
	adds, err := addsToBudget(kind, in.AddsToBudget)
	if err != nil {
		return Txn{}, err
	}
	t.AddsToBudget = adds
	return t, nil
}

type TransferInput struct {
	From, To uuid.UUID
	Amount   money.Money
	Date     time.Time
	Note     *string
}

func NewTransfer(in TransferInput) (Txn, error) {
	if in.From == in.To {
		return Txn{}, invalid("toSourceId", "must differ from the source")
	}
	if in.Date.IsZero() {
		return Txn{}, invalid("date", "is required")
	}
	if err := checkAmount(in.Amount); err != nil {
		return Txn{}, err
	}
	note, err := normalizeNote(in.Note)
	if err != nil {
		return Txn{}, err
	}
	to := in.To
	return Txn{Type: Transfer, Amount: in.Amount, Date: in.Date, SourceID: in.From, ToSourceID: &to, Note: note}, nil
}

// CheckCategory rejects a category whose kind does not match the transaction type.
func CheckCategory(t Type, k CategoryKind) error {
	if string(t) != string(k) {
		return invalid("categoryId", "must be an "+string(t)+" category")
	}
	return nil
}

// Patch is a partial update. Note is applied only when NoteSet is true; a nil Note then clears it.
type Patch struct {
	Amount       *money.Money
	Date         *time.Time
	SourceID     *uuid.UUID
	ToSourceID   *uuid.UUID
	CategoryID   *uuid.UUID
	IncomeKind   *IncomeKind
	AddsToBudget *bool
	Note         *string
	NoteSet      bool
}

func (p Patch) empty() bool {
	return p.Amount == nil && p.Date == nil && p.SourceID == nil && p.ToSourceID == nil && p.CategoryID == nil &&
		p.IncomeKind == nil && p.AddsToBudget == nil && !p.NoteSet
}

// Apply returns t with p merged in, revalidated as a whole. The type never changes.
func (t Txn) Apply(p Patch) (Txn, error) {
	if p.empty() {
		return Txn{}, invalid("body", "must change at least one field")
	}
	if err := p.allowedFor(t.Type); err != nil {
		return Txn{}, err
	}
	out := t
	if p.Amount != nil {
		if err := checkAmount(*p.Amount); err != nil {
			return Txn{}, err
		}
		out.Amount = *p.Amount
	}
	if p.Date != nil {
		out.Date = *p.Date
	}
	if p.SourceID != nil {
		out.SourceID = *p.SourceID
	}
	if p.ToSourceID != nil {
		to := *p.ToSourceID
		out.ToSourceID = &to
	}
	if p.CategoryID != nil {
		c := *p.CategoryID
		out.CategoryID = &c
	}
	if p.NoteSet {
		note, err := normalizeNote(p.Note)
		if err != nil {
			return Txn{}, err
		}
		out.Note = note
	}
	if t.Type == Transfer && out.ToSourceID != nil && *out.ToSourceID == out.SourceID {
		return Txn{}, invalid("toSourceId", "must differ from the source")
	}
	if t.Type == Income {
		kind := *t.IncomeKind
		if p.IncomeKind != nil {
			if err := checkIncomeKind(*p.IncomeKind); err != nil {
				return Txn{}, err
			}
			kind = *p.IncomeKind
		}
		out.IncomeKind = &kind
		becameExtra := kind == Extra && *t.IncomeKind != Extra
		requested := p.AddsToBudget
		if requested == nil && kind == Extra && !becameExtra {
			requested = &t.AddsToBudget
		}
		adds, err := addsToBudget(kind, requested)
		if err != nil {
			return Txn{}, err
		}
		out.AddsToBudget = adds
	}
	return out, nil
}

func (p Patch) allowedFor(t Type) error {
	switch t {
	case Expense:
		switch {
		case p.ToSourceID != nil:
			return invalid("toSourceId", "only applies to transfers")
		case p.IncomeKind != nil:
			return invalid("incomeKind", "only applies to incomes")
		case p.AddsToBudget != nil:
			return invalid("addsToBudget", "only applies to extra incomes")
		}
	case Income:
		if p.ToSourceID != nil {
			return invalid("toSourceId", "only applies to transfers")
		}
	case Transfer:
		switch {
		case p.CategoryID != nil:
			return invalid("categoryId", "does not apply to transfers")
		case p.IncomeKind != nil:
			return invalid("incomeKind", "only applies to incomes")
		case p.AddsToBudget != nil:
			return invalid("addsToBudget", "only applies to extra incomes")
		}
	case Adjustment:
		const msg = "adjustments only allow date and note changes"
		switch {
		case p.Amount != nil:
			return invalid("amount", msg)
		case p.SourceID != nil:
			return invalid("sourceId", msg)
		case p.ToSourceID != nil:
			return invalid("toSourceId", msg)
		case p.CategoryID != nil:
			return invalid("categoryId", msg)
		case p.IncomeKind != nil:
			return invalid("incomeKind", msg)
		case p.AddsToBudget != nil:
			return invalid("addsToBudget", msg)
		}
	}
	return nil
}

func addsToBudget(kind IncomeKind, requested *bool) (bool, error) {
	if kind == Regular {
		if requested != nil && *requested {
			return false, invalid("addsToBudget", "only extra incomes can add to the budget")
		}
		return false, nil
	}
	if requested == nil {
		return true, nil
	}
	return *requested, nil
}

func checkIncomeKind(k IncomeKind) error {
	if k != Regular && k != Extra {
		return invalid("incomeKind", "must be regular or extra")
	}
	return nil
}

func checkAmount(m money.Money) error {
	if m.Currency() != money.EUR {
		return invalid("amount.currency", "must be EUR")
	}
	if c := m.Cents(); c <= 0 || c > MaxCents {
		return invalid("amount.amountCents", "must be between 1 and 1000000000000000")
	}
	return nil
}

func normalizeNote(note *string) (*string, error) {
	if note == nil {
		return nil, nil
	}
	n := strings.TrimSpace(*note)
	if n == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(n) > maxNoteRunes {
		return nil, invalid("note", "must be at most 500 characters")
	}
	return &n, nil
}
