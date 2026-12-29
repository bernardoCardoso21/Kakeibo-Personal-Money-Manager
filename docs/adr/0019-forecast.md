# ADR-0019: Forecast

- Status: Accepted
- Date: 2026-12-29

## Context

Kakeibo showed the past and the current month, but nothing ahead. Phase 19 adds a view of the coming months. An estimate must never look like a fact.

## Decision

### Committed and projected stay apart

- `GET /forecast` returns the rest of the current month and 1 to 12 months after it. Each month has separate committed and projected amounts, and two closing balances: committed only, and with the projection.
- Committed means unposted occurrences of active recurring rules, and income and expenses already entered with a future date.
- Projected means the average monthly income and expense of the last 3 complete months, entered outside a rule.
- The page labels projected figures in words, and also sets them apart with a dashed line and italics.

### Nothing counts twice

- The opening balance leaves out future-dated entries, which the stored net worth already includes.
- Transactions posted by a rule are left out of the averages. They are recognised by `occurrence_date`, which survives deleting the rule.
- Each month's projection is reduced by what is already entered for that month outside a rule, down to 0.

### When the average starts

- The month of the first income or expense entered outside a rule counts only when that entry is dated the 1st. Otherwise a part month would pull the average down.
- Rule history doesn't start the average. A rule with a past start date can post a year at once, which would read as months without spending.
- With no complete month there is no projection, and the page says why.

### Rules that can't post don't count

- Paused rules, and rules whose source or category is archived, are left out, as the scheduler leaves them.
- An occurrence that is due but not posted yet counts in the current month.
- Future entries on an archived source are left out, because net worth leaves that source out.

### Computed on request

- The maths is in the pure package `domain/forecast`. Nothing is stored, and every query reads one snapshot.
- Balances past 10^18 cents fail with an error instead of wrapping.

## Alternatives considered

- **Recurring items only.** Exact, but too optimistic without daily spending.
- **Recurring items plus the full budget.** Cautious, but says nothing about variable income.
- **Counting the first part month.** A projection appears sooner, but reads low.

## Consequences

- A bill typed by hand and since turned into a rule counts in both until 3 months pass. The page says so.
- Late in a month the current month's projection still holds the whole unspent average, so it can overstate the last days.
- Transfers and adjustments dated in the future don't move the forecast.
- Mobile doesn't show the forecast yet.
