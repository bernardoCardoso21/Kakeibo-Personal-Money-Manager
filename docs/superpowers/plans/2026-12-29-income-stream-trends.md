# Income Stream Trends (Phase 18) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** see each income category per month and whether it is growing.

**Architecture:** one new read endpoint, `GET /summary/income-trend`, backed by one SQL query and a pure `domain/trend` package. The web shows it as a stacked bar chart and a table under the Month view of Reports. No migration.

**Tech Stack:** Go, sqlc, oapi-codegen, React, TanStack Query, Recharts (all already in use; no new dependency).

**Spec:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md`, section "Phase 18" (approved).

## Context

The comparison with MyCFO showed that Kakeibo has no view of how each income stream develops. Reports only shows total income for one period. Phase 18 closes that gap. The branch `phase-18-income-trends` exists (stacked on phase 17) and the phase is already committed as In progress.

What the page will show, below the daily spending card:

```
Income by stream                          Jan – Dec 2026
■ Salary  ■ Cardmarket sales  ■ Metafy
[ stacked bar per month, 12 bars ]

Stream              Total      Monthly average   Last 3 months vs the 3 before
■ Salary            22.200 €   1.850 €           0% steady
■ Cardmarket sales     640 €      55 €           +18% growing
■ Metafy               210 €      19 €           −30% shrinking
> Show months as table
```

## Global Constraints

- `months` is 3 to 24, default 12. `end` is `YYYY-MM`, default the current month in `APP_TIMEZONE`.
- One stream per income category with income in the window, archived ones included. Months without income are 0.
- **Change** = average of the last 3 complete months in the window against the 3 before them, in percent. The current month and later ones are never complete. Absent when the earlier average is 0 or the window has fewer than 6 complete months.
- **Monthly average** = total of the window's complete months ÷ their number, rounded half up to the cent. Absent with no complete month. **(owner, 2026-12-29)**
- **Colours (owner, 2026-12-29):** 8 new chart tokens from the ADR-0010 reference palette, not the category colours. In fixed order:
  - light `#257de0 #f47230 #00b894 #f2a600 #ee7fac #008a17 #6a4ce2 #ec4647`
  - dark `#338ced #e76624 #00a888 #d28e05 #e24d8b #0aac23 #9887ef #eb6263`
  - Already validated on this app's cards (`#ffffff`, `#131d1d`): no failures. Four light colours are under 3:1 contrast, so the names and the table must stay visible.
- With more than 8 streams, the chart shows the 8 largest and a grey "Other streams". The table always lists all.
- Changes use a sign and words, never colour alone.
- Money is int64 cents. Every query is scoped by `user_id`. `domain/` imports no http, store or framework.
- Never edit generated code; run `make gen` (on Git Bash, `MSYS_NO_PATHCONV=1` for the sqlc step).
- Two commits per unit: `test:` then `feat:`. Run `graphify update .` after code changes.
- Web only. Mobile is deferred.

**Known limit, by design:** months before the user's first income count as 0, so averages read low in the first year.

## Review Focus

1. A report on a future month: only months before the current one are complete. (Tasks 1 and 2)
2. Around midnight at a month end, the current month follows Lisbon, not UTC. (Task 2)
3. More than 8 streams, or a 100-character category name at 390 px: the page must not scroll sideways. (Tasks 4 and 5)
4. The trend request fails while the summary works: the rest of the report stays, with an error in this card only. (Task 4)
5. A window starting before year 1, or huge sums: 400 and 500 respectively, never a wrapped number. (Task 2)

## Files

