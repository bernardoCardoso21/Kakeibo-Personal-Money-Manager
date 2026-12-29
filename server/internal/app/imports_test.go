package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

type impMapping struct {
	Delimiter         string   `json:"delimiter"`
	HeaderLine        int      `json:"headerLine"`
	HeaderCells       []string `json:"headerCells,omitempty"`
	DateColumn        int      `json:"dateColumn"`
	DateFormat        string   `json:"dateFormat"`
	DescriptionColumn int      `json:"descriptionColumn"`
	DecimalSeparator  string   `json:"decimalSeparator"`
	AmountColumn      *int     `json:"amountColumn,omitempty"`
	DebitColumn       *int     `json:"debitColumn,omitempty"`
	CreditColumn      *int     `json:"creditColumn,omitempty"`
}

type impDuplicate struct {
	ID   string  `json:"id"`
	Date string  `json:"date"`
	Note *string `json:"note"`
}

type impPreviewRow struct {
	Line         int           `json:"line"`
	Status       string        `json:"status"`
	Error        string        `json:"error"`
	Key          string        `json:"key"`
	Date         string        `json:"date"`
	Amount       srcMoney      `json:"amount"`
	Description  string        `json:"description"`
	CategoryID   *string       `json:"categoryId"`
	IncomeKind   *string       `json:"incomeKind"`
	AddsToBudget *bool         `json:"addsToBudget"`
	DuplicateOf  *impDuplicate `json:"duplicateOf"`
}

type impPreview struct {
	Columns []string        `json:"columns"`
	Sample  [][]string      `json:"sample"`
	Mapping impMapping      `json:"mapping"`
	Rows    []impPreviewRow `json:"rows"`
}

type impRow struct {
	Key           string   `json:"key"`
	Type          string   `json:"type"`
	Date          string   `json:"date"`
	Amount        srcMoney `json:"amount"`
	Note          *string  `json:"note,omitempty"`
	CategoryID    *string  `json:"categoryId,omitempty"`
	IncomeKind    *string  `json:"incomeKind,omitempty"`
	AddsToBudget  *bool    `json:"addsToBudget,omitempty"`
	OtherSourceID *string  `json:"otherSourceId,omitempty"`
}

type impResult struct {
	ImportID *string `json:"importId"`
	Imported int     `json:"imported"`
	Skipped  int     `json:"skipped"`
}

type impImport struct {
	ID               string    `json:"id"`
	SourceID         string    `json:"sourceId"`
	FileName         string    `json:"fileName"`
	TransactionCount int       `json:"transactionCount"`
	CreatedAt        time.Time `json:"createdAt"`
}

func ptr[T any](v T) *T { return &v }

func impCSV(lines ...string) string {
	return "Data;Descritivo;Valor\n" + strings.Join(lines, "\n") + "\n"
}

// impDefaultMapping describes the files impCSV makes.
func impDefaultMapping() impMapping {
	return impMapping{
		Delimiter: ";", HeaderLine: 1, HeaderCells: []string{"Data", "Descritivo", "Valor"}, DateColumn: 0, DateFormat: "dmy",
		DescriptionColumn: 1, DecimalSeparator: ",", AmountColumn: ptr(2),
	}
}

func impPreviewBody(sourceID, csv string) map[string]any {
	return map[string]any{"sourceId": sourceID, "content": csv}
}

func impCreateBody(sourceID string, rows []impRow) map[string]any {
	return map[string]any{"sourceId": sourceID, "fileName": "extrato.csv", "mapping": impDefaultMapping(), "rows": rows}
}

func (e *srcEnv) impPreview(sourceID, csv string) impPreview {
	e.t.Helper()
	return decodeInto[impPreview](e.t, e.a("POST", "/imports/preview", impPreviewBody(sourceID, csv)), 200)
}

func (e *srcEnv) impCommit(sourceID string, rows []impRow) impResult {
	e.t.Helper()
	return decodeInto[impResult](e.t, e.a("POST", "/imports", impCreateBody(sourceID, rows)), 201)
}

func (e *srcEnv) impList() []impImport {
	e.t.Helper()
	return decodeInto[struct {
		Items []impImport `json:"items"`
	}](e.t, e.a("GET", "/imports", nil), 200).Items
}

func (e *srcEnv) impUndo(id string) reply {
	e.t.Helper()
	return e.a("DELETE", "/imports/"+id, nil)
}

// impRows accepts the preview's usable rows as they are.
func impRows(p impPreview) []impRow {
	var out []impRow
	for _, r := range p.Rows {
		if r.Status == "error" {
			continue
		}
		row := impRow{
			Key: r.Key, Type: "expense", Date: r.Date, Amount: r.Amount, Note: &r.Description,
			CategoryID: r.CategoryID, IncomeKind: r.IncomeKind, AddsToBudget: r.AddsToBudget,
		}
		if r.Amount.AmountCents > 0 {
			row.Type = "income"
		}
		out = append(out, row)
	}
	return out
}

func impTransfer(r impRow, otherSourceID string) impRow {
	return impRow{Key: r.Key, Type: "transfer", Date: r.Date, Amount: r.Amount, Note: r.Note, OtherSourceID: &otherSourceID}
}

func impWantStatuses(t *testing.T, p impPreview, want ...string) {
	t.Helper()
	got := make([]string, len(p.Rows))
	for i, r := range p.Rows {
		got[i] = r.Status
	}
	if !slices.Equal(got, want) {
		t.Fatalf("statuses = %v, want %v", got, want)
	}
}

func impWantResult(t *testing.T, r impResult, imported, skipped int) {
	t.Helper()
	if r.Imported != imported || r.Skipped != skipped || (r.ImportID != nil) != (imported > 0) {
		t.Fatalf("result = %+v (importId set: %v), want imported %d, skipped %d", r, r.ImportID != nil, imported, skipped)
	}
}

func (e *srcEnv) impTxs(sourceID string) []txTransaction {
	e.t.Helper()
	return decodeInto[struct {
		Items []txTransaction `json:"items"`
	}](e.t, e.a("GET", "/transactions?limit=200&sourceId="+sourceID, nil), 200).Items
}

