package service

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/BernardoCardoso/kakeibo/server/internal/domain/balance"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/csvimport"
	"github.com/BernardoCardoso/kakeibo/server/internal/domain/txn"
	"github.com/BernardoCardoso/kakeibo/server/internal/store/db"
)

// Export returns every transaction the filters match, newest first, as CSV for a spreadsheet with
// Portuguese settings.
func (s *Transactions) Export(ctx context.Context, userID uuid.UUID, lq ListQuery) ([]byte, error) {
	f, err := lq.filterParams(userID)
	if err != nil {
		return nil, err
	}
	rows, err := db.New(s.pool).ExportTransactions(ctx, db.ExportTransactionsParams(f))
	if err != nil {
		return nil, err
	}
	// The BOM makes Excel read the file as UTF-8.
	out := bytes.NewBufferString("\ufeff")
	w := csv.NewWriter(out)
	w.Comma, w.UseCRLF = ';', true
	records := make([][]string, 1, len(rows)+1)
	records[0] = csvimport.ExportHeader
	for _, r := range rows {
		records = append(records, exportRecord(r, lq.SourceID))
	}
	if err := w.WriteAll(records); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// exportRecord signs transfers from the point of view of the sender, or of the only source exported.
func exportRecord(r db.ExportTransactionsRow, source *uuid.UUID) []string {
	t := r.Transaction
	cents := t.AmountCents
	switch txn.Type(t.Type) {
	case txn.Expense:
		cents = -cents
	case txn.Transfer:
		if source == nil || t.ToSourceID.UUID != *source {
			cents = -cents
		}
	case txn.Adjustment:
		if balance.Direction(t.Direction.String) == balance.Decrease {
			cents = -cents
		}
	}
	adds := ""
	if txn.Type(t.Type) == txn.Income {
		adds = "no"
		if t.AddsToBudget {
			adds = "yes"
		}
	}
	return []string{
		t.Date.Time.Format(time.DateOnly), t.Type, decimalComma(cents), escapeFormula(r.SourceName),
		escapeFormula(r.ToSourceName.String), escapeFormula(r.CategoryName.String), t.IncomeKind.String, adds,
		escapeFormula(t.Note.String),
	}
}

func decimalComma(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d,%02d", sign, cents/100, cents%100)
}

// escapeFormula keeps a spreadsheet from running a cell as a formula. The import strips the quote again.
func escapeFormula(s string) string {
	if s != "" && strings.IndexByte("=+-@\t\r", s[0]) >= 0 {
		return "'" + s
	}
	return s
}