| File                                                                                              | Change                                                       |
| ------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ |
| `server/internal/domain/trend/trend.go`, `trend_test.go`                                          | new, pure maths                                              |
| `api/openapi.yaml`                                                                                | path and schemas                                             |
| `server/internal/store/queries/budgets.sql`                                                       | new query                                                    |
| `server/internal/service/income_trend.go`                                                         | new, method on `Summaries`                                   |
| `server/internal/http/budgets.go`                                                                 | handler and mapping                                          |
| `server/internal/app/income_trend_test.go`                                                        | new API tests; path added to `perf_test.go`                  |
| `packages/shared/src/hooks/budgets.ts`, `income-trend.test.tsx`                                   | hook and its test                                            |
| `apps/web/src/index.css`                                                                          | `--chart-1` to `--chart-8`, light and dark                   |
| `apps/web/src/features/reports/IncomeTrend.tsx`, `IncomeTrendChart.tsx`, `incomeTrend.ts` + tests | card, lazy chart, pure helpers                               |
| `apps/web/src/features/reports/ReportsPage.tsx` + test                                            | renders the card in the Month view                           |
| `apps/web/e2e/money-flow.spec.ts`                                                                 | one step                                                     |
| `docs/` and `README.md`                                                                           | spec §4.9, §5.4, phase block, §8, §9; ADR-0018; feature line |

---

### Task 1: Trend maths

**Interfaces — produces** (`package trend`):

```go
type Stats struct {
	AverageCents  *int64   // nil with no complete month
	ChangePercent *float64 // nil when there is nothing to compare
}

// Window returns the n months ending at end, oldest first.
func Window(end budget.Month, n int) []budget.Month

// Compute reads cents[i] as the income of months[i]; months are consecutive, oldest first.
func Compute(months []budget.Month, cents []int64, current budget.Month) Stats
```

- [ ] **Step 1: Failing table tests** in `trend_test.go`:
  - `TestWindow`: end 2026-02, n 3 gives 2025-12, 2026-01, 2026-02.
  - `TestCompute`, with current month 2026-12:

| Case                  | Window and cents                            | Average   | Change |
| --------------------- | ------------------------------------------- | --------- | ------ |
| current month ignored | Jun–Dec: 100,100,100,150,150,150,999        | 125       | +50    |
| shrinking             | Jun–Nov: 200,200,200,100,100,100            | 150       | −50    |
| missing months are 0  | Jun–Nov: 300,0,0,0,0,600                    | 150       | +100   |
| income stopped        | Jun–Nov: 100,100,100,0,0,0                  | 50        | −100   |
| new stream            | Jun–Nov: 0,0,0,10,10,10                     | 5         | nil    |
| 5 complete months     | Jul–Dec: 1,1,1,1,1,1                        | 1         | nil    |
| past window           | 2025-01 to 2025-06: 100,100,100,200,200,200 | 150       | +100   |
| ends in the future    | 2026-07 to 2027-06, 100 each                | 100       | nil    |
| wholly in the future  | 2027-01 to 2027-03                          | nil       | nil    |
| rounds half up        | Sep–Nov: 1,0,0 → 0; Sep–Nov: 1,1,0 → 1      | as listed | nil    |
| large                 | Jun–Nov: 10^18 each                         | 10^18     | 0      |

- [ ] **Step 2:** `cd server && go test ./internal/domain/trend/` fails to build. Commit `test: income trend maths`.
- [ ] **Step 3:** Implement `trend.go`. The large case overflows a plain sum of all months' cents at 24 months, so accumulate quotients and remainders (`avg += c / n; rem += c % n`), then add `rem / n` rounded half up. A sum of 3 months fits.
- [ ] **Step 4:** Tests pass. Commit `feat: income trend maths`.

### Task 2: Endpoint

**Contract** (tag Summaries, `operationId: getIncomeTrend`):

- Query: `end` (string, the same pattern as the `Month` parameter), `months` (integer, 3 to 24, default 12).
- `IncomeTrend { start, end, months: string[], streams: IncomeStream[] }`, all required. `start`, `end` and `months` are `YYYY-MM`.
- `IncomeStream { categoryId, name, color, icon, total, byMonth: Money[], average?, changePercent? }`. `byMonth` lines up with `months`. `average` and `changePercent` are left out when absent, as `inheritedFrom` is in `MonthBudget`.
- `streams` are in the user's category order (`sort_order`, name, id), which keeps chart colours steady.
- Responses 200, 400, 401.

**Interfaces — produces:**