func TestImportRoundTrip(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", cents(100000))
	p := e.impPreview(bank.ID, impCSV(
		"10-12-2026;CONTINENTE LISBOA;-34,20",
		"11-12-2026;ORDENADO;1.500,00",
		"12-12-2026;CAFÉ;-0,80",
		"31-02-2026;BAD DATE;-1,00",
	))
	if !slices.Equal(p.Columns, []string{"Data", "Descritivo", "Valor"}) {
		t.Fatalf("columns = %v", p.Columns)
	}
	if len(p.Sample) != 4 || !slices.Equal(p.Sample[0], []string{"10-12-2026", "CONTINENTE LISBOA", "-34,20"}) {
		t.Fatalf("sample = %v", p.Sample)
	}
	if got, want := mustJSON(t, p.Mapping), mustJSON(t, impDefaultMapping()); got != want {
		t.Fatalf("mapping = %s, want %s", got, want)
	}
	impWantStatuses(t, p, "new", "new", "new", "error")
	first := p.Rows[0]
	if first.Line != 2 || first.Date != "2026-12-10" || first.Amount != eur(-3420) || first.Description != "CONTINENTE LISBOA" ||
		len(first.Key) != 64 || first.DuplicateOf != nil {
		t.Fatalf("first row = %+v", first)
	}
	if n := e.txCount(bank.ID); n != 0 {
		t.Fatalf("the preview stored %d transactions", n)
	}

	res := e.impCommit(bank.ID, impRows(p))
	impWantResult(t, res, 3, 0)
	e.txWantBalances(bank.ID, int64(100000-3420+150000-80))
	var notes []string
	for _, tx := range e.impTxs(bank.ID) {
		notes = append(notes, *tx.Note)
	}
	if want := []string{"CAFÉ", "ORDENADO", "CONTINENTE LISBOA"}; !slices.Equal(notes, want) {
		t.Fatalf("notes = %v, want %v", notes, want)
	}
	list := e.impList()
	if len(list) != 1 || list[0].ID != *res.ImportID || list[0].SourceID != bank.ID || list[0].FileName != "extrato.csv" ||
		list[0].TransactionCount != 3 || list[0].CreatedAt.IsZero() {
		t.Fatalf("imports = %+v", list)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestImportPreviewRowFields(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	r := e.a("POST", "/imports/preview", impPreviewBody(bank.ID, impCSV(
		"10-12-2026;SHOP;-1,00", "10-12-2026;PAY;1,00", "10-12-2026;ZERO;0,00")))
	rows := decodeInto[struct {
		Rows []map[string]any `json:"rows"`
	}](t, r, 200).Rows
	for i, want := range [][]string{
		{"amount", "categoryId", "date", "description", "key", "line", "status"},
		{"addsToBudget", "amount", "categoryId", "date", "description", "incomeKind", "key", "line", "status"},
		{"error", "line", "status"},
	} {
		if got := slices.Sorted(maps.Keys(rows[i])); !slices.Equal(got, want) {
			t.Errorf("row %d fields = %v, want %v", i, got, want)
		}
	}
}

func TestImportListIsLatest20(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	e.exec(`INSERT INTO imports (user_id, source_id, file_name, created_at)
		SELECT $1, $2, 'file ' || n, now() + n * interval '1 minute' FROM generate_series(1, 21) n`, e.userA, bank.ID)
	list := e.impList()
	if len(list) != 20 || list[0].FileName != "file 21" || list[19].FileName != "file 2" {
		t.Fatalf("got %d imports: %+v", len(list), list)
	}
}

func TestImportSameFileTwice(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	csv := impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00", "12-12-2026;C;3,00")
	rows := impRows(e.impPreview(bank.ID, csv))
	e.impCommit(bank.ID, rows)

	impWantStatuses(t, e.impPreview(bank.ID, csv), "imported", "imported", "imported")
	impWantResult(t, decodeInto[impResult](t, e.a("POST", "/imports", impCreateBody(bank.ID, rows)), 200), 0, 3)
	if n := len(e.impList()); n != 1 {
		t.Fatalf("%d import records, want 1", n)
	}
	e.txWantBalances(bank.ID, int64(0))
}

func TestImportConcurrentCommits(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	rows := impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00")))
	replies := make(chan reply, 4)
	for range cap(replies) {
		go func() { replies <- e.a("POST", "/imports", impCreateBody(bank.ID, rows)) }()
	}
	imported := 0
	for range cap(replies) {
		r := <-replies
		var res impResult
		if err := json.Unmarshal(r.body, &res); err != nil || r.StatusCode >= 300 {
			t.Fatalf("status %d: %s", r.StatusCode, r.body)
		}
		imported += res.Imported
	}
	if imported != 2 || e.txCount(bank.ID) != 2 || len(e.impList()) != 1 {
		t.Fatalf("imported %d, stored %d in %d imports, want 2, 2 and 1", imported, e.txCount(bank.ID), len(e.impList()))
	}
}

func TestImportOverlappingFile(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	coffee := "10-12-2026;CAFE;-0,80"
	p := e.impPreview(bank.ID, impCSV("09-12-2026;OLD;-5,00", coffee, coffee))
	impWantStatuses(t, p, "new", "new", "new")
	impWantResult(t, e.impCommit(bank.ID, impRows(p)), 3, 0)

	p = e.impPreview(bank.ID, impCSV(coffee, coffee, coffee, "11-12-2026;NEW;-7,00"))
	impWantStatuses(t, p, "imported", "imported", "new", "new")
	impWantResult(t, e.impCommit(bank.ID, impRows(p)), 2, 2)
	e.txWantBalances(bank.ID, int64(-500-3*80-700))
}

func TestImportPossibleDuplicate(t *testing.T) {
	t.Parallel()
	e := newRecEnvDefault(t)
	bank, other := e.bank(), e.create("Bank 2", "bank", nil)
	food := e.categoryNamed("Food").ID
	manual := e.lsExpense(bank.ID, food, "2026-12-08", 1200, "Singles")
	e.lsExpense(other.ID, food, "2026-12-10", 900, "Elsewhere")
	e.lsExpense(bank.ID, food, "2026-12-06", 700, "Too early")
	rule := e.recCreate(recMonthly(bank.ID, e.expenseCat(), 15, "2026-12-15"))
	e.goTo("2026-12-15")
	e.wantPosted(1)
	posted := e.ruleTxs(rule.ID)[0]

	p := e.impPreview(bank.ID, impCSV(
		"10-12-2026;COMPRA CARDMARKET;-12,00",
		"10-12-2026;COMPRA CARDMARKET;-12,00",
		"16-12-2026;NETFLIX.COM;-13,99",
		"10-12-2026;ANOTHER SOURCE;-9,00",
		"10-12-2026;FOUR DAYS LATER;-7,00",
		"08-12-2026;OPPOSITE SIGN;12,00",
	))
	impWantStatuses(t, p, "possibleDuplicate", "new", "possibleDuplicate", "new", "new", "new")
	if d := p.Rows[0].DuplicateOf; d == nil || d.ID != manual.ID || d.Date != "2026-12-08" || d.Note == nil || *d.Note != "Singles" {
		t.Fatalf("duplicateOf = %+v, want %s", d, manual.ID)
	}
	if d := p.Rows[2].DuplicateOf; d == nil || d.ID != posted.ID {
		t.Fatalf("duplicateOf = %+v, want the recurring post %s", d, posted.ID)
	}
}

func TestImportTransferBothSides(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank1, bank2 := e.create("Bank 1", "bank", nil), e.create("Bank 2", "bank", nil)
	rows := impRows(e.impPreview(bank1.ID, impCSV("10-12-2026;TRF P/ BANK 2;-200,00")))
	e.impCommit(bank1.ID, []impRow{impTransfer(rows[0], bank2.ID)})
	transfer := e.impTxs(bank1.ID)[0]

	p := e.impPreview(bank2.ID, impCSV("11-12-2026;TRF DE BANK 1;200,00"))
	impWantStatuses(t, p, "possibleDuplicate")
	if p.Rows[0].DuplicateOf.ID != transfer.ID {
		t.Fatalf("duplicateOf = %+v, want %s", p.Rows[0].DuplicateOf, transfer.ID)
	}
	impWantStatuses(t, e.impPreview(bank1.ID, impCSV("11-12-2026;ANOTHER;-200,00")), "new")
}

func TestImportTransferDirection(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, savings := e.create("Bank 1", "bank", nil), e.create("Savings", "savings", nil)
	rows := impRows(e.impPreview(bank.ID, impCSV("10-12-2026;OUT;-200,00", "11-12-2026;BACK;50,00")))
	e.impCommit(bank.ID, []impRow{impTransfer(rows[0], savings.ID), impTransfer(rows[1], savings.ID)})
	e.txWantBalances(bank.ID, int64(-15000), savings.ID, int64(15000))
	txs := e.impTxs(bank.ID)
	back, out := txs[0], txs[1]
	if out.Type != "transfer" || out.SourceID != bank.ID || *out.ToSourceID != savings.ID || out.Amount != eur(20000) {
		t.Fatalf("outgoing transfer = %+v", out)
	}
	if back.Type != "transfer" || back.SourceID != savings.ID || *back.ToSourceID != bank.ID || back.Amount != eur(5000) {
		t.Fatalf("incoming transfer = %+v", back)
	}
}

func TestImportCategorySuggestion(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank 1", "bank", nil), e.create("Cash", "cash", nil)
	food, trips := e.categoryNamed("Food").ID, e.categoryNamed("Trips").ID
	metafy, sales := e.categoryNamed("Metafy").ID, e.categoryNamed("Cardmarket sales").ID
	gone := e.createCategory("Gone", "expense").ID
	e.lsExpense(cash.ID, food, "2026-01-10", 100, "Pastelaria São João")
	e.lsExpense(cash.ID, trips, "2026-01-05", 100, "PASTELARIA SÃO JOÃO")
	e.lsExpense(cash.ID, gone, "2026-01-05", 100, "Closed shop")
	e.lsExpense(cash.ID, trips, "2026-01-05", 100, "Moved shop")
	e.lsExpense(cash.ID, gone, "2026-01-06", 100, "Moved shop")
	e.txArchiveCategory(gone)
	income := func(category, date, note string, adds bool) {
		body := txIncomeBody(cash.ID, category, 100, "extra")
		body["date"], body["note"], body["addsToBudget"] = date, note, adds
		e.txCreate(body)
	}
	income(metafy, "2026-01-05", "Coaching", false)
	income(metafy, "2026-01-05", "Sale", false)
	income(sales, "2026-01-06", "Sale", true)
	income(sales, "2026-01-06", "Refund", false)
	for name, renamed := range map[string]string{"Other": "Everything else", "Other income": "Misc income"} {
		wantStatus(t, e.a("PATCH", "/categories/"+e.categoryNamed(name).ID, map[string]any{"name": renamed}), 200)
	}
	otherExpense, otherIncome := e.categoryNamed("Everything else").ID, e.categoryNamed("Misc income").ID

	for i, r := range e.impPreview(bank.ID, impCSV(
		"10-12-2026;pastelaria são joão;-5,00",
		"10-12-2026;CLOSED SHOP;-6,00",
		"10-12-2026;Refund;-7,00",
		"10-12-2026;Unknown;-8,00",
		"10-12-2026;COACHING;5,00",
		"10-12-2026;sale;6,00",
		"10-12-2026;Pastelaria São João;7,00",
		"10-12-2026;MOVED SHOP;-9,00",
	)).Rows {
		want := []struct{ category, kind string }{
			{food, ""},
			{otherExpense, ""},
			{otherExpense, ""},
			{otherExpense, ""},
			{metafy, "extra"},
			{sales, "extra"},
			{otherIncome, "regular"},
			{trips, ""},
		}[i]
		if r.CategoryID == nil || *r.CategoryID != want.category {
			t.Errorf("%s: category = %v, want %s", r.Description, r.CategoryID, want.category)
		}
		if want.kind == "" {
			if r.IncomeKind != nil || r.AddsToBudget != nil {
				t.Errorf("%s: an expense has income fields: %+v", r.Description, r)
			}
			continue
		}
		if r.IncomeKind == nil || *r.IncomeKind != want.kind || r.AddsToBudget == nil || *r.AddsToBudget {
			t.Errorf("%s: income fields = %s, want kind %s and addsToBudget false", r.Description, mustJSON(t, r), want.kind)
		}
	}
}

func TestImportIncomeKeepsBudget(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	e.budSet("2026-12", 150000)
	manual := txIncomeBody(bank.ID, e.categoryNamed("Metafy").ID, 5000, "extra")
	manual["date"], manual["note"] = "2026-11-10", "Coaching"
	if tx := e.txCreate(manual); !tx.AddsToBudget {
		t.Fatalf("the manual extra income does not add to the budget: %+v", tx)
	}
	before := string(e.a("GET", "/budgets/2026-12", nil).body)

	rows := impRows(e.impPreview(bank.ID, impCSV(
		"10-12-2026;PAY;500,00", "11-12-2026;NO KIND;10,00", "12-12-2026;EXTRA;20,00", "13-12-2026;COACHING;50,00")))
	rows[1].IncomeKind, rows[1].AddsToBudget = nil, nil
	rows[2].IncomeKind, rows[2].AddsToBudget = ptr("extra"), nil
	impWantResult(t, e.impCommit(bank.ID, rows), 4, 0)
	if after := string(e.a("GET", "/budgets/2026-12", nil).body); after != before {
		t.Fatalf("budget changed from %s to %s", before, after)
	}
	kinds := map[string]string{}
	for _, tx := range e.impTxs(bank.ID) {
		kinds[*tx.Note] = tx.IncomeKind
	}
	if want := map[string]string{"PAY": "regular", "NO KIND": "regular", "EXTRA": "extra", "COACHING": "extra", "Coaching": "extra"}; !maps.Equal(kinds, want) {
		t.Fatalf("income kinds = %v, want %v", kinds, want)
	}

	rows = impRows(e.impPreview(bank.ID, impCSV("14-12-2026;COACHING;70,00")))
	rows[0].AddsToBudget = ptr(true)
	e.impCommit(bank.ID, rows)
	budWantMoney(t, "effective budget after an explicit addsToBudget", e.budGet("2026-12").Effective, 157000)
}

// impTwoAmounts can be read with column 2 or 3 as the amount; detection picks 2.
const impTwoAmounts = "Data;Descritivo;Valor;Valor final\n10-12-2026;SHOP;-1,00;-2,00\n"

func TestImportMappingRemembered(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, other := e.create("Bank 1", "bank", nil), e.create("Bank 2", "bank", nil)
	sent := impDefaultMapping()
	sent.AmountColumn = ptr(3)
	body := impPreviewBody(bank.ID, impTwoAmounts)
	body["mapping"] = sent
	p := decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200)
	if p.Rows[0].Amount != eur(-200) || *p.Mapping.AmountColumn != 3 {
		t.Fatalf("the sent mapping was not used: %+v", p)
	}
	if want := []string{"Data", "Descritivo", "Valor", "Valor final"}; !slices.Equal(p.Mapping.HeaderCells, want) {
		t.Fatalf("header cells = %q, want %q instead of the ones sent", p.Mapping.HeaderCells, want)
	}
	edited, detected := p.Mapping, p.Mapping
	detected.AmountColumn = ptr(2)
	if got := e.impPreview(bank.ID, impTwoAmounts).Rows[0].Amount; got != eur(-100) {
		t.Fatalf("a preview saved its mapping: amount = %+v", got)
	}

	create := impCreateBody(bank.ID, impRows(p))
	create["mapping"] = edited
	wantStatus(t, e.a("POST", "/imports", create), 201)
	if p := e.impPreview(bank.ID, impTwoAmounts); *p.Mapping.AmountColumn != 3 || p.Rows[0].Status != "imported" {
		t.Fatalf("the saved mapping was not used: %+v", p)
	}
	if p := e.impPreview(other.ID, impTwoAmounts); *p.Mapping.AmountColumn != 2 {
		t.Fatalf("another source used the mapping: %+v", p.Mapping)
	}

	create["mapping"] = detected
	wantStatus(t, e.a("POST", "/imports", create), 200)
	if p := e.impPreview(bank.ID, impTwoAmounts); *p.Mapping.AmountColumn != 2 {
		t.Fatalf("a commit that stored nothing did not save its mapping: %+v", p.Mapping)
	}
}

func TestImportMappingNoLongerFits(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00"))))

	changed := "Date,Amount,Details\n2026-12-11,-2.00,B\n"
	p := e.impPreview(bank.ID, changed)
	impWantStatuses(t, p, "new")
	if p.Mapping.Delimiter != "," || p.Mapping.DateFormat != "ymd" || p.Rows[0].Amount != eur(-200) {
		t.Fatalf("preview = %+v", p)
	}

	late := impDefaultMapping()
	late.HeaderLine = 50
	create := impCreateBody(bank.ID, impRows(p))
	create["mapping"] = late
	wantStatus(t, e.a("POST", "/imports", create), 201)
	impWantStatuses(t, e.impPreview(bank.ID, impCSV("12-12-2026;C;-3,00")), "new")

	body := impPreviewBody(bank.ID, changed)
	body["mapping"] = impDefaultMapping()
	impWantStatuses(t, decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200), "error")
}

