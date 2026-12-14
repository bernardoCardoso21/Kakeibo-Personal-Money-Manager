# ADR-0006: Budget maths, summaries and the dashboard

- Status: Accepted
- Date: 2026-12-14

## Context

Phase 4 adds the monthly budget, derived week and day budgets, period summaries, the income bar and the dashboard (FR-03, FR-04, FR-07, FR-08, FR-16, FR-17, FR-18, FR-23). §4.3 and FR-17 disagree on safe-to-spend. The spec also doesn't say what percent and status mean with no budget, or what a budget of 0 means for inheritance.

## Decision

### Pure domain packages

- `internal/domain/budget` holds:
  - the `Month` and ISO `Week` period types, limited to years 0001–9999 so every date fits `YYYY-MM-DD`
  - base-budget inheritance, `Effective`, `DailyBudgets`, `RangeBudget`, `WeeklyBudget`
  - `Percent`, `StatusOf`, `SafeToSpendToday`
- `internal/domain/incomebar` builds the bar from received, expected and spent.
- Amounts are `int64` cents. Calendar dates are `time.Time` at 00:00 UTC.

### Rounding and thresholds

- **Daily budget:** each day gets `effective ÷ days_in_month` by integer division. The last day also gets the remainder, so the days of a month sum exactly to its effective budget.
- **Week and day budgets:** the sum of the daily budgets they cover. Each day uses its own month's effective budget, including that month's extra income, so 2026-W53 uses December for four days and January for three. The summaries call `DailyBudgets` and `RangeBudget` directly, so the endpoints use the same formula the domain tests check.
- **Status:** compared in integers, so 80% and 100% are exact.
  - `spent ≥ 80% of budget` is tested as `spent ≥ budget − ⌊budget/5⌋`, which equals `⌈4·budget/5⌉`.
  - Nothing is multiplied, so this can't overflow. Only single amounts are bounded at 10^15 (ADR-0004); sums over a period are not.
- **Percent:** a float and only for display.

### Owner decisions

- **Safe-to-spend today:** `max(0, max(0, effective − spent on the month's other days) ÷ days left including today − spent today)`, with floor division.
  - This follows §4.3's structure rather than FR-17's, so today's allowance stays fixed for the whole day and goes down as you spend.
  - It never goes below 0.
  - "Other days" includes expenses already entered for later in the month. A bill entered ahead of time lowers the allowance now, not suddenly on its due date. This was added after code review, and §4.3's "up to yesterday" is widened to match.
- **No budget:** when the budget, or the income bar's capacity, is ≤ 0, `percent` is 0. `status` is `over` once anything is spent, else `ok`.
- **A budget of 0:** putting 0 is a real value (`baseSource=set`), and later months inherit it. There is no "clear" operation.

### Reading data

- Each response reads one `REPEATABLE READ, READ ONLY` transaction, so totals, budgets and the by-category breakdown come from one snapshot. `PUT /budgets` writes and reads back in one transaction.
- **Size bound:** a month's income, expense and extra-income totals are summed with a bound of 10^18 cents.
  - Past the bound the request fails with a 500 instead of returning wrapped `int64` figures.
  - Under the bound every sum or difference over a period (at most two months) fits in `int64`.
  - Single amounts are capped at 10^15, so reaching it takes at least 1,000 maximum-size transactions in one month.
- A period loads the daily totals of every whole month it touches. A month's effective budget depends on all of that month's extra income, not only the part inside the period.
- Every query filters on `user_id`. Transfers and adjustments are left out of income, expense and spent. Expenses on archived sources and categories still count.

### Time

- "Today" is the injected clock (`app.Options.Now`) converted to `APP_TIMEZONE`. The income bar always shows the current calendar month there, so no reset job is needed (§4.4).

### Seams for later phases

- **Expected income:** comes from the `service.ExpectedIncome` interface. It receives the dashboard's snapshot `*db.Queries`, so an occurrence posted during the request can't be counted as both received and expected. `NoExpectedIncome` returns 0 until Phase 5 provides the recurrence-based one, and tests inject a fake through `app.Options.ExpectedIncome`.
- **`upcomingRecurring`:** `[]` until Phase 5.
- **`allocatedToGoals`:** 0 until Phase 6.

## Consequences

- The budget maths is fully unit-tested without a database (100% coverage), and the endpoints are covered end to end.
- With 10k transactions, every summary, list and dashboard endpoint has a p95 of 6–31 ms (`KAKEIBO_PERF=1 go test -run TestListAndSummaryLatency ./internal/app/`), well under NFR-05's 150 ms. No cached totals or extra indexes are needed.
- An expense dated later in the current month counts everywhere: the month's spent, the income bar and safe-to-spend.
- A user who passes the 10^18 monthly bound gets 500s on that month's summaries, budget and dashboard until they delete transactions. Real use is far from that. The public demo (Phase 11) still needs a per-user cap on transaction count or volume (§9).
