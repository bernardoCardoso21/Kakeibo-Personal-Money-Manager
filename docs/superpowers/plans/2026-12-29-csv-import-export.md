# CSV Import and Export Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Import transactions from any bank's CSV without duplicates, undo an import, and export transactions to CSV.

**Architecture:** The browser decodes the file and sends text. A stateless preview endpoint parses and classifies the rows using a pure `domain/csvimport` package; a commit endpoint revalidates and stores the rows the owner kept, in one database transaction. Export is one endpoint that reuses the transaction list's filters.

**Tech Stack:** Go (`encoding/csv`), PostgreSQL (goose, sqlc, pgx), OpenAPI (oapi-codegen), React, TanStack Query, Vitest, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md`, section "Phase 17"

## Global Constraints

- CSV text: at most 2 MiB and 5,000 data rows. Request bodies: 4 MiB on `POST /imports/preview` and `POST /imports`, 64 KiB everywhere else.
- Money is int64 cents, parsed by string arithmetic, never floats. Dates on the wire are `YYYY-MM-DD`.
- Imported income defaults to `regular`, so an import never raises the budget unasked.
- `internal/domain/` imports nothing from http or store. Every query filters on `user_id`.
- Web only; no mobile screens. No new dependencies.
- Never edit generated code. Change `api/openapi.yaml` or the SQL, then run `make gen` (Windows Git Bash: `MSYS_NO_PATHCONV=1 make gen`).
- Two commits per unit: failing tests (`test: …`), then the implementation (`feat: …`). No force-push, no `--no-verify`.
- After changing code, run `graphify update .`.
- Never run the app or tests against the owner's real `kakeibo` database.

## Review Focus

1. A description holding NUL or other control characters: they are removed, and the import doesn't fail with a 500 (Task 1).
2. A bank changes its columns, so the saved mapping no longer fits: detection runs again instead of showing only errors (Task 3).
3. Import pressed twice, or resent after a lost response: nothing is stored twice (Task 3).
4. Undo after an imported transaction was edited or moved to another source: it is still deleted, and both balances are right (Task 3).
5. `1.234` with a decimal comma means 1234.00, not 1.23 (Task 1).

## File Structure

| File                                                                                                    | Responsibility                             |
| ------------------------------------------------------------------------------------------------------- | ------------------------------------------ |
| `server/internal/domain/csvimport/mapping.go`                                                           | Mapping type, validation, detection        |
| `server/internal/domain/csvimport/parse.go`                                                             | Text and mapping → rows, amounts, dates    |
| `server/internal/domain/csvimport/match.go`                                                             | Import keys, duplicate matching            |
| `server/migrations/00007_imports.sql`, `server/internal/store/queries/imports.sql`                      | Storage                                    |
| `server/internal/service/imports.go`, `server/internal/http/imports.go`                                 | Preview, commit, list, undo; thin handlers |
| `server/internal/service/export.go`                                                                     | Filtered transactions → CSV bytes          |
| `packages/shared/src/hooks/imports.ts`                                                                  | Queries and mutations                      |
| `apps/web/src/lib/readCsvFile.ts`, `apps/web/src/lib/download.ts`                                       | Decode a file; save a blob                 |
| `apps/web/src/features/imports/ImportPage.tsx`, `MappingForm.tsx`, `ReviewTable.tsx`, `PastImports.tsx` | Steps of the page                          |

---

### Task 0: Start Phase 17

**Files:** Modify `docs/KakeiboSPEC.md`

- [ ] **Step 1:** Create branch `phase-17-csv-import` from the current branch.
- [ ] **Step 2:** In the spec:
  - Add rows 17 to 20 to the Phase overview and the Progress Tracker: 17 `🟡 In progress`, 18 to 20 `⬜ Not started`. Phases 13 and 14 stay deferred.
  - Add a "Phase 17" section with links to the design and this plan, one checkbox per task below, and these acceptance criteria: importing the same file twice adds nothing the second time; undoing an import restores the balance; an exported file imports again; the month's budget doesn't change after importing income with default settings.
  - Add short sections for Phases 18 to 20 (goal, link to the design, "plan written when the phase starts").
  - Add §4.8 "CSV import and export" from the design's Rules. Add the tables to §4.1 and the endpoints to §5.4.
  - Mark B1 as covered by Phase 17 except bank presets and category rules, and B5 as covered for CSV.
  - Add a §8 row dated 2026-12-29: phases 17 to 20 come from the MyCFO comparison and go ahead of the deferred phases.
- [ ] **Step 3:** Commit the spec, design and plan: `chore(spec): start phase 17`.

### Task 1: Parse and detect

**Files:**

- Create: `server/internal/domain/csvimport/mapping.go`, `parse.go`
- Test: `server/internal/domain/csvimport/mapping_test.go`, `parse_test.go`

**Interfaces:**

- Produces:

```go
type DateFormat string // DMY "dmy", MDY "mdy", YMD "ymd"