func TestImportAllOrNothing(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	gone := e.createCategory("Gone", "expense").ID
	e.txArchiveCategory(gone)
	rows := impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00")))
	rows[1].CategoryID = &gone
	r := e.a("POST", "/imports", impCreateBody(bank.ID, rows))
	wantProblem(t, r, 409)
	if !strings.Contains(string(r.body), "rows[1]") {
		t.Fatalf("the problem does not name the row: %s", r.body)
	}
	if n := e.txCount(bank.ID); n != 0 || len(e.impList()) != 0 {
		t.Fatalf("stored %d transactions and %d imports", n, len(e.impList()))
	}
}

func TestImportValidation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank 1", "bank", nil), e.create("Cash", "cash", nil)
	food, salary := e.categoryNamed("Food").ID, e.categoryNamed("Salary").ID
	unknown := "00000000-0000-4000-8000-000000000000"
	good := impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00")))

	for name, tc := range map[string]struct {
		field string
		edit  func(r *impRow)
	}{
		"negative income":      {"rows[1].type", func(r *impRow) { r.Type, r.CategoryID = "income", &salary }},
		"positive expense":     {"rows[1].type", func(r *impRow) { r.Amount = eur(200) }},
		"unknown type":         {"rows[1].type", func(r *impRow) { r.Type = "adjustment" }},
		"zero amount":          {"rows[1].amount.amountCents", func(r *impRow) { r.Amount = eur(0) }},
		"amount too large":     {"rows[1].amount.amountCents", func(r *impRow) { r.Amount = eur(-9223372036854775808) }},
		"other currency":       {"rows[1].amount.currency", func(r *impRow) { r.Amount.Currency = "USD" }},
		"wrong category kind":  {"rows[1].categoryId", func(r *impRow) { r.CategoryID = &salary }},
		"missing category":     {"rows[1].categoryId", func(r *impRow) { r.CategoryID = nil }},
		"unknown category":     {"rows[1].categoryId", func(r *impRow) { r.CategoryID = &unknown }},
		"expense income kind":  {"rows[1].incomeKind", func(r *impRow) { r.IncomeKind = ptr("extra") }},
		"expense other source": {"rows[1].otherSourceId", func(r *impRow) { r.OtherSourceID = &cash.ID }},
		"regular adds": {"rows[1].addsToBudget", func(r *impRow) {
			r.Type, r.Amount, r.CategoryID, r.AddsToBudget = "income", eur(200), &salary, ptr(true)
		}},
		"missing other source": {"rows[1].otherSourceId", func(r *impRow) { r.Type, r.CategoryID = "transfer", nil }},
		"same other source":    {"rows[1].otherSourceId", func(r *impRow) { *r = impTransfer(*r, bank.ID) }},
		"unknown other source": {"rows[1].otherSourceId", func(r *impRow) { *r = impTransfer(*r, unknown) }},
		"transfer category":    {"rows[1].categoryId", func(r *impRow) { *r = impTransfer(*r, cash.ID); r.CategoryID = &food }},
		"transfer income kind": {"rows[1].incomeKind", func(r *impRow) { *r = impTransfer(*r, cash.ID); r.IncomeKind = ptr("extra") }},
		"transfer adds":        {"rows[1].addsToBudget", func(r *impRow) { *r = impTransfer(*r, cash.ID); r.AddsToBudget = ptr(false) }},
		"short key":            {"rows[1].key", func(r *impRow) { r.Key = "abc" }},
		"upper-case key":       {"rows[1].key", func(r *impRow) { r.Key = strings.Repeat("A", 64) }},
		"repeated key":         {"rows[1].key", func(r *impRow) { r.Key = good[0].Key }},
		"long note":            {"rows[1].note", func(r *impRow) { r.Note = ptr(strings.Repeat("x", 501)) }},
		"NUL in note":          {"rows[1].note", func(r *impRow) { r.Note = ptr("a\x00b") }},
		"control char in note": {"rows[1].note", func(r *impRow) { r.Note = ptr("a\x1bb") }},
	} {
		t.Run(name, func(t *testing.T) {
			rows := slices.Clone(good)
			tc.edit(&rows[1])
			wantProblemField(t, e.a("POST", "/imports", impCreateBody(bank.ID, rows)), 400, tc.field)
		})
	}

	badMapping := impDefaultMapping()
	badMapping.DebitColumn = ptr(1)
	manyCells, controlCell := impDefaultMapping(), impDefaultMapping()
	manyCells.HeaderCells = make([]string, 101)
	controlCell.HeaderCells = []string{"a\x00"}
	many := make([]impRow, 5001)
	for i := range many {
		many[i] = good[0]
		many[i].Key = fmt.Sprintf("%064x", i)
	}
	for name, tc := range map[string]struct {
		field, key string
		value      any
	}{
		"unknown source":   {"sourceId", "sourceId", unknown},
		"invalid mapping":  {"mapping.amountColumn", "mapping", badMapping},
		"101 header cells": {"mapping.headerCells", "mapping", manyCells},
		"NUL in a header":  {"mapping.headerCells", "mapping", controlCell},
		"no rows":          {"rows", "rows", []impRow{}},
		"5001 rows":        {"rows", "rows", many},
		"blank file name":  {"fileName", "fileName", "  "},
		"long file name":   {"fileName", "fileName", strings.Repeat("x", 256)},
		"NUL in file name": {"fileName", "fileName", "a\x00.csv"},
	} {
		t.Run(name, func(t *testing.T) {
			body := impCreateBody(bank.ID, good)
			body[tc.key] = tc.value
			wantProblemField(t, e.a("POST", "/imports", body), 400, tc.field)
		})
	}

	for name, tc := range map[string]struct {
		field, key string
		value      any
	}{
		"unknown source":  {"sourceId", "sourceId", unknown},
		"invalid mapping": {"mapping.amountColumn", "mapping", badMapping},
		"empty text":      {"content", "content", ""},
		"over 2 MiB":      {"content", "content", strings.Repeat("x", 2<<20+1)},
		"5001 rows":       {"content", "content", impCSV(slices.Repeat([]string{"10-12-2026;A;-1,00"}, 5001)...)},
	} {
		t.Run("preview "+name, func(t *testing.T) {
			body := impPreviewBody(bank.ID, impCSV("10-12-2026;A;-1,00"))
			body[tc.key] = tc.value
			wantProblemField(t, e.a("POST", "/imports/preview", body), 400, tc.field)
		})
	}
	if n := e.txCount(bank.ID); n != 0 || len(e.impList()) != 0 {
		t.Fatalf("stored %d transactions and %d imports", n, len(e.impList()))
	}
}

