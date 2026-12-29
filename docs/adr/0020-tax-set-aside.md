# ADR-0020: Tax set-aside

- Status: Accepted
- Date: 2026-12-29

## Context

Free money counted all income as the owner's, although part of the marketplace and coaching income is owed as tax. Phase 20 keeps that part apart. It is an estimate the owner controls, not a tax calculation.

## Decision

### Rates live on categories

- An income category can have a rate, stored as integer basis points (0.01% to 100%), and a "counts from" date. An expense category can be marked as tax payments, also with a date.
- In the API this is one `tax` object on the category. An update replaces it as a whole and `null` clears it, so a rate never exists without its date. The database checks the same rules.
- A new rate applies to all income since the date, as changing a named budget's amount does. To start a new year clean, move the dates.

### The reserve lowers free money only

- Each category's set-aside is its income since its date times the rate, rounded up to the cent. The reserve is their sum minus the tax payments since their dates, never below 0.
- Free money = net worth − allocated to goals − reserve. Paying tax lowers net worth and the reserve by the same amount, so free money doesn't move.
- Safe-to-spend, budgets, named budgets and the forecast don't change.

### What counts

- Entries dated in the future count, because net worth already includes them.
- Archived categories count, and so do entries on an archived source. Net worth leaves that source out, but the tax is still owed.

### Computed on request

- The maths is in the pure package `domain/tax`. Nothing is stored.
- `GET /tax-reserve` and `GET /dashboard` use the same loader, so they always agree.
- `taxReserve` is absent from the dashboard when no category has a rate, and the page then shows nothing new.
- Totals past 10^18 cents fail with an error instead of wrapping.

## Alternatives considered

- **One percentage for all taxable income.** Simpler, but too coarse for streams taxed differently.
- **A savings goal filled by hand.** Needs no code, but is easy to forget.
- **Three separate fields in the API.** Each update would have to merge them and could leave a rate without a date.

## Consequences

- Archiving a source that holds taxed income lowers free money by more than its balance.
- Tax paid beyond the set-aside lowers free money, because the reserve stops at 0.
- The mobile app shows goals and free money but not the reserve, so its figures don't add up once a rate is set.