// Columns are 0-based. Either Amount is set, or both Debit and Credit are.
type Mapping struct {
	Delimiter   string // "," ";" or "\t"
	HeaderLine  int    // 1-based line of the header; 0 when the file has none
	Date        int
	DateFormat  DateFormat
	Description int
	DecimalSep  string // "," or "."
	Amount      *int
	Debit       *int
	Credit      *int
}

type Row struct {
	Line        int // 1-based line in the file
	Date        time.Time
	Cents       int64 // negative leaves the source
	Description string
	Err         string // non-empty: Date and Cents are not usable
}

type Table struct {
	Columns []string   // header names, or "Column 1"… without a header
	Sample  [][]string // first 5 data rows
	Rows    []Row
}

const MaxBytes, MaxRows = 2 << 20, 5000
var ErrTooLarge, ErrTooManyRows, ErrEmpty error

func (m Mapping) Validate() error // *txn.ValidationError-style: field name and message
func Detect(text string) (Mapping, error)
func Parse(text string, m Mapping) (Table, error)
func ParseAmount(s, decimalSep string) (int64, error)
```

- [ ] **Step 1: Write `TestParseAmount`:**

| Input                                                | Sep | Cents  |
| ---------------------------------------------------- | --- | ------ |
| `-34,20`                                             | `,` | -3420  |
| `1.234,56`                                           | `,` | 123456 |
| `1.234`                                              | `,` | 123400 |
| `1,234.5`                                            | `.` | 123450 |
| `1 234,56 €` (also with U+00A0)                      | `,` | 123456 |
| `EUR 12,00`                                          | `,` | 1200   |
| `−5,00` (U+2212), `5,00-`                            | `,` | -500   |
| `12,500`                                             | `,` | 1250   |
| `12,345`, `1,2,3`, `abc`, empty, `10000000000000,01` | `,` | error  |

The last input is one cent over `txn.MaxCents`. `12,500` is valid because the digit past the cents is zero.

- [ ] **Step 2: Write `TestParse`:**
  - Signed column, `dmy` dates `23-12-2026`, `23/12/2026`, `23.12.26` and `23-12-2026 10:15` all give 2026-12-23. `31-02-2026` is an error row.
  - Debit and credit columns: debit `10,00` and debit `-10,00` both give -1000; credit `10,00` gives 1000; both filled is an error row.
  - A zero amount, or a row too short for the mapped columns, is an error row, and `Line` is right when an earlier quoted field contains a line break.
  - Lines before `HeaderLine` and blank lines are ignored. `HeaderLine` 0 gives `Column 1`, `Column 2`.
  - A leading BOM is removed. Quoted fields may hold the delimiter.
  - Descriptions are trimmed, inner whitespace is collapsed, control characters are removed, and text is cut to 500 characters. `'=SUM` becomes `=SUM`, undoing the export's escape (Task 4).
  - 5,001 rows give `ErrTooManyRows`; text over 2 MiB gives `ErrTooLarge`; no data rows gives `ErrEmpty`.
- [ ] **Step 3: Write `TestDetect`** with three made-up files: `;` with 6 preamble lines, `Data;Descritivo;Valor;Saldo` and decimal commas; `,` with `date,description,amount` and ISO dates; tab with `Débito` and `Crédito`. Each must give the full expected `Mapping`, and `Saldo` must never be chosen as the amount. A first date of `03/04/2026` gives `dmy`; a file containing `12/25/2026` gives `mdy`. A file with no recognisable headers still returns a mapping that passes `Validate`.
- [ ] **Step 4:** Run `cd server && go test ./internal/domain/csvimport/`. Expected: build failure. Commit `test: CSV parsing and column detection`.
- [ ] **Step 5: Implement.** Use `encoding/csv` with `LazyQuotes` and `FieldsPerRecord = -1`, and take lines from `FieldPos`. Detection: the delimiter giving the most consistent column count; the header is the line before the first line with a parseable date; columns by lower-cased, accent-free header words (date: `data`, `date`; description: `descri`, `movimento`, `details`, `note`; amount: `valor`, `montante`, `amount`, `importancia`; debit: `debito`, `debit`; credit: `credito`, `credit`), then by which columns parse as dates or amounts. Prefer a signed amount column to a debit and credit pair.
- [ ] **Step 6:** Run the same command. Expected: PASS. Commit `feat: CSV parsing and column detection`.