```go
type IncomeStream struct {
	ID                uuid.UUID
	Name, Color, Icon string
	TotalCents        int64
	ByMonth           []int64
	Stats             trend.Stats
}
type IncomeTrend struct {
	Months  []budget.Month
	Streams []IncomeStream
}
func (s *Summaries) IncomeTrend(ctx context.Context, userID uuid.UUID, end *budget.Month, months int) (IncomeTrend, error)
```

SQL `IncomeByCategoryMonth :many` in `budgets.sql`: like `ExpenseByCategory`, with `type = 'income'`, grouped by category and `date_trunc('month', t.date)::date`, ordered by `c.sort_order, c.name, c.id, month`.

- [ ] **Step 1:** Edit `openapi.yaml` and `budgets.sql`, run `make gen`, and add a handler stub returning an error so the server builds.
- [ ] **Step 2: Failing tests** in `income_trend_test.go`, using `newBudEnv`, `createCategory` and `txIncomeBody`, clock at 2026-12-14:
  - `TestIncomeTrendDefaults`: no parameters gives 12 months, 2026-01 to 2026-12.
  - `TestIncomeTrendStreams`: two categories over several months; exact `byMonth` with zeros, total, average and change. Expenses, transfers and adjustments don't count; regular and extra income both do.
  - `TestIncomeTrendWindowEdges`: income on the first and last day of the window counts; the day before and the day after don't.
  - `TestIncomeTrendArchivedCategory`: an archived category with income is included; one without income is not.
  - `TestIncomeTrendEmpty`: `streams` is `[]`, not null.
  - `TestIncomeTrendOmitsMissingFigures`: with `months=3`, the JSON has no `changePercent` key; for a wholly future window, no `average` key either.
  - `TestIncomeTrendLisbonMonth`: at 2026-06-30 23:30 UTC with Europe/Lisbon, the default end is 2026-07.
  - `TestIncomeTrendInvalid`: `months` 2, 25 and `abc`; `end` 2026-13, `abc` and 0001-05 → 400.
  - `TestIncomeTrendTooLarge`: 5×10^18 cents inserted in each of two months → 500.
  - `TestIncomeTrendIsolationAndAuth`: user B gets no streams; no token → 401.
- [ ] **Step 3:** They fail on the stub. Commit contract, generated code, stub and tests: `test: income trend endpoint`.
- [ ] **Step 4:** Implement the service and handler. Reuse `s.today()`, `pgDate`, `addBounded`, `errTotalsTooLarge`, `parseMonth` and `eurMoney`. Refuse a single month over the bound too. Validation errors use fields `end` and `months`.
- [ ] **Step 5:** Add `/summary/income-trend?months=24` to `perf_test.go`; run it with `KAKEIBO_PERF=1` (p95 under 150 ms). Run `go test ./...`. Commit `feat: income trend endpoint`.

### Task 3: Shared hook

**Produces:** `useIncomeTrend(end: string)`, query key `[...keys.summary, 'income-trend', end]`, so `invalidateMoney` and category edits already refresh it. The server default of 12 months is used.

- [ ] **Step 1: Failing tests** in `income-trend.test.tsx` (pattern: `named-budgets.test.tsx`): it requests `end=2026-12` and returns the body; it refetches after `useDeleteTransaction` succeeds. Commit `test: income trend hook`.
- [ ] **Step 2:** Implement in `hooks/budgets.ts`. Commit `feat: income trend hook`.

### Task 4: Reports section

**Interfaces** (`incomeTrend.ts`):

```ts
export function changeLabel(percent: number | undefined): string;
export interface ChartSeries {
  key: string;
  name: string;
  color: string;
  cents: number[];
}
export function chartSeries(streams: Schemas["IncomeStream"][]): ChartSeries[];
```

- [ ] **Step 1: Failing helper tests** in `incomeTrend.test.ts`:
  - `changeLabel`: 18.4 → `+18% growing`; −30 → `−30% shrinking`; 0, 0.4 and −0.4 → `0% steady`; undefined → `Not enough history`; 1234567 → grouped digits.
  - `chartSeries`: keeps the API order and gives `var(--chart-1)` onwards; 8 streams have no "Other streams"; 10 streams give the 8 largest in API order plus "Other streams" in `var(--muted-foreground)` holding the sum of the rest per month.