func TestImportControlCharactersInFile(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	p := e.impPreview(bank.ID, impCSV("10-12-2026;A\x00B\x1bC;-1,00"))
	e.impCommit(bank.ID, impRows(p))
	if note := *e.impTxs(bank.ID)[0].Note; note != "ABC" {
		t.Fatalf("note = %q, want ABC", note)
	}
}

func TestImportArchivedSource(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, old := e.create("Bank 1", "bank", nil), e.create("Old", "bank", nil)
	csv := impCSV("10-12-2026;A;-1,00")
	rows := impRows(e.impPreview(old.ID, csv))
	e.txArchiveSource(old.ID)
	wantProblem(t, e.a("POST", "/imports/preview", impPreviewBody(old.ID, csv)), 409)
	wantProblem(t, e.a("POST", "/imports", impCreateBody(old.ID, rows)), 409)
	wantProblem(t, e.a("POST", "/imports", impCreateBody(bank.ID, []impRow{impTransfer(rows[0], old.ID)})), 409)
}

func TestImportUndo(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank 1", "bank", cents(10000)), e.create("Cash", "cash", cents(500))
	savings := e.create("Savings", "savings", nil)
	e.lsExpense(bank.ID, e.categoryNamed("Food").ID, "2026-01-01", 1000, "Manual")
	csv := impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00", "12-12-2026;C;-3,00")
	rows := impRows(e.impPreview(bank.ID, csv))
	rows[2] = impTransfer(rows[2], savings.ID)
	res := e.impCommit(bank.ID, rows)
	moved := e.impTxs(bank.ID)[1]
	if *moved.Note != "B" {
		t.Fatalf("expected B, got %+v", moved)
	}
	e.txPatch(moved.ID, map[string]any{"sourceId": cash.ID, "amount": eur(400), "note": "Edited"})
	e.txWantBalances(bank.ID, int64(9000-100-300), cash.ID, int64(100), savings.ID, int64(300))

	for _, id := range []string{cash.ID, savings.ID} {
		e.txArchiveSource(id)
		wantProblem(t, e.impUndo(*res.ImportID), 409)
		wantStatus(t, e.a("POST", "/sources/"+id+"/unarchive", nil), 200)
	}
	e.txWantBalances(bank.ID, int64(8600), cash.ID, int64(100), savings.ID, int64(300))

	wantStatus(t, e.impUndo(*res.ImportID), 204)
	e.txWantBalances(bank.ID, int64(9000), cash.ID, int64(500), savings.ID, int64(0))
	if n := len(e.impList()); n != 0 {
		t.Fatalf("%d imports left", n)
	}
	wantProblem(t, e.impUndo(*res.ImportID), 404)

	p := e.impPreview(bank.ID, csv)
	impWantStatuses(t, p, "new", "new", "new")
	impWantResult(t, e.impCommit(bank.ID, impRows(p)), 3, 0)
}