### Task 2: Keys and duplicates

**Files:** Create `server/internal/domain/csvimport/match.go`; test `match_test.go`

**Interfaces:**

- Consumes: `Row` from Task 1.
- Produces:

```go
// Keys returns one lower-case hex SHA-256 per row, "" for error rows.
func Keys(sourceID uuid.UUID, rows []Row) []string

type Existing struct {
	ID    uuid.UUID
	Date  time.Time
	Cents int64 // signed from the point of view of the imported source
}

// MatchDuplicates maps row index → existing transaction; each existing one is used at most once.
func MatchDuplicates(rows []Row, skip func(i int) bool, existing []Existing) map[int]uuid.UUID
```

- [ ] **Step 1: Write the tests.** `TestKeys`: the same file gives the same keys; two identical rows get different keys; a file that overlaps and adds a third identical row keeps the first two keys; another source, date, amount or description changes the key; descriptions differing only in case give the same key. `TestMatchDuplicates`: 3 days apart matches, 4 doesn't; an opposite sign doesn't; two equal rows and one existing transaction give one match; the nearest date wins; skipped and error rows never match.
- [ ] **Step 2:** Run `cd server && go test ./internal/domain/csvimport/`. Expected: build failure. Commit `test: import keys and duplicate matching`.
- [ ] **Step 3: Implement.** Hash source id, date, cents, lower-cased description and the row's position among identical rows, with a separator that can't occur in a description (`\x1f`). Match greedily in file order.
- [ ] **Step 4:** Run again. Expected: PASS. Commit `feat: import keys and duplicate matching`.

### Task 3: Storage, service and API

**Files:**

- Create: `server/migrations/00007_imports.sql`, `server/internal/store/queries/imports.sql`, `server/internal/service/imports.go`, `server/internal/http/imports.go`
- Modify: `api/openapi.yaml`, `server/internal/http/api.go` (field `Imports *service.Imports`), `server/internal/app/app.go`, `server/internal/http/middleware.go` (`limitBody`), `apps/web/api-paths.ts`, `install/Caddyfile`
- Test: `server/internal/app/imports_test.go`, `server/internal/app/hardening_test.go`, `apps/web/src/apiPaths.test.ts`

**Interfaces:**

- Consumes: Tasks 1 and 2; `txn.NewEntry`, `txn.NewTransfer`; service helpers `lockSources`, `checkCategory`, `inSnapshot`.
- Produces: `service.NewImports(pool)` and these schemas (tag `Imports`):

```yaml
CsvMapping:        # required: all except amountColumn, debitColumn, creditColumn
  delimiter: "," | ";" | "\t", headerLine: int, dateColumn: int, dateFormat: dmy|mdy|ymd,
  descriptionColumn: int, decimalSeparator: "," | ".", amountColumn, debitColumn, creditColumn: int
ImportPreviewRequest: { sourceId, content: string, mapping?: CsvMapping }
ImportPreview:
  columns: string[], sample: string[][], mapping: CsvMapping, rows: ImportPreviewRow[]
ImportPreviewRow:  # required: line, status
  line: int, status: new|imported|possibleDuplicate|error, error: string,
  key: string, date, amount: Money (signed), description: string,
  categoryId: uuid, incomeKind, addsToBudget: boolean,
  duplicateOf: { id, date, note? }
ImportCreate:      { sourceId, fileName (1–255), mapping, rows: ImportRow[] (1–5000) }
ImportRow:         # required: key, type, date, amount
  key: 64 hex, type: expense|income|transfer, date, amount: Money (signed), note,
  categoryId, incomeKind, addsToBudget,   # expense and income
  otherSourceId                           # transfer
ImportResult:      { importId?: uuid, imported: int, skipped: int }
Import:            { id, sourceId, fileName, transactionCount: int, createdAt }
```

