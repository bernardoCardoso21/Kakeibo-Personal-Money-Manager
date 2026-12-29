# CSV import and export, income trends, forecast and tax set-aside: design

- Date: 2026-12-29
- Status: approved by the owner
- Spec phases: 17 to 20 (to be added to `docs/KakeiboSPEC.md`)

## Intent

A comparison with MyCFO (https://my-cfo.com/) showed four gaps worth closing: entering everything by hand, no view of how each income stream develops, no look at the months ahead, and nothing that reserves money for tax.

Items marked **(owner)** were decided by the owner. The rest are proposals they can change.

## Phases

| Phase | Feature               | Migration | Depends on |
| ----- | --------------------- | --------- | ---------- |
| 17    | CSV import and export | 00007     | none       |
| 18    | Income stream trends  | none      | none       |
| 19    | Forecast              | none      | none       |
| 20    | Tax set-aside         | 00008     | none       |

Import goes first because the other three are more useful with more history. Each phase is one session and can ship alone. Phase 17 is the largest; if it doesn't fit one session, export moves to its own phase.

## Goals

- Import a CSV from any bank without a parser for that bank, and never import the same line twice.
- Export transactions to a file that opens correctly in Excel and can be imported again.
- See each income stream per month and whether it is growing.
- See committed and projected money for the coming months, always shown apart.
- Know how much of the income to keep for tax, and have free money reflect it.

## Non-goals

- Bank connections, separate business and personal spaces, and PDF or OFX files.
- Rules that categorise by text (backlog B4), and JSON or PDF export (rest of B5).
- Tax calculation, brackets, VAT, deductions or deadlines. The set-aside is an estimate the owner controls.
- Mobile screens; mobile work is deferred.

## Anti-goals

- An import must not silently change the month's budget or create duplicates.
- A projection must never look like a fact.
- Safe-to-spend, the monthly budget and named budgets keep their current rules.

## Phase 17: CSV import and export

### Approaches

1. **General column mapping, remembered per source. Picked (owner).** Works for any bank; the first import needs some setup.
2. **A fixed parser per bank.** No setup, but needs sample files and breaks when a bank changes its format.
3. **Both.** The most work, for a small gain once a mapping is remembered.

### Flow

```
Import transactions
1 File      Source [ActivoBank v]   [Choose CSV file]
2 Columns   Date [Data v] dd-mm-yyyy   Amount [Valor v] 1.234,56   Description [Descritivo v]
3 Review    212 rows · 198 new · 11 already imported · 2 possible duplicates · 1 error
   [x] 23 Dec  CONTINENTE LISBOA    -34,20   Expense   [Food v]
   [ ] 22 Dec  COMPRA CARDMARKET    -12,00   Possible duplicate of 22 Dec "Singles"
   [x] 20 Dec  TRF P/ POUPANCA     -200,00   Transfer  [Savings v]
4 Done      198 imported   [Undo import]   [Reconcile balance]
```

The page is `/import`, opened from a button on Transactions.

### Rules (new spec section, §4.8)

- **File:** the browser decodes it (UTF-8, falling back to Windows-1252) and sends text. At most 2 MiB and 5,000 rows.
- **Mapping:** delimiter (`,` `;` or tab), header row, date column and format, description column, decimal separator, and either one signed amount column or separate debit and credit columns. The server suggests one on the first import and saves the one used, per source.
- **Amounts** are parsed to cents by string arithmetic, never floats. A row with a bad date, a bad amount or an amount of zero is an error row: shown with its line number, never imported.
- **Type:** negative is an expense, positive an income. The owner can change a row to a transfer and pick the other source, so moving money between accounts isn't counted as income or spending.
- **Already imported:** each imported row stores a key, the hash of source, date, signed amount, description, and its position among identical rows in the file. The key is unique per user, so moving a transaction to another source doesn't bring it back. Two equal coffees on one day both import, and an overlapping file imports only what is new.
- **Possible duplicate:** an existing transaction on the same source with the same signed amount, dated within 3 days, that didn't come from an import into this source. This catches entries typed by hand, recurring posts, and the other side of a transfer. These rows start unticked. One existing transaction matches at most one row.
- **Category:** copied from the latest transaction of the same type with the same description, otherwise "Other" or "Other income". Editable per row and for all selected rows.
- **Income kind:** copied from the same match, otherwise `regular`. Manual extra income raises the budget by default, but an import must not do so unasked. Editable per row.
- **Commit:** all or nothing, in one database transaction. Rows whose key already exists are skipped and counted.
- **Undo:** each import is recorded. Undoing it deletes the transactions it created, including ones edited since, after a confirmation. It fails with 409 if an involved source is archived.
- **Balance:** imported rows change the source's balance like any other transaction. The last step shows the new balance and links to the existing reconcile dialog, because older history shifts a balance that was already right.

### Data

Migration `00007_imports.sql`:

- `import_mappings`: one row per `(user_id, source_id)` with the mapping fields.
- `imports`: id, user_id, source_id, file_name, created_at.
- `transactions`: nullable `import_id` and `import_key`, with a unique index on `(user_id, import_key)`.
- Foreign keys are composite on `user_id`, as elsewhere. Deleting a source removes its mapping and import records.

### API

| Endpoint                   | Behaviour                                                                                           |
| -------------------------- | --------------------------------------------------------------------------------------------------- |
| `POST /imports/preview`    | Source, text and optional mapping in; columns, mapping used and classified rows out. Writes nothing |
| `POST /imports`            | Source, file name, mapping and the chosen rows in; import id, imported and skipped counts out       |
| `GET /imports`             | Latest 20 imports with their current transaction counts                                             |
| `DELETE /imports/{id}`     | Undo                                                                                                |
| `GET /transactions/export` | The transactions matching the same filters as the list, as `text/csv`                               |

- `limitBody` allows 4 MiB (JSON adds overhead to the 2 MiB of text) on `POST /imports/preview` and `POST /imports`, and keeps 64 KiB everywhere else.
- `/imports` is added to `apps/web/api-paths.ts` and to the home install's Caddy routes.
- The commit revalidates every row with `txn.NewEntry` and `txn.NewTransfer`. The client is not trusted.

### Export format

- UTF-8 with BOM, `;` as delimiter and a decimal comma, which is what Excel expects with Portuguese settings.
- Columns: date, type, signed amount, source, destination source, category, income kind, adds to budget, note.
- Text cells starting with `=`, `+`, `-`, `@`, tab or carriage return get a leading `'`, so a note can't run as a formula.

### Code

`domain/csvimport` is pure: format detection, parsing, keys and duplicate matching. A new `Imports` service does the rest.

## Phase 18: income stream trends

### Approaches

1. **A section in the monthly report, from one new endpoint. Picked.** It sits where income is already shown.
2. **Twelve calls to `/summary/month`.** No new endpoint, but that response has no income categories, and it is slow.
3. **A separate page.** Too much for one chart and one table.

### Rules (§4.9)

- `GET /summary/income-trend?end=YYYY-MM&months=12`: `months` is 3 to 24 and defaults to 12; `end` defaults to the current month.
- One stream per income category with income in the window, archived ones included. Months without income are 0.
- **Change** compares the average of the last 3 complete months with the 3 before them. The current month is never complete. It is empty when the earlier average is 0 or the window has fewer than 6 complete months.

### Web

A stacked bar per month and a table (stream, total, monthly average, change) under the Month view of Reports, ending at the month shown. Colours come from the ADR-0010 chart palette. Changes have a sign and words, not colour alone.

## Phase 19: forecast

### Approaches

1. **Recurring items plus a 3-month average. Picked (owner).** Realistic, with the estimate shown apart.
2. **Recurring items only.** Exact, but too optimistic without daily spending.
3. **Recurring items plus the full budget.** Cautious, but says nothing about variable income.

### Rules (§4.10)

- `GET /forecast?months=6`: `months` is 1 to 12. The result has the rest of the current month, then that many full months.
- **Committed:** occurrences of active recurring rules that aren't posted yet, plus transactions already entered with a future date. Paused rules, and rules held by an archived source or category, don't count.
- **Projected:** the average monthly income and expense over the last 3 complete months, leaving out transactions posted by a rule (those with an `occurrence_date`, which survives deleting the rule).
  - With less history, the average uses the complete months since the first transaction. With none, there is no projection and the page says why.
  - In each month, amounts already entered outside a rule are subtracted from the projection, to a minimum of 0. Otherwise they would count twice.
- **Balance:** starts from today's net worth **without** future-dated transactions, because the stored net worth already includes them. Each month then adds committed and projected income and subtracts committed and projected expenses. A second line shows the balance from committed items only.
- Transfers and adjustments never count. Tax set-asides don't change the forecast.
- **Known limit:** a bill typed by hand in the last 3 months and since turned into a rule counts in both until those months pass. The page says the projection is an estimate.

### Web

A new Forecast page with a chart of the two balance lines, a table per month (committed in and out, projected in and out, closing balance) and the committed items of each month on demand. Projected figures are labelled and drawn with a dashed line.

`/forecast` is added to `api-paths.ts` and to Caddy.

### Code

`domain/forecast` is pure: occurrences, averages and an opening balance in, months out. It reuses `recurrence.OccurrencesBetween`.

## Phase 20: tax set-aside

### Approaches

1. **A percentage per income category. Picked (owner).** Treats Cardmarket and Metafy differently.
2. **One percentage for all taxable income.** Simpler, but too coarse.
3. **A savings goal filled by hand.** Needs no code, but is easy to forget.

### Rules (§4.11, and a change to §4.2)

- An income category can have a **tax rate**, from 0.01% to 100% with two decimals, stored as basis points, and a **counts from** date. The form suggests 1 January of the current year.
- An expense category can be marked as **tax payments**, also with a counts-from date. Paying tax lowers net worth and the reserve by the same amount, so free money doesn't move.
- `set_aside(category)` = Σ income in the category since its date × rate, rounded up to the cent.
- `tax_reserve` = max(0, Σ set_aside − Σ tax payments since their date).
- **(owner)** `free money = net worth − allocated to goals − tax reserve`. It may be negative, as today.
- **(owner)** Safe-to-spend and budgets don't change.
- Changing a rate applies to all income since the date, as changing a named budget's amount does. To start a new year clean, move the dates.
- Archived categories still count.

### Data and API

- Migration `00008_tax_set_aside.sql`: `categories` gains `tax_rate_bps`, `tax_payments` and `tax_from`, with checks that a rate is only on income, payments only on expense, and a date is present exactly when either is set.
- `Category`, its create and its update carry the new fields.
- `GET /dashboard` gains `taxReserve`, and its `freeMoney` changes as above.
- `GET /tax-reserve` returns the reserve, each category's income, rate and set-aside, and the payments total. It is added to `api-paths.ts` and to Caddy.

### Web

- The category dialog gains the rate or the tax-payments switch, with the date.
- The dashboard shows "Reserved for tax" next to the goals amount, with the breakdown on demand, only when a category has a rate. The text says it is an estimate, not tax advice.

## Testing

- **Domain (table tests):** decimal and thousands separators, date formats, quoted fields, debit and credit columns, repeated rows, overlapping files; change with missing months; averages with short history, month ends, year ends and held rules; rate rounding and very large sums.
- **API:** user isolation on every endpoint, each validation rule, the body limits, importing the same file twice, undo, archived sources, formula escaping, and an export that imports again.
- **Regression:** existing summary and dashboard tests pass unchanged when no category has tax fields.
- **Web:** mapping, review and undo; labels that keep projected apart from committed; loading, empty and error states. 390 px, dark mode and keyboard.
- **E2E:** one flow per phase.

## Process

Follows `CLAUDE.md`: each phase is added to the tracker, gets its own plan in `docs/superpowers/plans/`, tests first, an ADR, demo data where it helps, and a decisions log entry. Backlog B1 is covered except for bank presets and category rules, and B5 is covered for CSV.

## Left to the builder

Component structure, SQL shape, exact wording and demo examples.