// waitForBlocked returns once n database sessions wait for a lock.
func (e *srcEnv) waitForBlocked(n int) {
	e.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		var blocked int
		if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&blocked); err != nil {
			e.t.Fatal(err)
		}
		if blocked >= n {
			return
		}
		if time.Now().After(deadline) {
			e.t.Fatalf("%d sessions wait for a lock, want %d", blocked, n)
		}
	}
}

// An edit that commits while the undo waits for it must be seen by the undo.
func TestImportUndoSeesConcurrentEdit(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, old := e.create("Bank 1", "bank", nil), e.create("Old", "bank", nil)
	res := e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00"))))
	e.txArchiveSource(old.ID)

	ctx := context.Background()
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE transactions SET source_id = $1 WHERE note = 'B'`, old.ID); err != nil {
		t.Fatal(err)
	}
	undone := make(chan reply, 1)
	go func() { undone <- e.impUndo(*res.ImportID) }()
	e.waitForBlocked(1)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wantProblem(t, <-undone, 409)
	e.txWantBalances(bank.ID, int64(-100), old.ID, int64(-200))
}

func TestImportUndoWhileDeletingSource(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank 1", "bank", nil), e.create("Cash", "cash", nil)
	res := e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00"))))
	e.txPatch(e.impTxs(bank.ID)[0].ID, map[string]any{"sourceId": cash.ID})

	ctx := context.Background()
	tx, err := e.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT 1 FROM sources WHERE id = $1 FOR UPDATE`, cash.ID); err != nil {
		t.Fatal(err)
	}
	undone, deleted := make(chan reply, 1), make(chan reply, 1)
	go func() { undone <- e.impUndo(*res.ImportID) }()
	e.waitForBlocked(1)
	go func() { deleted <- e.a("DELETE", "/sources/"+bank.ID, nil) }()
	e.waitForBlocked(2)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	wantStatus(t, <-undone, 204)
	wantStatus(t, <-deleted, 204)
	e.txWantBalances(cash.ID, int64(0))
}

