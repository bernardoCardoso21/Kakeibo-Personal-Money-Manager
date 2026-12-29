# Tax Set-aside (Phase 20) Implementation Plan

**Goal:** know how much income to keep for tax, and have free money reflect it.

**Spec:** `docs/superpowers/specs/2026-12-29-import-trends-forecast-tax-design.md`, section "Phase 20" (approved).

## Context

Free money counts all income as yours, although part of the Cardmarket and Metafy income is owed as tax. This phase gives income categories a tax rate, lets expense categories be marked as tax payments, and subtracts the resulting reserve from free money. One migration (00008), no new dependency, web only. The branch `phase-20-tax-set-aside` exists, stacked on phase 19, and the phase is already marked In progress.

```
Free money
3.120,00 €
800,00 € allocated to goals
412,50 € reserved for tax
v How the reserve is worked out
   Metafy            1.200,00 € × 25 %  since 1 Jan 2026    300,00 €
   Cardmarket sales  1.062,50 € × 20 %  since 1 Jan 2026    212,50 €
   Tax payments                                            -100,00 €
   An estimate from the rates you set, not tax advice.
```

## Rules

As approved:

- An income category can have a rate from 0.01% to 100% (basis points) and a "counts from" date. An expense category can be marked as tax payments, also with a date.
- `set_aside(category)` = income since its date × rate, rounded up to the cent.
- `tax_reserve` = max(0, Σ set-asides − Σ tax payments since their date).
- `free money` = net worth − allocated to goals − tax reserve. It may be negative.
- Safe-to-spend, budgets and the forecast don't change. Archived categories still count. A new rate applies to all income since the date.

My calls, open to correction:

- **Entries dated in the future count**, for both income and payments, because net worth already includes them.
- **Entries on an archived source count**, although net worth leaves that source out: the tax is still owed.
- **API shape:** the category carries one `tax` object instead of three loose fields. For income it is `{ rateBps, from }`, for expense `{ from }`. An update replaces it whole, and `null` clears it, so a rate can never be left without its date.
- `taxReserve` on the dashboard is absent when no category has a rate. The web then shows nothing new.
- The Goals page also shows the reserve, because it shows free money next to the allocated amount and they would no longer add up.
- Category rows get a badge ("Tax 25 %" or "Tax payments").
- Demo data gets a rate of 20% on Cardmarket sales and 25% on Metafy, from its first month.
- Totals past 10^18 cents fail with a 500 instead of wrapping, as in the summaries.

## Global constraints

- Money is int64 cents, rates are integer basis points; no floats. Every query is scoped by `user_id`. `domain/` imports no http, store or framework.
- Never edit generated code; run `make gen` (on Git Bash, `MSYS_NO_PATHCONV=1` for the sqlc step).
- Two commits per unit: `test:` then `feat:`. Run `graphify update .` after code changes.
- The real `kakeibo` database is never touched. You get the migration, with its automatic backup, the next time you run `make dev`.

## Tasks

### 1. Reserve maths: `server/internal/domain/tax/` (new)

```go
const MaxRateBps = 10_000

func SetAside(incomeCents int64, rateBps int) int64 // rounded up, no intermediate overflow

type Reserve struct{ SetAsideCents, PaymentsCents, ReserveCents int64 }
func Compute(setAsides []int64, paymentsCents int64) (Reserve, error) // ErrTooLarge past 10^18
```

Table tests: 0, 1 cent, exact and rounded-up amounts, 0.01% and 100%, 10^18 cents, payments equal to and above the set-aside, overflow.

### 2. Tax fields on categories

- `server/migrations/00008_tax_set_aside.sql`: `tax_rate_bps`, `tax_payments` (default false) and `tax_from`, with the three checks from the design. A migration test covers the checks.
- `api/openapi.yaml`: `tax` on `Category`, `CategoryCreate` and `CategoryUpdate` (nullable there).
- `server/internal/store/queries/categories.sql`: create and update write the three columns; update has a `set_tax` flag, like `set_deadline` in `goals.sql`.
- `server/internal/service/categories.go`: `CategoryFields` gains `SetTax` and `Tax`. Validation: rate 1 to 10000 and required on income, rejected on expense; year checked with `validYear`. An update reads the category's kind first (it can't change), 404 when missing.
- `server/internal/http/categories.go`: mapping only, reusing the `nullable` pattern from `UpdateGoal`.
- `server/internal/app/tax_test.go` (new): create, set, replace, clear and leave unchanged; each validation rule; system and archived categories; another user gets 404.