Operations: `previewImport` (200), `createImport` (201; 200 when nothing new was stored), `listImports` (`{items}`, latest 20), `undoImport` (`DELETE /imports/{id}`, 204). Create and undo document 409; both posts document 413.

- [ ] **Step 1: Write the failing tests** with `newSrcEnvDefault` and the existing helpers. Add a helper `impPreview(sourceID, csv string) impPreview` and `impCommit(sourceID string, rows []impRow) impResult`, where the rows come from the preview.

| Test                               | Asserts                                                                                                                                                                                                                                                           |
| ---------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestImportRoundTrip`              | 3 rows import; the balance moves by their sum; notes equal descriptions                                                                                                                                                                                           |
| `TestImportSameFileTwice`          | second preview: all `imported`; committing the first rows again: 200, imported 0, skipped 3, no `importId`, no new record                                                                                                                                         |
| `TestImportOverlappingFile`        | only the new rows are `new`; two equal coffees on one day both import                                                                                                                                                                                             |
| `TestImportPossibleDuplicate`      | a manual expense 2 days away is flagged with its id; a recurring post is too                                                                                                                                                                                      |
| `TestImportTransferBothSides`      | a transfer imported into Bank 1 is flagged when Bank 2's file is previewed                                                                                                                                                                                        |
| `TestImportTransferDirection`      | negative goes from this source to the other; positive comes from it                                                                                                                                                                                               |
| `TestImportCategorySuggestion`     | the latest same-type transaction with that note (any case) gives category, income kind and adds-to-budget; an archived category isn't suggested; otherwise the system "Other" or "Other income", even after renaming it                                           |
| `TestImportIncomeKeepsBudget`      | income imported with the preview's defaults leaves `GET /budgets/2026-12` unchanged                                                                                                                                                                               |
| `TestImportMappingRemembered`      | an edited mapping is used by the next preview of that source only                                                                                                                                                                                                 |
| `TestImportMappingNoLongerFits`    | if no row parses with the saved mapping, the preview uses a detected one                                                                                                                                                                                          |
| `TestImportAllOrNothing`           | one bad row (archived category) → 409, and nothing is stored                                                                                                                                                                                                      |
| `TestImportValidation`             | 400 with the field `rows[1].…` for: type against sign, zero amount, a category of the wrong kind, a missing or same `otherSourceId`, a malformed key, an unknown source, the same key twice in one request; 400 for an invalid mapping, empty text and 5,001 rows |
| `TestImportArchivedSource`         | preview and commit → 409                                                                                                                                                                                                                                          |
| `TestImportUndo`                   | balances return, including after one transaction was edited and moved to another source; the file can then be imported again; 409 if an involved source is archived                                                                                               |
| `TestImportIsolation`              | user B gets 404 on A's import, 400 on A's source, and doesn't see A's imports, suggestions or duplicates                                                                                                                                                          |
| `TestDeleteSourceWithUndoneImport` | after an undo, the source can be deleted                                                                                                                                                                                                                          |
| `TestImportBodyLimit` (hardening)  | 1 MiB is accepted on both import posts; over 4 MiB → 413; `/transactions` still rejects over 64 KiB                                                                                                                                                               |

Also add `/imports` to the `apiPaths` test.

- [ ] **Step 2:** Write the migration and the OpenAPI changes, run `make gen`, then `cd server && go test ./internal/app/ -run 'Import|Oversized'`. Expected: FAIL. Commit `test: CSV imports`. The migration:

```sql
CREATE TABLE import_mappings (
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source_id UUID NOT NULL,
    mapping JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, source_id),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id) ON DELETE CASCADE
);
CREATE TABLE imports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source_id UUID NOT NULL,
    file_name TEXT NOT NULL CHECK (file_name <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id) ON DELETE CASCADE
);
ALTER TABLE transactions
    ADD COLUMN import_id UUID,
    ADD COLUMN import_key TEXT,
    ADD FOREIGN KEY (user_id, import_id) REFERENCES imports (user_id, id) ON DELETE SET NULL (import_id);
