# Named Budgets Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Let the owner create several named budgets, each covering chosen expense categories and repeating every N weeks, month or year.

**Architecture:** Named budgets sit next to the monthly budget, with their own tables, service and `/named-budgets` endpoints. A pure domain function turns a date into a period; the service sums matching expenses for it. The web Budgets page lists them under the unchanged monthly panel.

**Tech Stack:** Go, PostgreSQL (goose, sqlc, pgx), OpenAPI (oapi-codegen), React, TanStack Query, zod, Vitest, Playwright.

**Spec:** `docs/superpowers/specs/2026-12-28-named-budgets-design.md`

## Global Constraints

- The monthly budget, safe-to-spend, income bar, dashboard and reports don't change. Their existing tests pass unedited.
- Web only; no mobile screens.
- Money is int64 cents. Dates on the wire are `YYYY-MM-DD`. "Today" comes from the injected clock in `APP_TIMEZONE`.
- `internal/domain/` imports nothing from http or store. Every query filters on `user_id`.
- Never edit generated code. Change `api/openapi.yaml` or the SQL, then run `make gen` (on Windows Git Bash: `MSYS_NO_PATHCONV=1 make gen`; without `make`, run the recipe lines of that target).
- Name: trimmed, 1 to 100 characters, unique among the user's active budgets ignoring case. Amount: more than 0. `interval_weeks`: 1 to 52.
- Two commits per unit: failing tests (`test: …`), then the implementation (`feat: …`). No force-push, no `--no-verify`.
- Independent slow checks (Go tests, web tests, lint) run at the same time in one tool call. No check is skipped.
- After changing code, run `graphify update .`.

## Review Focus

1. Editing a budget that holds an archived category: saving must work and keep that category (Tasks 2 and 5).
2. Renaming a budget to the same name in different case (`Groceries` → `groceries`): no false duplicate error (Task 2).
3. The same category sent twice: stored once, and its expenses counted once (Task 2).
4. Moving an expense to another category, or deleting it: spent changes in the API and on the open page (Tasks 2 and 4).
5. Changing a budget's period while viewing an old one: the card returns to the current period (Task 5).

## File Structure

| File                                                                                             | Responsibility                       |
| ------------------------------------------------------------------------------------------------ | ------------------------------------ |
| `server/internal/domain/budget/recurring_period.go`                                              | Date → period bounds, pure           |
| `server/migrations/00006_named_budgets.sql`, `server/internal/store/queries/named_budgets.sql`   | Storage                              |
| `server/internal/service/named_budgets.go`, `server/internal/http/named_budgets.go`              | Rules; thin handlers                 |
| `packages/shared/src/hooks/namedBudgets.ts`                                                      | Queries and mutations                |
| `apps/web/src/features/budgets/NamedBudgetCard.tsx`, `NamedBudgetDialog.tsx`, `NamedBudgets.tsx` | Card with paging; form; list section |

---

### Task 0: Start Phase 16

**Files:** Modify `docs/KakeiboSPEC.md`

- [ ] **Step 1:** Create branch `phase-16-named-budgets` from the current branch.
- [ ] **Step 2:** In the spec:
  - Add row 16 "Named budgets" to the Phase overview and the Progress Tracker (`🟡 In progress`).
  - Add a "Phase 16" section after Phase 15, with links to the design and this plan, one checkbox per task below, and these acceptance criteria: a budget over two categories shows their combined spending; a 2-week budget pages across a year end; monthly budget numbers are unchanged.
  - Add §4.7 "Named budgets" with the design's Rules section. Add both tables to §4.1 and the endpoints to §5.4. Retitle §4.3 "Monthly budget (week and day are derived)" and point it to §4.7.
  - Mark backlog B2 as covered by Phase 16.
  - Add a §8 row dated 2026-12-28: named budgets sit next to the monthly budget rather than replacing it, ADR-0016.
- [ ] **Step 3:** Commit the spec, design and plan: `chore(spec): start phase 16`.

### Task 1: Period maths

**Files:**

- Create: `server/internal/domain/budget/recurring_period.go`
- Test: `server/internal/domain/budget/recurring_period_test.go`

**Interfaces:**

- Produces:

