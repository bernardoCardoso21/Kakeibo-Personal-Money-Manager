# ADR-0016: Named budgets

- Status: Accepted
- Date: 2026-12-28

## Context

Until Phase 16 there was one unnamed budget per month, with week and day amounts derived from it (ADR-0006). It drives safe-to-spend, the dashboard and the reports. The owner wants several budgets, each with a name and its own period: weeks, a month or a year.

## Decision

### Next to the monthly budget

- Named budgets have their own tables (`named_budgets`, `named_budget_categories`), service and `/named-budgets` endpoints. The monthly budget and everything built on it stay as they were.
- `/budgets/{month}` was already taken, so the new path is separate.

### What counts

- A budget covers one or more expense categories, and matching expenses count automatically, including ones from before the budget existed.
- A category can be in several budgets. Its expenses then count in each, so named budgets don't add up to a total.
- An archived category stays in the budgets that already use it and still counts. It can't be added to others.

### Periods

- `month` and `year` are calendar periods. `weeks` repeats every 1 to 52 weeks from a start week, always a Monday.
- Period bounds are computed from the date asked for, not stored. Week periods use floor division from the start week, so they also extend before it and past expenses can be paged through.
- The API returns `from` and `to`. Clients ask for the day before or after them to change period, so period maths stays on the server.
- The database checks the interval, the Monday and which fields go with which period, because the period maths assumes valid input.

### One amount per budget

- Changing an amount applies to every period, past ones included. There is no history, no rollover, and extra income doesn't raise a named budget.

### Reading and writing

- A list or a single budget is read in one repeatable-read snapshot, with one spent query per budget. A budget and its categories are written in one transaction.

## Alternatives considered

- **One merged model**, with the monthly budget as a named budget over all categories. It has one concept instead of two, but needs a data migration and a rework of inheritance, extra income, safe-to-spend, reports and mobile, with no visible gain.
- **A limit on each category.** A budget here can cover several categories.
- **Choosing a budget on each expense.** More precise, but it adds a step to every expense and leaves past ones to be assigned by hand.

## Consequences

- The code has two kinds of budget. The monthly one answers "what can I still spend?"; named ones track a purpose.
- Lowering an amount can turn a past period red.
- Mobile doesn't show named budgets yet.
- Backlog item B2 (per-category monthly budgets) is covered, except for push notifications (B3).