CREATE UNIQUE INDEX transactions_import_key ON transactions (user_id, import_key) WHERE import_key IS NOT NULL;
CREATE INDEX transactions_import_idx ON transactions (import_id) WHERE import_id IS NOT NULL;
```

Write the matching Down section.

- [ ] **Step 3: Implement.**
  - Preview reads in one snapshot. Existing transactions come from `source_ledger` joined to `transactions` and `imports`, excluding those whose import was into this source.
  - Commit locks the import source and every other source in one `lockSources` call, checks each distinct category once, then inserts with `ON CONFLICT (user_id, import_key) WHERE import_key IS NOT NULL DO NOTHING`. If nothing was inserted, it rolls back the import record but still saves the mapping.
  - Undo locks the import's transactions, then all their sources, deletes the transactions and then the record.
  - `limitBody` picks 4 MiB for the two POST paths by exact match.
- [ ] **Step 4:** Run `cd server && go test ./...`, `pnpm --filter @kakeibo/web test` and `make lint-api`. Expected: PASS. Commit `feat: CSV imports`.

### Task 4: Export

**Files:**

- Create: `server/internal/service/export.go`
- Modify: `api/openapi.yaml` (before `/transactions/{id}`), `server/internal/store/queries/transactions.sql`, `server/internal/service/transactions.go` (share the filter validation with `List`), `server/internal/http/transactions.go`
- Test: `server/internal/app/export_test.go`

**Interfaces:**

- Produces: `func (s *Transactions) Export(ctx context.Context, userID uuid.UUID, lq ListQuery) ([]byte, error)`; operation `exportTransactions` on `GET /transactions/export`, with the list's parameters except `cursor` and `limit`, returning `text/csv; charset=utf-8` and `Content-Disposition: attachment; filename="kakeibo-transactions.csv"`.

- [ ] **Step 1: Write the failing tests:**
  - `TestExportFormat`: the exact bytes for one expense, one income, one transfer and one decreasing adjustment, newest first. The file starts with a BOM and `date;type;amount;source;to_source;category;income_kind;adds_to_budget;note`, uses CRLF, and writes amounts as `-12,50` (transfers are negative). `adds_to_budget` is `yes`, `no` or empty.
  - `TestExportEscapesFormulas`: notes and names starting with `=`, `+`, `-`, `@`, tab or carriage return get a leading `'`; amounts don't.
  - `TestExportFilters`: each list filter gives the same rows as the list, and more than 200 rows are all present.
  - `TestExportImportsAgain`: expenses and incomes exported from one source, then imported into a new one, give the same balance change, dates and notes.
  - `TestExportIsolation`: user B's file has only the header. An invalid filter gives 400.
- [ ] **Step 2:** Run `make gen`, then `cd server && go test ./internal/app/ -run Export`. Expected: FAIL. Commit `test: transaction export`.
- [ ] **Step 3:** Implement with `csv.Writer` (`Comma = ';'`, `UseCRLF = true`). Order by date desc, id desc.
- [ ] **Step 4:** Run `cd server && go test ./...`. Expected: PASS. Commit `feat: transaction export`.

### Task 5: Shared hooks and file helpers

**Files:**

- Create: `packages/shared/src/hooks/imports.ts`, `apps/web/src/lib/readCsvFile.ts`, `apps/web/src/lib/download.ts`
- Modify: `packages/shared/src/hooks/keys.ts` (`imports: ['imports']`, also refreshed by `invalidateMoney`), `packages/shared/src/hooks/transactions.ts`, `packages/shared/src/index.ts`
- Test: `packages/shared/src/hooks/imports.test.tsx`, `apps/web/src/lib/readCsvFile.test.ts`

**Interfaces:**

- Produces:

```ts
usePreviewImport(); // mutation: Schemas['ImportPreviewRequest'] → ImportPreview
useCreateImport(); // mutation: Schemas['ImportCreate'] → ImportResult
useImports(); // query: Import[]
useUndoImport(); // mutation: id → void
useExportTransactions(); // mutation: TransactionFilters → Blob (parseAs: 'blob')
readCsvFile(file: File): Promise<string>; // throws Error with a readable message over 2 MiB
downloadBlob(blob: Blob, fileName: string): void;
```

- [ ] **Step 1: Write the failing tests.** Hooks: create and undo refresh sources, transactions, summaries and the import list; preview refreshes nothing; an export passes its filters and returns the bytes with the BOM. `readCsvFile`: UTF-8 with `ç`; Windows-1252 bytes for `Descrição` (`0xE7 0xE3`); UTF-16 LE with a BOM; a file over 2 MiB rejects with "The file is larger than 2 MB."
- [ ] **Step 2:** Run `pnpm turbo test`. Expected: FAIL. Commit `test: import hooks and file reading`.
- [ ] **Step 3:** Implement. Choose UTF-16 by its BOM, then strict UTF-8 (`fatal: true`), then `windows-1252`.
- [ ] **Step 4:** Run `pnpm turbo test typecheck`. Expected: PASS. Commit `feat: import hooks and file reading`.