```go
type PeriodKind string // PeriodWeeks "weeks", PeriodMonth "month", PeriodYear "year"

// IntervalWeeks and StartWeek are used only by PeriodWeeks; StartWeek is a Monday.
type RecurringPeriod struct {
	Kind          PeriodKind
	IntervalWeeks int
	StartWeek     time.Time
}

var ErrPeriodOutOfRange error // a bound falls outside years 0001–9999

func (p RecurringPeriod) Containing(d time.Time) (from, to time.Time, err error)
```

- [ ] **Step 1: Write `TestRecurringPeriodContaining`**, a table test using the existing `date` helper. "2w" means 2 weeks from Monday 2026-12-21.

| Case                                         | Date       | Expected from – to      |
| -------------------------------------------- | ---------- | ----------------------- |
| 2w, first day                                | 2026-12-21 | 2026-12-21 – 2027-01-03 |
| 2w, last day, across the year end (2026-W53) | 2027-01-03 | 2026-12-21 – 2027-01-03 |
| 2w, next period                              | 2027-01-04 | 2027-01-04 – 2027-01-17 |
| 2w, day before the start                     | 2026-12-20 | 2026-12-07 – 2026-12-20 |
| 2w, exactly one period before                | 2026-12-07 | 2026-12-07 – 2026-12-20 |
| 2w, spring clock change                      | 2027-03-28 | 2027-03-15 – 2027-03-28 |
| 1 week from 2026-12-21                       | 2026-12-30 | 2026-12-28 – 2027-01-03 |
| 52 weeks from 2026-01-05                     | 2027-01-03 | 2026-01-05 – 2027-01-03 |
| month, leap February                         | 2028-02-10 | 2028-02-01 – 2028-02-29 |
| month, February                              | 2027-02-28 | 2027-02-01 – 2027-02-28 |
| year                                         | 2026-12-31 | 2026-01-01 – 2026-12-31 |

Also assert `errors.Is(err, ErrPeriodOutOfRange)` for 2w on 9999-12-31 and for 3 weeks from 2026-12-21 on 0001-01-01. 2w on 0001-01-01 is valid: 0001-01-01 – 0001-01-14.

- [ ] **Step 2:** Run `cd server && go test ./internal/domain/budget/`. Expected: build failure, `RecurringPeriod` undefined. Commit `test: named budget periods`.
- [ ] **Step 3: Implement.** Week index = floor division of whole days since `StartWeek` by `7·N`; Go truncates toward zero, so negative remainders need adjusting. Count days from Unix seconds rather than `time.Duration`, which overflows after about 292 years.
- [ ] **Step 4:** Run the same command. Expected: PASS. Commit `feat: named budget periods`.

### Task 2: Storage, service and API

**Files:**

- Create: `server/migrations/00006_named_budgets.sql`, `server/internal/store/queries/named_budgets.sql`, `server/internal/service/named_budgets.go`, `server/internal/http/named_budgets.go`
- Modify: `api/openapi.yaml`, `server/internal/http/api.go` (field `NamedBudgets *service.NamedBudgets`), `server/internal/app/app.go:82`
- Test: `server/internal/app/named_budgets_test.go`

**Interfaces:**

- Consumes: `budget.RecurringPeriod`, `budget.Percent`, `budget.StatusOf`; service helpers `validAmount`, `inTx`, `text`.
- Produces: `service.NewNamedBudgets(pool, now, loc)` and these OpenAPI schemas:

```yaml
NamedBudget:       # required: all except intervalWeeks, startWeek, archivedAt
  id, name, amount: Money, categoryIds: uuid[], period: weeks|month|year,
  intervalWeeks: int, startWeek: date,      # present only for weeks
  from: date, to: date, spent: Money, remaining: Money, percent: number,
  status: BudgetStatus, archivedAt, createdAt, updatedAt
NamedBudgetCreate: # required: name, amount, categoryIds, period
  name, amount, categoryIds (minItems 1), period, intervalWeeks (1–52), startWeek
NamedBudgetUpdate: # minProperties 1; the Create fields, all optional, plus archived: boolean
```

Operations: `listNamedBudgets` (`date`, `includeArchived`, returns `{items}`), `createNamedBudget` (201), `getNamedBudget` (`date`), `updateNamedBudget`, `deleteNamedBudget` (204). Tag `Budgets`. Create and update document 409.

- [ ] **Step 1: Write the failing tests**, using `newSrcEnvDefault` (today is 2026-12-14), `budExpense`, `categoryNamed`, `createCategory`, `txArchiveCategory` and `wantProblemField`. Add a helper `nbCreate(name string, cents int64, period map[string]any, categoryIDs ...string) nbBudget`.