func TestImportIsolation(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bankA := e.create("Bank 1", "bank", nil)
	bankB := decodeInto[srcSource](t, e.b("POST", "/sources", map[string]any{"name": "Bank B", "kind": "bank"}), 201)
	e.lsExpense(bankA.ID, e.categoryNamed("Food").ID, "2026-12-10", 500, "Lunch")
	csv := impCSV("10-12-2026;Lunch;-5,00", "11-12-2026;Dinner;-6,00")
	rows := impRows(e.impPreview(bankA.ID, csv))
	res := e.impCommit(bankA.ID, rows)

	wantProblem(t, e.b("DELETE", "/imports/"+*res.ImportID, nil), 404)
	if body := string(e.b("GET", "/imports", nil).body); strings.TrimSpace(body) != `{"items":[]}` {
		t.Fatalf("B's imports = %s", body)
	}
	wantProblemField(t, e.b("POST", "/imports/preview", impPreviewBody(bankA.ID, csv)), 400, "sourceId")
	wantProblemField(t, e.b("POST", "/imports", impCreateBody(bankA.ID, rows)), 400, "sourceId")
	wantProblemField(t, e.b("POST", "/imports", impCreateBody(bankB.ID, rows)), 400, "rows[0].categoryId")
	wantProblemField(t, e.b("POST", "/imports", impCreateBody(bankB.ID, []impRow{impTransfer(rows[0], bankA.ID)})), 400, "rows[0].otherSourceId")

	p := decodeInto[impPreview](t, e.b("POST", "/imports/preview", impPreviewBody(bankB.ID, csv)), 200)
	impWantStatuses(t, p, "new", "new")
	var other string
	if err := e.pool.QueryRow(context.Background(),
		`SELECT id FROM categories WHERE user_id = $1 AND name = 'Other'`, e.userB).Scan(&other); err != nil {
		t.Fatal(err)
	}
	if *p.Rows[0].CategoryID != other {
		t.Fatalf("suggested category %s, want B's Other %s", *p.Rows[0].CategoryID, other)
	}

	own := impRows(p)
	own[0].Key = rows[0].Key
	impWantResult(t, decodeInto[impResult](t, e.b("POST", "/imports", impCreateBody(bankB.ID, own)), 201), 2, 0)
	e.txWantBalances(bankA.ID, int64(-500-500-600))
}