### 3. `GET /tax-reserve` and the dashboard

- `api/openapi.yaml`: new endpoint and `TaxReserve { reserve, setAside, payments, categories[] }`, where each category has `categoryId, name, color, rateBps, from, income, setAside`. `Dashboard` gains the optional `taxReserve`, and the `freeMoney` description changes.
- `server/internal/store/queries/tax.sql` (new): income per category with a rate since its date, and the total of tax payments since theirs.
- `server/internal/service/tax_reserve.go` (new): one loader used by both the endpoint and `Summaries.Dashboard`, each inside `inSnapshot`, so the two always agree.
- `server/internal/http/tax_reserve.go` (new): thin handler.
- Tests in `tax_test.go`:
  - reserve, breakdown and free money; per-category rounding; dates on, before and after the "counts from" date; future entries
  - paying tax leaves free money unchanged; overpaying stops at 0; free money below 0
  - archived category and archived source; transfers and adjustments ignored; user isolation and 401; totals too large
  - safe-to-spend, month budget and forecast unchanged by a rate; no `taxReserve` without one
- Existing dashboard and summary tests pass unchanged. `/tax-reserve` is added to `perf_test.go`.

### 4. Demo data

`Dataset` in `domain/demo` gains the two rates; `insertDemoData` in `service/demo.go` writes them. Tests in `demo_test.go` for both.

### 5. Shared package

- `packages/shared/src/hooks/taxReserve.ts`: `useTaxReserve({ enabled })`, with `keys.taxReserve` added to `invalidateMoney`, which category, transaction, import and rule changes already call.
- `packages/shared/src/schemas.ts`: `categoryFormSchema` gains the optional tax fields. The rate is parsed as text with the existing `parseAmountToCents` ("25,5" gives 2550), so no floats. Mobile, which doesn't send them, keeps working.
- `formatRate(bps)` next to `formatMoney`. Tests for all three.

### 6. Web

- `/tax-reserve` in `apps/web/api-paths.ts` and `install/Caddyfile`, with a test in `apiPaths.test.ts`.
- `CategoryDialog.tsx`: a "Set aside for tax" checkbox on income (then rate and date) or "Counts as tax payments" on expense (then date). The date starts at 1 January of the current year. Switching kind on a new category swaps the control. An edit sends `tax` only when it changed.
- `CategoriesPage.tsx`: the badge.
- `DashboardPage.tsx`: the reserve in the Free money tile, with a new `TaxBreakdown.tsx` in a `<details>` that loads when opened.
- `GoalsPage.tsx`: "Reserved for tax" in the summary line.
- Tests: set, edit, clear and validate in the dialog; kind switch; badges; tile with and without a reserve; breakdown loading, content, and error with retry; Goals line.

### 7. E2E and browser review

- `money-flow.spec.ts`: set a rate, add income, pay tax, and check the dashboard figures against the API.
- Look at the dashboard, dialog, Categories and Goals in Chromium with demo data, at 1280 and 390 px, light and dark, and with the keyboard.

### 8. Docs and close

- `docs/KakeiboSPEC.md`: new §4.11, free money in §4.2, columns in §4.1, endpoint in §5.4, the phase block, a §8 decision and §9 follow-ups. ADR-0020. README feature line. This plan goes to `docs/superpowers/plans/2026-12-29-tax-set-aside.md` in the first commit.
- One final reviewer (`spec-reviewer`) on the phase diff, as `finish-phase` and §0.1 ask. Fix what it finds, then mark the phase Done.

Follow-up to log: mobile shows free money and goals but not the reserve, so its Home figures won't add up once a rate is set.

## Acceptance criteria

- Setting a rate on an income category lowers free money by the reserve, and the dashboard shows how it was worked out.
- Paying tax from a marked category doesn't change free money, up to the amount reserved.
- Safe-to-spend, budgets, named budgets and the forecast are the same with and without rates.
- Without a rate, the dashboard and its API response look as before.
- Another user's data never counts, and every rate and date rule is enforced by the API and the database.
- The page says the reserve is an estimate, not tax advice.

## Verification

`make test lint`, `make gen` with no drift, the web build, `make e2e`, `KAKEIBO_PERF=1` for `/tax-reserve` and `/dashboard` (p95 under 150 ms), and the browser review above. Go tests use testcontainers, E2E uses `kakeibo_e2e`, and the review uses `kakeibo_demo`.

Nothing is pushed and no pull request is opened unless you ask.
