# ADR-0008: Savings goals as virtual envelopes

- Status: Accepted
- Date: 2026-12-14

## Context

Phase 6 adds savings goals (FR-05, FR-24). Contributions earmark money without moving it between sources. The spec doesn't say how many months `requiredPerMonth` divides by, whether archived goals still earmark money, or whether a contribution may exceed free money.

## Decision

- **Progress:** `percent = saved ÷ target × 100`, not capped at 100. `remaining = max(0, target − saved)`. The maths lives in `internal/domain/goal`.
- **`requiredPerMonth`** (owner decision): `ceil(remaining ÷ months)`, where months are the calendar months from today's month through the deadline's month, inclusive of both, with a minimum of 1. A deadline in the past or in the current month returns the full remaining amount. It is absent when there is no deadline.
- **Withdrawal guard:** a goal's saved total can never go below 0. Adding or deleting a contribution runs inside a transaction that locks the goal row (`FOR UPDATE`), so concurrent withdrawals can't both pass the check. Deleting a positive contribution is a withdrawal for this purpose; deleting a withdrawal is a contribution.
- **Archived goals** (owner decision): they keep counting towards `allocatedToGoals` until emptied, so archiving never changes free money. They reject positive contributions (and deleting a withdrawal) with 409 and allow withdrawals.
- **Over-allocation** (owner decision): contributions are not limited by free money. `freeMoney = netWorth − allocatedToGoals` can be negative; clients derive the warning from the sign, and the contract has no separate flag.
- **Delete:** deleting a goal removes its contributions (`ON DELETE CASCADE`) and releases the money.
- Amounts use the existing ±10^15 cent bound, and a goal's saved total is capped at the same 10^15 (409), so per-goal sums fit in `int64`. The sum across all of a user's goals is not capped yet (§9). Contribution dates and goal deadlines must be in years 1–9999. A contribution's date defaults to today in `APP_TIMEZONE`.

## Consequences

- The dashboard reads `allocatedToGoals` with a single user-scoped sum inside its snapshot.
- Unarchiving is `PATCH {"archived": false}`; the original `archivedAt` is kept when a goal is archived twice.
