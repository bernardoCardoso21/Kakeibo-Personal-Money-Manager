# ADR-0007: Recurring rules and the scheduler

- Status: Accepted
- Date: 2026-12-14

## Context

Phase 5 adds recurring expenses and incomes that post themselves (FR-06, FR-15). §4.5 requires idempotent posting, catch-up after downtime, day-of-month clamping and edits that affect only future occurrences. The spec doesn't say how `interval` is counted, what happens to past occurrences of a new rule or to occurrences inside a pause, or what to do when a rule's source or category is archived. It also doesn't say how overlapping runs should behave (the ticker, the cron endpoint, edits and several instances).

## Decision

### Domain: `internal/domain/recurrence`

- `Rule` holds frequency, interval, day of month, ISO weekday, start, end and paused. `NextOccurrence(r, after)` is strictly after `after`. `OccurrencesBetween(r, from, to)` includes both ends.
- When anchors are left unset they come from `startDate`: monthly and yearly rules use its day, weekly rules its weekday, and yearly rules always its month.
- **Interval counts from the first occurrence on or after `startDate`** (owner decision). For example, monthly on the 15th every 2 months from 2026-12-20 gives 2027-01-15, 2027-03-15 and so on.
- **Clamping:** a day that a month doesn't have becomes that month's last day. Each occurrence is computed from the stored day, so the clamp never sticks: 31 gives Jan 31, Feb 28, Mar 31. A yearly Feb 29 rule posts Feb 28 in common years.
- Validation: `dayOfMonth` only on monthly and yearly rules, `weekday` only on weekly rules, `1 ≤ interval ≤ 1000`, and `endDate ≥ startDate`. The interval cap keeps it within `int32` and keeps occurrences within PostgreSQL's date range.

### `nextRunDate`

- `nextRunDate` is the first occurrence not posted yet. It is computed on the schedule **without** the end date or pause, so a valid rule always has one. The end date only limits what gets posted, and a due rule must also have `nextRunDate ≤ endDate`.
- **Create:** `nextRunDate` is set to the first occurrence. **A `startDate` in the past is backfilled** (owner decision): every occurrence up to today is posted in the same DB transaction. `startDate` can be at most 366 days before today, which bounds a backfill to 367 rows per rule.
- **Edit:** amount, note, source, category and income kind only change what gets posted from now on, because posted occurrences are ordinary transactions.
- **Schedule changes** (frequency, interval, day or weekday): if nothing is due (`nextRunDate` is in the future), `nextRunDate` moves to the new schedule's first occurrence on or after today. If occurrences are still due, as for a held rule or before the day's run, `nextRunDate` stays put and the new schedule's dates in that window are posted, so a held rule keeps what it owes.
- **"Today was handled"** means `nextRunDate` is in the future *and* the old schedule had an occurrence today. Then the new schedule starts after today, so an occurrence posted today and then deleted is never posted again. Otherwise today's occurrence under the new schedule is posted at once.
- **An ended rule** (`nextRunDate` past `endDate` and not after today) owes nothing. Extending its end date restarts it from today instead of back-posting the gap.
- **Resume skips the paused period** (owner decision). It sets `nextRunDate` with the same today-handled rule, and an unhandled occurrence today is posted when the rule resumes.
- Update and Resume read the clock once per request, so the rescheduling and the posting agree on today.
- **Archived source or category: the rule is held** (owner decision). The poster posts nothing and leaves `nextRunDate` alone, so the next run after unarchiving posts the missed occurrences with their own dates. Creating or editing a rule onto an archived source or category returns 409, as manual transactions do (ADR-0005).
- Posted extra income gets `adds_to_budget = true`, the §4.1 default.

### Posting and concurrency

- A single poster function is used by create, update and resume, by the daily ticker, by catch-up at startup and by `POST /internal/jobs/recurring:run`.
- Each rule is handled in its own DB transaction:
  1. Lock the rule (`FOR NO KEY UPDATE`), then check its source (`FOR UPDATE`) and category (`FOR SHARE`). Manual transactions and archiving take the same locks.
  2. Insert each occurrence with `ON CONFLICT ON CONSTRAINT transactions_recurring_occurrence_key DO NOTHING`.
  3. Move `nextRunDate` forward.
- A second run blocks on the rule lock instead of skipping it with `SKIP LOCKED`. After the wait it finds `nextRunDate` already past today, so the rule posts once and an edit in progress delays a run instead of making it miss a day.
- `NO KEY UPDATE` is used because it doesn't conflict with the `KEY SHARE` lock taken by the foreign-key check when a source is deleted, so deleting a source can't deadlock with the poster.
- The ticker posts everything due at start (catch-up), then waits until the next 00:05 in `APP_TIMEZONE` and repeats. Every run posts everything due up to today, so a late or missed tick costs nothing.

### Job endpoint

- `POST /internal/jobs/recurring:run` is authenticated by `X-Job-Secret` instead of a bearer token. The check compares SHA-256 digests in constant time.
- If `JOB_SECRET` is unset the endpoint always returns 401. If it is set it must be at least 32 bytes.
- The endpoint returns `rulesProcessed` (rules whose `nextRunDate` moved forward; held rules are not counted) and `transactionsPosted`.
- **Exception to user scoping:** `ListDueRecurringRules` reads every user's due rules, because the job runs for everyone with no auth context. Each rule is then locked and posted with its own `user_id`, so every write stays scoped.

### Reads

- **Expected income (§4.4):** for each active income rule, its amount times its unposted occurrences in the current month, counted from `max(nextRunDate, month start)`. This counts every occurrence, so a weekly salary counts each remaining week. It is read in the dashboard's snapshot, and sums above 10^18 cents return 500 (ADR-0006).
- **Upcoming:** the unposted occurrences of active rules in [today, today + days − 1], ordered by date and then rule id. The dashboard shows the next 7 days.

## Consequences

- Re-running the job is always safe, so the GitHub Actions cron fallback (Phase 12) can call the endpoint as often as it likes.
- Occurrences still due when the schedule changes are posted on the new schedule's dates, not the old ones.
- A held rule shows its missed occurrences in neither `upcoming` (they are before today) nor the transactions list until its source and category are active again. They are still counted in expected income.