| Test                                      | Asserts                                                                                                                                                                                                                                                                                                                                                                                 |
| ----------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `TestNamedBudgetSpentAcrossCategories`    | Month budget 60000 over TCGs and Trips; expenses of 10000 in each, 5000 in Food, plus an income and a transfer. Spent 20000, remaining 40000, status `ok`, from 2026-12-01, to 2026-12-31                                                                                                                                                                                               |
| `TestNamedBudgetStatus`                   | Amount 10000: spent 7999 `ok`, 8000 `warning`, 10000 `over`, 12000 `over` with remaining −2000                                                                                                                                                                                                                                                                                          |
| `TestNamedBudgetPeriodBoundaries`         | 2 weeks from 2026-12-07: expenses on 12-06, 12-07, 12-20 and 12-21. The default period counts only 12-07 and 12-20; `date=2026-12-06` returns 11-23 to 12-06 and counts only 12-06                                                                                                                                                                                                      |
| `TestNamedBudgetSharedCategory`           | Two budgets with Food both count the same expense                                                                                                                                                                                                                                                                                                                                       |
| `TestNamedBudgetDuplicateCategoryIDs`     | Food sent twice: `categoryIds` has one entry and an expense counts once                                                                                                                                                                                                                                                                                                                 |
| `TestNamedBudgetFollowsExpenseChanges`    | Patching the expense to another category, then deleting a second expense, lowers spent each time                                                                                                                                                                                                                                                                                        |
| `TestNamedBudgetValidation`               | 400 with the field for: blank and 101-character name; amount 0; no categories; an income, unknown, other user's or archived category (`categoryIds`); weeks without `intervalWeeks` or `startWeek`; `intervalWeeks` 0 and 53; a Tuesday `startWeek`; month with `intervalWeeks`; PATCH with `intervalWeeks` but no `period`; empty PATCH; `date=9999-12-31` for a weeks budget (`date`) |
| `TestNamedBudgetNames`                    | Creating `groceries` beside `Groceries` gives 409; renaming a budget to its own name in different case gives 200; archiving frees the name; restoring onto a taken name gives 409                                                                                                                                                                                                       |
| `TestNamedBudgetArchivedCategoryStays`    | After archiving its category, the budget still counts it; PATCH with a new name and the same `categoryIds` gives 200                                                                                                                                                                                                                                                                    |
| `TestNamedBudgetUpdate`                   | Categories are replaced as a whole; weeks → month drops `intervalWeeks` and `startWeek`; a new amount applies to a past period                                                                                                                                                                                                                                                          |
| `TestNamedBudgetArchiveAndDelete`         | Archived budgets are hidden unless `includeArchived=true`; DELETE gives 204, then GET 404, and the transactions remain                                                                                                                                                                                                                                                                  |
| `TestNamedBudgetIsolation`                | User B gets 404 on GET, PATCH and DELETE of A's budget, and an empty list                                                                                                                                                                                                                                                                                                               |
| `TestNamedBudgetLeavesMonthlyBudgetAlone` | `/budgets/2026-12`, `/summary/month/2026-12` and `/dashboard` return identical bodies before and after creating a named budget                                                                                                                                                                                                                                                          |

- [ ] **Step 2:** Run `cd server && go test ./internal/app/ -run TestNamedBudget`. Expected: FAIL with 404s. Commit `test: named budgets API`.
- [ ] **Step 3: Write the migration**, following the design's Data section. Name the partial unique index `named_budgets_active_name_key`. Checks: `amount_cents > 0`; `interval_weeks BETWEEN 1 AND 52`; `EXTRACT(ISODOW FROM start_week) = 1`; both weeks columns are non-null exactly when `period = 'weeks'`. The Down section drops both tables.
- [ ] **Step 4: Write the queries and the OpenAPI contract**, then run `make gen`. Queries: list, get, lock (`FOR UPDATE`), create, update, delete; list and replace categories; and `NamedBudgetSpent :one`, which sums `expense` amounts for one budget between two dates.
- [ ] **Step 5: Implement the service and handlers.**
  - List and Get run in one `REPEATABLE READ, READ ONLY` transaction, with one spent query per budget.
  - Update locks the budget row first and rejects an archived category only if the budget doesn't already hold it.
  - Map a violation of `named_budgets_active_name_key` to `ConflictError{"A budget with that name already exists."}`.
  - Map `ErrPeriodOutOfRange` to a `ValidationError` on `date`.