func TestDeleteSourceWithUndoneImport(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank, cash := e.create("Bank 1", "bank", nil), e.create("Cash", "cash", nil)
	rows := impRows(e.impPreview(bank.ID, impCSV("10-12-2026;A;-1,00")))
	res := e.impCommit(bank.ID, rows)
	wantProblem(t, e.a("DELETE", "/sources/"+bank.ID, nil), 409)
	wantStatus(t, e.impUndo(*res.ImportID), 204)
	wantStatus(t, e.a("DELETE", "/sources/"+bank.ID, nil), 204)

	bank = e.create("Bank 2", "bank", nil)
	e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;Kept;-1,00"))))
	e.txPatch(e.impTxs(bank.ID)[0].ID, map[string]any{"sourceId": cash.ID})
	wantStatus(t, e.a("DELETE", "/sources/"+bank.ID, nil), 204)
	if n := len(e.impList()); n != 0 {
		t.Fatalf("%d imports left after deleting their source", n)
	}
	e.txWantBalances(cash.ID, int64(-100))
}

func TestImportOtherCurrency(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	csv := "Data;Descritivo;Valor;Moeda\n10-12-2026;NYC;-20,00;USD\n11-12-2026;CAFE;-1,00;EUR\n"
	p := e.impPreview(bank.ID, csv)
	impWantStatuses(t, p, "error", "new")
	if p.Rows[0].Error != "the amount is not in euros" {
		t.Fatalf("error = %q", p.Rows[0].Error)
	}
	body := impPreviewBody(bank.ID, csv)
	body["mapping"] = p.Mapping
	impWantStatuses(t, decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200), "error", "new")
	create := impCreateBody(bank.ID, impRows(p))
	create["mapping"] = p.Mapping
	wantStatus(t, e.a("POST", "/imports", create), 201)
	impWantStatuses(t, e.impPreview(bank.ID, csv), "error", "imported")
}

const impAboveFirst = "this line is above the first transaction; check the header line"

// impSave imports csv into the source as the preview reads it, which saves its mapping.
func (e *srcEnv) impSave(sourceID, csv string) impMapping {
	e.t.Helper()
	p := e.impPreview(sourceID, csv)
	body := impCreateBody(sourceID, impRows(p))
	body["mapping"] = p.Mapping
	wantStatus(e.t, e.a("POST", "/imports", body), 201)
	return p.Mapping
}

func impWantAmounts(t *testing.T, p impPreview, want ...int64) {
	t.Helper()
	got := make([]int64, len(p.Rows))
	for i, r := range p.Rows {
		got[i] = r.Amount.AmountCents
	}
	if !slices.Equal(got, want) {
		t.Fatalf("amounts = %v, want %v: %+v", got, want, p.Rows)
	}
}

func TestImportSavedMappingFollowsTheHeader(t *testing.T) {
	t.Parallel()
	const (
		header = "Data;Descritivo;Valor;Valor final\n"
		rows   = "15-12-2026;RENDA;-9,00;-650,00\n16-12-2026;LUZ;-8,00;-45,00\n17-12-2026;CAFE;-7,00;-1,00\n"
	)
	for name, tc := range map[string]struct {
		csv  string
		line int
	}{
		"same line":         {"Banco\nConta;1\nTitular;Ana\n\n" + header + rows, 5},
		"fewer lines above": {"Banco\nConta;1\n" + header + rows, 3},
		"more lines above":  {"Banco\nConta;1\nTitular;Ana\nNIB;2\nMoeda;EUR\n\n" + header + rows, 7},
		"case and padding":  {" DATA ;descritivo;Valor ;valor FINAL\n" + rows, 1},
		"stray quote above": {"Conta \"ordem\n" + header + rows, 2},
	} {
		t.Run(name, func(t *testing.T) {
			e := newSrcEnvDefault(t)
			bank := e.create("Bank 1", "bank", nil)
			saved := "Banco\nConta;1\nTitular;Ana\n\n" + header + "10-12-2026;A;-1,00;-2,00\n"
			mapping := e.impPreview(bank.ID, saved).Mapping
			mapping.AmountColumn = ptr(3)
			body := impPreviewBody(bank.ID, saved)
			body["mapping"] = mapping
			p := decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200)
			create := impCreateBody(bank.ID, impRows(p))
			create["mapping"] = p.Mapping
			wantStatus(t, e.a("POST", "/imports", create), 201)

			p = e.impPreview(bank.ID, tc.csv)
			impWantStatuses(t, p, "new", "new", "new")
			impWantAmounts(t, p, -65000, -4500, -100)
			if p.Mapping.HeaderLine != tc.line {
				t.Fatalf("header line = %d, want %d", p.Mapping.HeaderLine, tc.line)
			}
		})
	}
}

func TestImportSavedMultilineHeader(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	header := "\"Data\nMov\";Descritivo;Valor;Valor final\n"
	saved := e.impSave(bank.ID, "Banco\n"+header+"10-12-2026;A;-1,00;-2,00\n")
	saved.AmountColumn = ptr(3)
	create := impCreateBody(bank.ID, impRows(e.impPreview(bank.ID, "x;y\n"+header+"11-12-2026;B;-1,00;-2,00\n")))
	create["mapping"] = saved
	wantStatus(t, e.a("POST", "/imports", create), 201)
	p := e.impPreview(bank.ID, header+"12-12-2026;C;-3,00;-4,00\n")
	impWantAmounts(t, p, -400)
	if p.Mapping.HeaderLine != 1 {
		t.Fatalf("header line = %d, want 1", p.Mapping.HeaderLine)
	}
}

func TestImportSavedMappingWithoutTheHeader(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	e.impSave(bank.ID, impCSV("10-12-2026;A;-1,00"))
	p := e.impPreview(bank.ID, "11-12-2026;B;-2,00\n12-12-2026;C;-3,00\n")
	impWantStatuses(t, p, "new", "new")
	impWantAmounts(t, p, -200, -300)
	if p.Mapping.HeaderLine != 0 || p.Mapping.HeaderCells != nil {
		t.Fatalf("mapping = %+v, want no header", p.Mapping)
	}
}

func TestImportSavedMappingWithSwappedColumns(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	e.impSave(bank.ID, "Data;Descritivo;Valor;Saldo\n10-12-2026;A;-1,00;1.000,00\n")
	p := e.impPreview(bank.ID, "Data;Descritivo;Saldo;Valor\n11-12-2026;RENDA;350,00;-650,00\n")
	impWantStatuses(t, p, "new")
	impWantAmounts(t, p, -65000)
}

