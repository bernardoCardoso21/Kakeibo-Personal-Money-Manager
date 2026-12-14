package txn_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/money"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
)

var (
	day     = time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	bank1   = uuid.MustParse("00000000-0000-4000-8000-000000000001")
	bank2   = uuid.MustParse("00000000-0000-4000-8000-000000000002")
	food    = uuid.MustParse("00000000-0000-4000-8000-0000000000f0")
	salary  = uuid.MustParse("00000000-0000-4000-8000-0000000000a0")
	regular = txn.Regular
	extra   = txn.Extra
)

func ptr[T any](v T) *T { return &v }

func wantField(t *testing.T, err error, field string) {
	t.Helper()
	var ve *txn.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("error = %v, want *txn.ValidationError on %q", err, field)
	}
	if ve.Field != field {
		t.Fatalf("field = %q (%s), want %q", ve.Field, ve.Message, field)
	}
}

func expenseInput() txn.EntryInput {
	return txn.EntryInput{
		Type: txn.Expense, Amount: money.EURCents(1250), Date: day,
		SourceID: bank1, CategoryID: food,
	}
}

func incomeInput(kind *txn.IncomeKind) txn.EntryInput {
	return txn.EntryInput{
		Type: txn.Income, Amount: money.EURCents(20000), Date: day,
		SourceID: bank1, CategoryID: salary, IncomeKind: kind,
	}
}

func TestNewEntryExpense(t *testing.T) {
	in := expenseInput()
	in.Note = ptr("  Pro Tour booster box ")
	got, err := txn.NewEntry(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Type != txn.Expense || got.Amount.Cents() != 1250 || got.SourceID != bank1 {
		t.Errorf("got %+v", got)
	}
	if got.CategoryID == nil || *got.CategoryID != food {
		t.Errorf("category = %v, want %v", got.CategoryID, food)
	}
	if got.IncomeKind != nil || got.AddsToBudget || got.ToSourceID != nil {
		t.Errorf("expense carries income/transfer fields: %+v", got)
	}
	if got.Note == nil || *got.Note != "Pro Tour booster box" {
		t.Errorf("note = %v, want trimmed note", got.Note)
	}
}

func TestNewEntryIncomeDefaults(t *testing.T) {
	tests := []struct {
		name     string
		kind     *txn.IncomeKind
		adds     *bool
		wantAdds bool
	}{
		{"extra defaults to adding to the budget", &extra, nil, true},
		{"extra can opt out", &extra, ptr(false), false},
		{"extra explicit true", &extra, ptr(true), true},
		{"regular never adds", &regular, nil, false},
		{"regular explicit false", &regular, ptr(false), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := incomeInput(tt.kind)
			in.AddsToBudget = tt.adds
			got, err := txn.NewEntry(in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.IncomeKind == nil || *got.IncomeKind != *tt.kind {
				t.Errorf("incomeKind = %v, want %v", got.IncomeKind, *tt.kind)
			}
			if got.AddsToBudget != tt.wantAdds {
				t.Errorf("addsToBudget = %v, want %v", got.AddsToBudget, tt.wantAdds)
			}
		})
	}
}

func TestNewEntryRejects(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*txn.EntryInput)
		field  string
	}{
		{"transfer type", func(in *txn.EntryInput) { in.Type = txn.Transfer }, "type"},
		{"adjustment type", func(in *txn.EntryInput) { in.Type = txn.Adjustment }, "type"},
		{"unknown type", func(in *txn.EntryInput) { in.Type = "gift" }, "type"},
		{"zero amount", func(in *txn.EntryInput) { in.Amount = money.EURCents(0) }, "amount.amountCents"},
		{"negative amount", func(in *txn.EntryInput) { in.Amount = money.EURCents(-1) }, "amount.amountCents"},
		{"amount above bound", func(in *txn.EntryInput) { in.Amount = money.EURCents(txn.MaxCents + 1) }, "amount.amountCents"},
		{"non-EUR", func(in *txn.EntryInput) { in.Amount = money.New(100, "USD") }, "amount.currency"},
		{"expense with income kind", func(in *txn.EntryInput) { in.IncomeKind = &extra }, "incomeKind"},
		{"expense with addsToBudget", func(in *txn.EntryInput) { in.AddsToBudget = ptr(false) }, "addsToBudget"},
		{"note too long", func(in *txn.EntryInput) { in.Note = ptr(strings.Repeat("é", 501)) }, "note"},
		{"missing date", func(in *txn.EntryInput) { in.Date = time.Time{} }, "date"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := expenseInput()
			tt.mutate(&in)
			_, err := txn.NewEntry(in)
			wantField(t, err, tt.field)
		})
	}
}