### Task 6: Import page and export button

**Files:**

- Create: `apps/web/src/routes/_app.import.tsx`, the four components in `apps/web/src/features/imports/`
- Modify: `apps/web/src/features/transactions/TransactionsPage.tsx` (header actions)
- Test: `apps/web/src/features/imports/ImportPage.test.tsx`, `apps/web/src/features/transactions/TransactionsPage.test.tsx`

**Interfaces:** Consumes the hooks and helpers from Task 5, and `AdjustDialog`.

Behaviour:

- Steps are File, Columns, Review and Done, as sketched in the design. Choosing a file previews it at once. If any row parses, the page goes to Review with an "Edit columns" button; otherwise it opens Columns.
- Changing the columns previews again and discards row edits. The Columns step shows the sample rows.
- Review: `new` rows are ticked, `possibleDuplicate` rows unticked with the date and note they match, `imported` and `error` rows can't be ticked. Filter by status; show 100 rows at a time with "Show more". Each row can change type (the sign fixes expense or income; transfer is always offered), category, income kind and other source. A bulk category select applies to ticked rows of the matching type.
- The Import button shows the count, and is disabled at 0, while sending, or while a ticked transfer has no other source.
- Done shows imported and skipped counts, Undo, and "Reconcile balance".
- Past imports are listed on the File step with file name, source, date, count and Undo. Undo asks for confirmation and says that edited transactions are deleted too.
- Archived sources can't be chosen. With no active source, link to Sources.
- Transactions gets "Import" (a link) and "Export CSV", which exports the current filters.

- [ ] **Step 1: Write the failing tests:** default ticks per status; the sent rows match the edits (category, transfer with other source, unticked rows left out); the button's count and disabled states; a transfer without its other source blocks; changing a column previews again with the new mapping; bulk category skips incomes when an expense category is chosen; a server error is shown and the edits are kept; undo from Done and from the list; 150 rows show 100 and then all, and rows not yet shown are still imported; Export sends the active filters; Import links to `/import`.
- [ ] **Step 2:** Run `pnpm --filter @kakeibo/web test`. Expected: FAIL. Commit `test: import page`.
- [ ] **Step 3:** Implement with the existing `Card`, `Field`, `NativeSelect` and `Button` components. Below 640 px, each row becomes a stacked card.
- [ ] **Step 4:** Run `pnpm turbo test typecheck lint build`. Expected: PASS. Commit `feat: import page and export button`.

### Task 7: End-to-end check

**Files:** Modify `apps/web/e2e/money-flow.spec.ts`

- [ ] **Step 1:** Append to the end of the existing test: import a 3-row CSV into `E2E Bank` through the file input, expect "3 imported" and the new balance; import it again and expect nothing to import; undo, and expect the old balance; click Export CSV and expect a download named `kakeibo-transactions.csv`.
- [ ] **Step 2:** Run `make e2e`. Expected: PASS. Commit `test: CSV import and export end to end`.
- [ ] **Step 3:** Review the page in a browser against the demo database, at 1280 px and 390 px, light and dark, keyboard only, and with a 5,000-row file. Fix what's wrong, with a test for each behaviour bug.

### Task 8: Close the phase

**Files:** Create `docs/adr/0017-csv-import-and-export.md`; modify `docs/KakeiboSPEC.md`, `README.md`

- [ ] **Step 1:** Write the ADR: column mapping over bank parsers, the stateless preview, import keys, why possible duplicates are only flagged, regular income by default, and the export format. Add import and export to the README's feature list.
- [ ] **Step 2:** Run at the same time: `cd server && go test ./...`, `pnpm turbo lint typecheck test build` and `make lint`. Then run `make test-install` alone. Expected: all green, and `make gen` leaves no diff.
- [ ] **Step 3:** Run `graphify update .`, fill in the Session log, tick the boxes, set Phase 17 to Done and commit `chore(spec): complete phase 17`. Print a short handover summary.

The owner's real database gets the new tables the next time they run `make migrate`, which backs it up first. This plan doesn't run it. A test with a real bank file is left to the owner, because it holds personal data.