- [ ] **Step 6:** Run at the same time: `cd server && go test ./...`, `cd server && golangci-lint run ./...`, and `pnpm exec redocly lint api/openapi.yaml`. Expected: all pass. Commit `feat: named budgets API`.

### Task 3: Demo data

**Files:**

- Modify: `server/internal/domain/demo/demo.go`, `server/internal/service/demo.go`
- Test: `server/internal/domain/demo/demo_test.go`, `server/internal/service/demo_test.go`

**Interfaces:** Produces `demo.NamedBudget{Name string; AmountCents int64; Period string; IntervalWeeks int; StartWeek time.Time; Categories []string}` and `Dataset.NamedBudgets`.

- [ ] **Step 1: Write the failing tests.**
  - Domain: the dataset has `Groceries` (15000, weeks, interval 2, Food, `StartWeek` = the Monday on or before `firstMonth`) and `Hobbies` (150000, year, TCGs and Trips).
  - Service: after two resets the demo user has exactly 2 named budgets, and a visitor-made one is gone.
- [ ] **Step 2:** Run `cd server && go test ./internal/domain/demo/ ./internal/service/`. Expected: FAIL. Commit `test: named budgets in the demo data`.
- [ ] **Step 3:** Implement. Don't draw from `rng`, so existing demo data stays identical. In `clearDemoData`, delete `named_budgets` before `categories`.
- [ ] **Step 4:** Run the same command. Expected: PASS. Commit `feat: named budgets in the demo data`.

### Task 4: Shared hooks, schema and labels

**Files:**

- Create: `packages/shared/src/hooks/namedBudgets.ts`
- Modify: `packages/shared/src/hooks/keys.ts`, `schemas.ts`, `periods.ts`, `index.ts` (all under `packages/shared/src/`)
- Test: `packages/shared/src/hooks/named-budgets.test.tsx`, `schemas.test.ts`, `periods.test.ts`

**Interfaces:** Produces:

```ts
keys.namedBudgets // ['namedBudgets'], also refreshed by invalidateMoney
useNamedBudgets(opts?: { includeArchived?: boolean }) // data: NamedBudget[]
useNamedBudget(id: string, date: string | undefined) // off without a date; keeps previous data while paging
useCreateNamedBudget(); useUpdateNamedBudget(); useDeleteNamedBudget() // refresh keys.namedBudgets only
mondayOf(date: string): string
budgetPeriodLabel(period: 'weeks' | 'month' | 'year', from: string, to: string): string
budgetRepeatLabel(period: 'weeks' | 'month' | 'year', intervalWeeks?: number): string
namedBudgetFormSchema // input: { name, amount, categoryIds: string[], period, intervalWeeks: string, startDate: string }
// output: { name, amountCents, categoryIds, period } plus { intervalWeeks: number, startWeek } for weeks only
```

- [ ] **Step 1: Write the failing tests.**
  - `mondayOf('2027-01-03')` is `2026-12-28`; `mondayOf('2026-12-28')` is `2026-12-28`.
  - `budgetPeriodLabel`: weeks 2026-12-21 to 2027-01-03 → `21 Dec 2026 – 3 Jan 2027`; month → `December 2026`; year → `2026`.
  - `budgetRepeatLabel`: `Every week`, `Every 2 weeks`, `Monthly`, `Yearly`.
  - Schema: weeks with `startDate: '2026-12-30'` outputs `startWeek: '2026-12-28'`; month ignores leftover weeks fields, even invalid ones; errors are `Choose at least one category`, `Enter a whole number from 1 to 52` and `Enter a valid date`.
  - Hooks: the list passes `includeArchived`; `useNamedBudget` sends `date`; deleting a transaction refetches a mounted `useNamedBudgets`.
- [ ] **Step 2:** Run `pnpm --filter @kakeibo/shared test`. Expected: FAIL. Commit `test: shared named budget hooks and form`.
- [ ] **Step 3:** Implement. Extract the date-range text already in `periodLabel`'s `week` case and reuse it.
- [ ] **Step 4:** Run `pnpm --filter @kakeibo/shared test` and `pnpm turbo typecheck` at the same time. Expected: PASS. Commit `feat: shared named budget hooks and form`.

### Task 5: Budgets page

**Files:**