func TestNewEntryIncomeRejects(t *testing.T) {
	t.Run("income without kind", func(t *testing.T) {
		_, err := txn.NewEntry(incomeInput(nil))
		wantField(t, err, "incomeKind")
	})
	t.Run("unknown kind", func(t *testing.T) {
		_, err := txn.NewEntry(incomeInput(ptr(txn.IncomeKind("bonus"))))
		wantField(t, err, "incomeKind")
	})
	t.Run("regular adding to the budget", func(t *testing.T) {
		in := incomeInput(&regular)
		in.AddsToBudget = ptr(true)
		_, err := txn.NewEntry(in)
		wantField(t, err, "addsToBudget")
	})
}

func TestNewEntryNotes(t *testing.T) {
	tests := []struct {
		name string
		note *string
		want *string
	}{
		{"absent", nil, nil},
		{"blank becomes absent", ptr("   "), nil},
		{"500 characters fit", ptr(strings.Repeat("é", 500)), ptr(strings.Repeat("é", 500))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := expenseInput()
			in.Note = tt.note
			got, err := txn.NewEntry(in)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if (got.Note == nil) != (tt.want == nil) || (got.Note != nil && *got.Note != *tt.want) {
				t.Errorf("note = %v, want %v", got.Note, tt.want)
			}
		})
	}
}

