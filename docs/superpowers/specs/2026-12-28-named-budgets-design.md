# Named budgets: design

- Date: 2026-12-28
- Status: approved by the owner
- Spec phase: 16 (to be added to `docs/KakeiboSPEC.md`)

## Intent

Today there is one unnamed budget per month. The owner wants several budgets in the Budgets section, each with a name and its own period (weeks, month or year).

Items marked **(owner)** were decided by the owner. The rest are proposals they can change.

## Goals

- Create, edit, archive and delete any number of named budgets.
- **(owner)** A budget covers one or more expense categories. Matching expenses count automatically, including existing ones.
- **(owner)** A budget repeats: every N weeks from a chosen start week, every calendar month, or every calendar year.
- See spent, remaining, percent and status for the current period, and page through other periods.

## Non-goals

- No change to the monthly budget, safe-to-spend, income bar, dashboard or reports.
- No rollover of unspent money, one-off budgets or amount history.
- No linking of single expenses to a budget.
- No mobile screens; mobile work is deferred.
- No notifications.

## Anti-goals

- Adding an expense must not take any extra step.
- The numbers already shown for the monthly budget must not move.

## Approaches

1. **Named budgets next to the monthly one. Picked (owner).** New tables and endpoints; existing budget code is untouched. Low risk, but the code has two kinds of budget.
2. **One merged model.** The monthly budget becomes a named budget over all categories. One concept, but it needs a data migration and a rework of inheritance, extra income, safe-to-spend, reports and mobile, with no visible gain.
3. **A limit on each category.** Rejected: a budget can cover several categories.

## Rules (new spec section, §4.7)

- **Name:** trimmed, 1 to 100 characters. Unique among the user's active budgets, ignoring case.
- **Amount:** int64 cents, greater than 0. One amount per budget; changing it applies to past periods too.
- **Categories:** at least one, all of kind `expense` and owned by the user. A category can be in several budgets, and its expenses then count in each. An archived category can't be newly added, but one already in the budget stays and still counts.
- **Period:**
  - `weeks`: `interval_weeks` from 1 to 52, and `start_week`, a Monday. The form accepts any date and uses the Monday of its week. Period k covers `start_week + 7·N·k` to `start_week + 7·N·(k+1) − 1` days.
  - `month`: the calendar month. `year`: 1 January to 31 December. Neither has an interval or start week.
  - Periods also extend before `start_week` (k can be negative), so existing expenses can be paged through.
- **Spent:** the sum of `expense` transactions in the budget's categories dated within the period. Expenses dated later in the period count, as in ADR-0006. Transfers, adjustments and income never count.
- **Remaining:** `amount − spent`, which can be negative.
- **Percent and status:** the existing `Percent` and `StatusOf` (80% amber, 100% red).
- **Archive and delete:** archived budgets are hidden by default and can be restored; restoring fails with 409 if the name is now taken. Deleting removes only the budget, never transactions.
- **Current period:** the one containing today in `APP_TIMEZONE`.

## Data

Migration `00006_named_budgets.sql`:

- `named_budgets`: id, user_id, name, amount_cents, period (`weeks|month|year`), interval_weeks, start_week, archived_at, created_at, updated_at. `UNIQUE (user_id, id)`, and a partial unique index on `(user_id, lower(name))` for active rows. Checks: weeks fields are set exactly when the period is `weeks`, and `start_week` is a Monday.
- `named_budget_categories`: user_id, budget_id, category_id. Primary key `(budget_id, category_id)`; composite foreign keys on `(user_id, …)` so rows can't cross users; cascades when the budget is deleted.

The existing index on `transactions (user_id, category_id, date)` serves the spent query.

## API

| Endpoint                                    | Behaviour                                                                                          |
| ------------------------------------------- | -------------------------------------------------------------------------------------------------- |
| `GET /named-budgets?date=&includeArchived=` | Budgets with the period containing `date` (default today)                                          |
| `POST /named-budgets`                       | Create                                                                                             |
| `GET /named-budgets/{id}?date=`             | One budget, for the period containing `date`                                                       |
| `PATCH /named-budgets/{id}`                 | Edit or archive. Categories are replaced as a whole. A period change sends all its fields together |
| `DELETE /named-budgets/{id}`                | Delete                                                                                             |

- The response includes id, name, amount, categoryIds, period, intervalWeeks and startWeek (weeks only), `from`, `to`, spent, remaining, percent, status, archivedAt and timestamps.
- Clients page by asking for the day before `from` or the day after `to`. Period maths stays on the server.
- The path is `/named-budgets` because `/budgets/{month}` is taken. It needs adding to `apps/web/api-paths.ts` and the home install's Caddy routes.
- Errors: 400 for invalid fields or periods outside years 0001 to 9999, 404 for another user's or a missing budget, 409 for a duplicate name.
- Each read uses one repeatable-read snapshot. Writes to a budget and its categories share one transaction.

## Code

- `domain/budget`: a pure period type that resolves a date to `from` and `to`.
- `service`: a new `NamedBudgets` service, with thin handlers.
- `packages/shared`: hooks and a form schema. Named-budget queries refresh whenever `invalidateMoney` runs.
- Demo reset deletes named budgets before categories. The demo seed gains two examples.

## Web

```
Budgets                                        [+ New budget]
Overall · December 2026  (existing panel, unchanged)
--------------------------------------------------------------
Groceries      every 2 weeks · Food            [edit] [archive]
< 21 Dec - 3 Jan >     €112 of €150   ███████░░░  75%  ok
Hobbies        yearly · TCGs, Trips            [edit] [archive]
< 2026 >               €640 of €600   ██████████ 107%  over
```

- Each card pages its own period; the page's month switcher controls only the overall panel.
- The create and edit dialog has name, amount, category checkboxes and period. Choosing weeks reveals "every N weeks" and the start date, which defaults to this week.
- Archived budgets sit behind a "Show archived" toggle, with restore and delete. Deleting asks for confirmation.
- Empty, loading and error states follow the Goals page. It must work at 390 px, in dark mode and by keyboard.

## Testing

- **Domain (table tests):** N-week periods before, on and after the start week; across a year end, including 2026-W53; across daylight-saving changes; February and leap years.
- **API:** create, edit, archive, restore and delete; each validation rule; user isolation; spent across several categories; a category shared by two budgets; archived categories; period boundary days.
- **Regression:** existing monthly budget, summary and dashboard tests pass unchanged.
- **Web:** form validation, paging, status display, archive and delete.
- **E2E:** create a budget, add an expense in its category, see spent rise.

## Left to the builder

Component structure, SQL shape, exact wording and the demo examples.

## Process

Follows `CLAUDE.md`: Phase 16 added to the tracker, §4.3 and §4.1 updated with a pointer to §4.7, a decisions log entry, an ADR, tests first and generated code through `make gen`. Backlog item B2 (per-category monthly budgets) is covered by this feature, except for push notifications (B3).