func TestImportSavedMappingWithoutCells(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	old := impDefaultMapping()
	old.HeaderCells, old.AmountColumn = nil, ptr(3)
	create := impCreateBody(bank.ID, impRows(e.impPreview(bank.ID, impTwoAmounts)))
	create["mapping"] = old
	wantStatus(t, e.a("POST", "/imports", create), 201)
	if p := e.impPreview(bank.ID, impTwoAmounts); *p.Mapping.AmountColumn != 2 {
		t.Fatalf("a mapping without header cells was reused: %+v", p.Mapping)
	}
}

func TestImportSavedHeaderlessMapping(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	m := impDefaultMapping()
	m.HeaderLine, m.HeaderCells, m.AmountColumn = 0, nil, ptr(3)
	create := impCreateBody(bank.ID, impRows(e.impPreview(bank.ID, impTwoAmounts)))
	create["mapping"] = m
	wantStatus(t, e.a("POST", "/imports", create), 201)

	p := e.impPreview(bank.ID, "11-12-2026;B;-3,00;-4,00\n12-12-2026;C;-5,00;-6,00\n")
	impWantAmounts(t, p, -400, -600)
	p = e.impPreview(bank.ID, impTwoAmounts)
	if p.Mapping.HeaderLine != 1 || *p.Mapping.AmountColumn != 2 {
		t.Fatalf("a headerless mapping was reused for a file with a header: %+v", p.Mapping)
	}
}

func TestImportHeaderLineOverTransactions(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	csv := impCSV("10-12-2026;A;-1,00", "11-12-2026;B;-2,00", "12-12-2026;C;-3,00")
	for line, want := range map[int][]string{
		3:  {"2 " + impAboveFirst, "3 " + impAboveFirst, "4 "},
		50: {"2 " + impAboveFirst, "3 " + impAboveFirst, "4 " + impAboveFirst},
	} {
		m := impDefaultMapping()
		m.HeaderLine = line
		body := impPreviewBody(bank.ID, csv)
		body["mapping"] = m
		p := decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200)
		var got []string
		for _, r := range p.Rows {
			got = append(got, fmt.Sprintf("%d %s", r.Line, r.Error))
		}
		if !slices.Equal(got, want) {
			t.Errorf("header line %d: rows = %q, want %q", line, got, want)
		}
		if len(p.Columns) != 3 || len(p.Sample) == 0 {
			t.Errorf("header line %d: columns = %q, sample = %q", line, p.Columns, p.Sample)
		}
	}
}

func TestImportControlCharactersInHeader(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	csv := "Data;Descritivo\x00;Valor\n10-12-2026;A;-1,00\n"
	if m := e.impSave(bank.ID, csv); !slices.Equal(m.HeaderCells, []string{"Data", "Descritivo", "Valor"}) {
		t.Fatalf("header cells = %q", m.HeaderCells)
	}
	impWantStatuses(t, e.impPreview(bank.ID, csv), "imported")
}

func TestImportSameLinesWithAnotherText(t *testing.T) {
	t.Parallel()
	note := func(p impPreview, i int) string {
		if d := p.Rows[i].DuplicateOf; d != nil && d.Note != nil {
			return *d.Note
		}
		return ""
	}

	t.Run("another description column", func(t *testing.T) {
		e := newSrcEnvDefault(t)
		bank := e.create("Bank 1", "bank", nil)
		csv := "Data;Descritivo;Valor;Tipo\n10-12-2026;RENDA;-650,00;DEBITO\n11-12-2026;CAFE;-1,00;COMPRA\n"
		p := e.impPreview(bank.ID, csv)
		e.impCommit(bank.ID, impRows(p))
		body := impPreviewBody(bank.ID, csv)
		p.Mapping.DescriptionColumn = 3
		body["mapping"] = p.Mapping
		p = decodeInto[impPreview](t, e.a("POST", "/imports/preview", body), 200)
		impWantStatuses(t, p, "possibleDuplicate", "possibleDuplicate")
		if note(p, 0) != "RENDA" || note(p, 1) != "CAFE" {
			t.Fatalf("duplicates = %+v", p.Rows)
		}
	})

	t.Run("reworded by the bank", func(t *testing.T) {
		e := newSrcEnvDefault(t)
		bank := e.create("Bank 1", "bank", nil)
		e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;COMPRA 123;-5,00", "11-12-2026;RENDA;-650,00"))))
		p := e.impPreview(bank.ID, impCSV("10-12-2026;LOJA DO BAIRRO;-5,00", "11-12-2026;RENDA;-650,00", "12-12-2026;NOVO;-7,00"))
		impWantStatuses(t, p, "possibleDuplicate", "imported", "new")
		if note(p, 0) != "COMPRA 123" {
			t.Fatalf("duplicate = %+v", p.Rows[0])
		}
	})

	t.Run("edited note exported and imported again", func(t *testing.T) {
		e := newSrcEnvDefault(t)
		bank := e.create("Bank 1", "bank", nil)
		e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, impCSV("10-12-2026;RENDA;-650,00", "11-12-2026;CAFE;-1,00"))))
		for _, tx := range e.impTxs(bank.ID) {
			if *tx.Note == "RENDA" {
				e.txPatch(tx.ID, map[string]any{"note": "Rent"})
			}
		}
		p := e.impPreview(bank.ID, e.expFile(q("sourceId", bank.ID)))
		impWantStatuses(t, p, "imported", "possibleDuplicate")
		if note(p, 1) != "Rent" {
			t.Fatalf("duplicate = %+v", p.Rows[1])
		}
	})
}

func TestImportConsecutiveStatements(t *testing.T) {
	t.Parallel()
	e := newSrcEnvDefault(t)
	bank := e.create("Bank 1", "bank", nil)
	daily := func(from, to int) string {
		var lines []string
		for d := from; d <= to; d++ {
			lines = append(lines, fmt.Sprintf("%02d-12-2026;CAFE;-0,80", d))
		}
		return impCSV(lines...)
	}
	e.impCommit(bank.ID, impRows(e.impPreview(bank.ID, daily(1, 5))))
	impWantStatuses(t, e.impPreview(bank.ID, daily(6, 10)), "new", "new", "new", "new", "new")
	impWantStatuses(t, e.impPreview(bank.ID, daily(4, 7)), "imported", "imported", "new", "new")
}