- Create: `NamedBudgetCard.tsx`, `NamedBudgetDialog.tsx`, `NamedBudgets.tsx`, `namedBudgetFixtures.ts` in `apps/web/src/features/budgets/`
- Modify: `apps/web/src/features/budgets/BudgetsPage.tsx`, `apps/web/api-paths.ts`, `install/Caddyfile`
- Test: `apps/web/src/features/budgets/NamedBudgets.test.tsx`, `apps/web/src/apiPaths.test.ts`

**Interfaces:** Consumes everything Task 4 produces, plus `Meter`, `ConfirmDialog`, `EmptyState`, `Field` and `FormActions`. `NamedBudgets` takes `{ creating: boolean; onCreatingChange: (open: boolean) => void }`.

- [ ] **Step 1: Write the failing tests** with MSW, following `GoalsPage.test.tsx`:
  - A card (`article` named after the budget) shows the repeat label, category names, period label, spent, amount, percent, the amount left or `over by`, and a status-coloured meter.
  - `Previous period of Groceries` requests `date` = the day before `from`; `Next period of Groceries` requests the day after `to`.
  - Saving a new period while viewing an old one returns the card to the current period.
  - Creating a 2-week budget posts the exact body, with `startWeek` a Monday. Choosing Monthly hides the weeks fields and omits them.
  - The form shows a 409 message and stays open.
  - Editing a budget with an archived category shows it checked and labelled `(archived)`, and saving sends it. Other archived categories aren't offered.
  - Archive, `Show archived`, restore, and delete after confirming each call the API. Without budgets, the empty state reads `No named budgets yet`.
  - `/named-budgets` is in `apiPaths`, and every entry in `apiPaths` appears in `install/Caddyfile`.
- [ ] **Step 2:** Run `pnpm --filter @kakeibo/web exec vitest run src/features/budgets src/apiPaths.test.ts`. Expected: new tests FAIL, `BudgetPanel` tests PASS. Commit `test: named budgets on the Budgets page`.
- [ ] **Step 3: Implement.**
  - The page header action becomes `New budget`. The month switcher moves to an `Overall` heading above the unchanged `BudgetPanel`, and a `Named budgets` section follows. Don't label a section `Monthly budget`: the E2E finds the input by that label.
  - The card keeps the viewed date in state, and uses the list's data when it is unset. It resets when `period`, `intervalWeeks` or `startWeek` changes.
  - Categories are a `fieldset` of checkboxes. New budgets default to Monthly; the start date defaults to today.
  - Delete confirmation: title `Delete budget?`, text `Only the budget is removed. Your transactions stay.`
- [ ] **Step 4:** Run at the same time: `pnpm --filter @kakeibo/web test`, `pnpm turbo lint typecheck`. Expected: PASS. Commit `feat: named budgets on the Budgets page`.

### Task 6: End-to-end check

**Files:** Modify `apps/web/e2e/money-flow.spec.ts`

- [ ] **Step 1:** Append to the end of the existing test, so earlier totals aren't affected: create `Groceries` (100, monthly, Food) and expect its card to show `42,50 €` spent; add a 10,00 Food expense dated today; expect 52,50 € on the card and `aria-valuenow` 53.
- [ ] **Step 2:** Run `make e2e` (or `pnpm --filter @kakeibo/web e2e`). Expected: PASS. Commit `test: named budgets end to end`.
- [ ] **Step 3:** Open the Budgets page in a browser against the demo database, never the owner's real one. Check 1280 px and 390 px, light and dark, keyboard only, and the console. Fix what's wrong, with a test for each behaviour bug.

### Task 7: Close the phase

**Files:** Create `docs/adr/0016-named-budgets.md`; modify `docs/KakeiboSPEC.md`

- [ ] **Step 1:** Write the ADR: why named budgets sit beside the monthly one, the period maths, one amount for all periods, and what was rejected.
- [ ] **Step 2:** Run at the same time: `cd server && go test ./...`, `pnpm turbo lint typecheck test build`, and the Go and API lint from Task 2. Then run `make test-install` alone, because it builds containers. Expected: all green, and `make gen` leaves no diff.
- [ ] **Step 3:** Run `graphify update .`, fill in the Session log, tick the boxes, set Phase 16 to Done and commit `chore(spec): complete phase 16`. Print a short handover summary.

The owner's real database gets the new tables the next time they run `make migrate`, which backs it up first. This plan doesn't run it.