func TestNewTransfer(t *testing.T) {
	got, err := txn.NewTransfer(txn.TransferInput{
		From: bank1, To: bank2, Amount: money.EURCents(10000), Date: day, Note: ptr("withdrawal"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Type != txn.Transfer || got.SourceID != bank1 || got.ToSourceID == nil || *got.ToSourceID != bank2 {
		t.Errorf("got %+v", got)
	}
	if got.CategoryID != nil || got.IncomeKind != nil || got.AddsToBudget {
		t.Errorf("transfer carries category/income fields: %+v", got)
	}
}

func TestNewTransferRejects(t *testing.T) {
	tests := []struct {
		name  string
		in    txn.TransferInput
		field string
	}{
		{"same source", txn.TransferInput{From: bank1, To: bank1, Amount: money.EURCents(1), Date: day}, "toSourceId"},
		{"zero amount", txn.TransferInput{From: bank1, To: bank2, Amount: money.EURCents(0), Date: day}, "amount.amountCents"},
		{"non-EUR", txn.TransferInput{From: bank1, To: bank2, Amount: money.New(1, "GBP"), Date: day}, "amount.currency"},
		{"note too long", txn.TransferInput{From: bank1, To: bank2, Amount: money.EURCents(1), Date: day, Note: ptr(strings.Repeat("a", 501))}, "note"},
		{"missing date", txn.TransferInput{From: bank1, To: bank2, Amount: money.EURCents(1)}, "date"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := txn.NewTransfer(tt.in)
			wantField(t, err, tt.field)
		})
	}
}

func TestCheckCategory(t *testing.T) {
	tests := []struct {
		typ  txn.Type
		kind txn.CategoryKind
		ok   bool
	}{
		{txn.Expense, txn.ExpenseCategory, true},
		{txn.Income, txn.IncomeCategory, true},
		{txn.Expense, txn.IncomeCategory, false},
		{txn.Income, txn.ExpenseCategory, false},
	}
	for _, tt := range tests {
		err := txn.CheckCategory(tt.typ, tt.kind)
		if tt.ok && err != nil {
			t.Errorf("%s/%s: unexpected error %v", tt.typ, tt.kind, err)
		}
		if !tt.ok {
			wantField(t, err, "categoryId")
		}
	}
}

func mustEntry(t *testing.T, in txn.EntryInput) txn.Txn {
	t.Helper()
	got, err := txn.NewEntry(in)
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	return got
}

func TestApplyExpense(t *testing.T) {
	cur := mustEntry(t, expenseInput())
	got, err := cur.Apply(txn.Patch{
		Amount: ptr(money.EURCents(1000)), SourceID: &bank2, Date: ptr(day.AddDate(0, 0, 1)),
		Note: ptr("edited"), NoteSet: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Amount.Cents() != 1000 || got.SourceID != bank2 || !got.Date.Equal(day.AddDate(0, 0, 1)) {
		t.Errorf("got %+v", got)
	}
	if got.Note == nil || *got.Note != "edited" {
		t.Errorf("note = %v", got.Note)
	}
	if cur.Amount.Cents() != 1250 || cur.SourceID != bank1 {
		t.Errorf("Apply mutated the receiver: %+v", cur)
	}
}

func TestApplyClearsNote(t *testing.T) {
	in := expenseInput()
	in.Note = ptr("old")
	cur := mustEntry(t, in)
	got, err := cur.Apply(txn.Patch{NoteSet: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Note != nil {
		t.Errorf("note = %q, want cleared", *got.Note)
	}
	kept, err := cur.Apply(txn.Patch{Amount: ptr(money.EURCents(5))})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if kept.Note == nil || *kept.Note != "old" {
		t.Errorf("note = %v, want kept when not in the patch", kept.Note)
	}
}

func TestApplyIncomeKindChanges(t *testing.T) {
	tests := []struct {
		name     string
		start    txn.IncomeKind
		startAdd *bool
		patch    txn.Patch
		wantKind txn.IncomeKind
		wantAdds bool
	}{
		{"extra to regular drops the budget flag", txn.Extra, nil, txn.Patch{IncomeKind: &regular}, txn.Regular, false},
		{"regular to extra defaults to adding", txn.Regular, nil, txn.Patch{IncomeKind: &extra}, txn.Extra, true},
		{"regular to extra can opt out", txn.Regular, nil, txn.Patch{IncomeKind: &extra, AddsToBudget: ptr(false)}, txn.Extra, false},
		{"extra keeps an opt-out on other edits", txn.Extra, ptr(false), txn.Patch{Amount: ptr(money.EURCents(1))}, txn.Extra, false},
		{"extra toggles the flag", txn.Extra, ptr(false), txn.Patch{AddsToBudget: ptr(true)}, txn.Extra, true},
		{"regular accepts an explicit false", txn.Regular, nil, txn.Patch{AddsToBudget: ptr(false)}, txn.Regular, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := incomeInput(&tt.start)
			in.AddsToBudget = tt.startAdd
			got, err := mustEntry(t, in).Apply(tt.patch)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.IncomeKind == nil || *got.IncomeKind != tt.wantKind || got.AddsToBudget != tt.wantAdds {
				t.Errorf("kind = %v, adds = %v; want %v, %v", got.IncomeKind, got.AddsToBudget, tt.wantKind, tt.wantAdds)
			}
		})
	}
}

func TestApplyRejects(t *testing.T) {
	expense := mustEntry(t, expenseInput())
	income := mustEntry(t, incomeInput(&regular))
	transfer, err := txn.NewTransfer(txn.TransferInput{From: bank1, To: bank2, Amount: money.EURCents(100), Date: day})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	adjustment := txn.Txn{
		Type: txn.Adjustment, Amount: money.EURCents(500), Direction: balance.Decrease, Date: day, SourceID: bank1,
	}

	tests := []struct {
		name  string
		cur   txn.Txn
		patch txn.Patch
		field string
	}{
		{"empty patch", expense, txn.Patch{}, ""},
		{"expense with toSourceId", expense, txn.Patch{ToSourceID: &bank2}, "toSourceId"},
		{"expense with income kind", expense, txn.Patch{IncomeKind: &extra}, "incomeKind"},
		{"expense with addsToBudget", expense, txn.Patch{AddsToBudget: ptr(false)}, "addsToBudget"},
		{"zero amount", expense, txn.Patch{Amount: ptr(money.EURCents(0))}, "amount.amountCents"},
		{"amount above bound", expense, txn.Patch{Amount: ptr(money.EURCents(txn.MaxCents + 1))}, "amount.amountCents"},
		{"non-EUR amount", expense, txn.Patch{Amount: ptr(money.New(1, "USD"))}, "amount.currency"},
		{"note too long", expense, txn.Patch{Note: ptr(strings.Repeat("a", 501)), NoteSet: true}, "note"},
		{"income with toSourceId", income, txn.Patch{ToSourceID: &bank2}, "toSourceId"},
		{"regular income adding to budget", income, txn.Patch{AddsToBudget: ptr(true)}, "addsToBudget"},
		{"unknown income kind", income, txn.Patch{IncomeKind: ptr(txn.IncomeKind("bonus"))}, "incomeKind"},
		{"transfer with category", transfer, txn.Patch{CategoryID: &food}, "categoryId"},
		{"transfer with income kind", transfer, txn.Patch{IncomeKind: &extra}, "incomeKind"},
		{"transfer with addsToBudget", transfer, txn.Patch{AddsToBudget: ptr(false)}, "addsToBudget"},
		{"transfer to its own source", transfer, txn.Patch{ToSourceID: &bank1}, "toSourceId"},
		{"transfer from its target", transfer, txn.Patch{SourceID: &bank2}, "toSourceId"},
		{"adjustment amount", adjustment, txn.Patch{Amount: ptr(money.EURCents(1))}, "amount"},
		{"adjustment source", adjustment, txn.Patch{SourceID: &bank2}, "sourceId"},
		{"adjustment category", adjustment, txn.Patch{CategoryID: &food}, "categoryId"},
		{"adjustment toSourceId", adjustment, txn.Patch{ToSourceID: &bank2}, "toSourceId"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.cur.Apply(tt.patch)
			if tt.field == "" {
				var ve *txn.ValidationError
				if !errors.As(err, &ve) {
					t.Fatalf("error = %v, want a validation error", err)
				}
				return
			}
			wantField(t, err, tt.field)
		})
	}
}

func TestApplyTransferAndAdjustment(t *testing.T) {
	transfer, err := txn.NewTransfer(txn.TransferInput{From: bank1, To: bank2, Amount: money.EURCents(100), Date: day})
	if err != nil {
		t.Fatalf("setup: %v", err)
	}
	bank3 := uuid.MustParse("00000000-0000-4000-8000-000000000003")
	got, err := transfer.Apply(txn.Patch{ToSourceID: &bank3, Amount: ptr(money.EURCents(250))})
	if err != nil {
		t.Fatalf("transfer: unexpected error: %v", err)
	}
	if got.SourceID != bank1 || *got.ToSourceID != bank3 || got.Amount.Cents() != 250 {
		t.Errorf("transfer got %+v", got)
	}
	swapped, err := transfer.Apply(txn.Patch{SourceID: &bank2, ToSourceID: &bank1})
	if err != nil {
		t.Fatalf("swap: unexpected error: %v", err)
	}
	if swapped.SourceID != bank2 || *swapped.ToSourceID != bank1 {
		t.Errorf("swap got %+v", swapped)
	}

	adjustment := txn.Txn{
		Type: txn.Adjustment, Amount: money.EURCents(500), Direction: balance.Decrease, Date: day, SourceID: bank1,
	}
	adj, err := adjustment.Apply(txn.Patch{Date: ptr(day.AddDate(0, 0, -1)), Note: ptr("reconcile"), NoteSet: true})
	if err != nil {
		t.Fatalf("adjustment: unexpected error: %v", err)
	}
	if !adj.Date.Equal(day.AddDate(0, 0, -1)) || adj.Note == nil || *adj.Note != "reconcile" {
		t.Errorf("adjustment got %+v", adj)
	}
	if adj.Direction != balance.Decrease || adj.Amount.Cents() != 500 {
		t.Errorf("adjustment amount or direction changed: %+v", adj)
	}
}