- [ ] **Step 2: Failing component tests** in `IncomeTrend.test.tsx`:
  - The table "Income by stream" lists streams by total, largest first, with total, average and change text; a missing average shows `—`.
  - "Show months as table" has one row per month with each stream's amount.
  - With no streams: "No income in these 12 months." and no chart.
  - Loading text; on failure, an error with a "Try again" button that refetches.
- [ ] **Step 3: Failing page tests** in `ReportsPage.test.tsx`: the Month view requests the month shown and asks again on Previous; Week and Day neither show nor request it; when it fails, `total-income` is still shown. Add the endpoint to `serve()`. Commit `test: income trend on the reports page`.
- [ ] **Step 4: Implement.**
  - Tokens in `index.css`, light and dark.
  - `IncomeTrendChart.tsx`: Recharts stacked `Bar`s, lazy-loaded like `DailyChart`, same grid, axis and tooltip style, `isAnimationActive={false}`, a 2 px card-coloured gap between segments and a rounded top only on the topmost segment. The chart is `aria-hidden`, with a legend list. The tooltip shows month and year, the month's total and each non-zero stream.
  - `IncomeTrend.tsx`: the card, table and details, with coloured dots beside names. Text stays in text colours. Long names truncate with a `title`; the months table scrolls inside its own focusable, labelled region.
  - `ReportsPage.tsx`: render `<IncomeTrend end={current.key} />` for the Month view, outside the summary's loading and error branch.
  - Reuse `RetryError` from `features/imports/RetryError.tsx` as it is.
- [ ] **Step 5:** Web tests, lint and `tsc` pass. Commit `feat: income trend on the reports page`.

### Task 5: E2E and browser review

- [ ] **Step 1:** In `money-flow.spec.ts`, while the three imported transactions are still there (before the undo), open Reports and check that "Income by stream" has a row "Other income" with 1.500,00 € and "Not enough history". Return to Transactions so the flow continues. Run `make e2e`. Commit `test: income trend in the E2E flow`.
- [ ] **Step 2:** Run the app with `DEMO_MODE=true` (its own database, never the real one) and look at Reports in the browser: 1280 and 390 px, light and dark, keyboard, console, a past month and a future month. Check the numbers against the API. Then try 10 streams and a 100-character category name. Fix what is found, each with a regression test where testable.

### Task 6: Docs and close

- [ ] **Step 1:** Copy this plan to `docs/superpowers/plans/2026-12-29-income-stream-trends.md`. (Done first, before Task 1, as `docs: phase 18 plan`, with the tasks and acceptance criteria below added to the phase block, and the two owner answers added to §8.)
- [ ] **Step 2:** Spec §4.9 with the rules above, §5.4 with the endpoint, ADR-0018 (average rule, chart colours apart from category colours, grouping past 8), and one README feature line.
- [ ] **Step 3:** `make test lint`, `make gen` with no drift, web build, `make e2e`.
- [ ] **Step 4:** One final reviewer over the whole branch (spec §0.1 asks for one in this phase). Fix real findings tests-first; log the rest in §9.
- [ ] **Step 5:** Tick tasks, fill the session log, set Done, commit `chore(spec): complete phase 18`, print a handover. No push, no pull request, and phase 19 is not started.

**Acceptance criteria for the spec**

- The Month view shows each income stream for the 12 months ending at the month shown, with total, monthly average and change.
- The unfinished month never affects the average or the change.
- Archived categories with income appear; another user's income never does.
- Every figure in the chart can also be read as text.

## Verification

`make test lint`, `make gen` (no drift), `pnpm --filter @kakeibo/web build` and `make e2e` all pass, plus the browser review in Task 5.

## Execution

In this session, task by task, with one fresh reviewer at the end. The tasks are few and each builds on the previous one, and the endpoint only reads data.
