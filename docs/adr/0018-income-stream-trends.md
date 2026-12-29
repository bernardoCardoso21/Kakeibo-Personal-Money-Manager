# ADR-0018: Income stream trends

- Status: Accepted
- Date: 2026-12-29

## Context

Reports showed total income for one period, with no view of how each source of income develops. Phase 18 adds that to the Month view.

## Decision

### One endpoint, computed on the server

- `GET /summary/income-trend` returns 3 to 24 months (12 by default) ending at a given month, with one stream per income category that has income in the window. Archived categories are included.
- One query groups income by category and month. The figures come from the pure package `domain/trend`.
- Nothing is stored, so edits, imports and undone imports show at once.

### Only finished months count

- The monthly average and the change leave out the current month and later ones. Otherwise every month would start with a drop.
- The change compares the last 3 finished months with the 3 before them. It is absent, not 0, with fewer than 6 finished months or no earlier income.
- A month without income counts as 0. Averages therefore read low, and changes high, until there is a full window of history. The page says so.

### Chart colours are not category colours

- The chart uses eight new tokens, `--chart-1` to `--chart-8`, from the reference palette of ADR-0010, with separate values for light and dark. Neighbouring colours were checked for colour blindness on both card colours.
- Category colours are the user's choice and can be nearly the same, which a stacked bar can't survive.
- Colours follow the order of the category list, not the amounts. A stream keeps its colour while the same streams have income in the window; it can change when another stream enters or leaves.
- Past eight streams, the chart groups the smallest as "Other streams". The tables list every stream.

### Reading without the chart

- The chart is hidden from screen readers. Two tables hold every stream's figures and each month's total, and changes are written with a sign and a word.

## Alternatives considered

- **Twelve calls to `/summary/month`.** No new endpoint, but that response has no income categories, and it is slow.
- **A separate page.** Too much for one chart and one table.
- **Averaging every month shown.** Always equal to total ÷ months, but it reads low early in a month.

## Consequences

- The section loads apart from the rest of the report, so a failure there leaves the report usable.
- Mobile doesn't show trends yet.
