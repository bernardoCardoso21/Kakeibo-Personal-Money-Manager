# ADR-0003: Transaction schema — adjustment sign, recurring idempotency, keys and seeding

- Status: Accepted
- Date: 2026-12-13

## Context

§4.1 says `amount_cents` is always positive and the sign comes from `type`. §4.2 leaves open how a balance adjustment (which can move a balance up or down) carries its sign. §4.5 requires recurring posting to be idempotent. Phase 1 also has to fix key types and how the system categories in §4.6 reach each user.

## Decision

### Adjustment sign: direction column

- `transactions.amount_cents BIGINT NOT NULL CHECK (amount_cents > 0)` holds for every row, including adjustments.
- A nullable `direction TEXT CHECK (direction IN ('increase','decrease'))` column exists, with
  `CHECK ((type = 'adjustment') = (direction IS NOT NULL))`.
- A `source_ledger` view (UNION ALL) yields one signed row per affected source:
  income `+`, expense `−`, adjustment `±` by direction, transfer `−` on `source_id` and `+` on `to_source_id`.
- A `source_balances` view = `opening_balance_cents + COALESCE(SUM(ledger), 0)` per source. Balances are never stored (§4.2).
- Budget and income summaries filter on `type IN ('expense','income')`, so adjustments and transfers never count as spending or income.

### Recurring idempotency

- `transactions.recurring_rule_id UUID NULL REFERENCES recurring_rules ON DELETE SET NULL (recurring_rule_id)` and `occurrence_date DATE NULL`.
- `UNIQUE (recurring_rule_id, occurrence_date)`. Postgres treats NULLs as distinct, so manual transactions never collide.
- `CHECK (recurring_rule_id IS NULL OR occurrence_date IS NOT NULL)`. `occurrence_date` is kept when a rule is deleted, so posted history survives.
- The scheduler inserts with `ON CONFLICT (recurring_rule_id, occurrence_date) DO NOTHING` and advances `next_run_date` **in the same database transaction**.
- A deleted posted occurrence also deletes its unique row, so the constraint alone cannot stop a re-post. What prevents it is that `next_run_date` has already moved past that date. Phase 5 must never recompute occurrences earlier than `next_run_date`.

### Keys, enums and types

- Primary keys are `UUID DEFAULT gen_random_uuid()`. They are non-enumerable on the public demo, and clients can generate them later (offline queue, B8).
- Enum-like columns are `TEXT` with `CHECK` constraints, not Postgres `ENUM`, so values can be added in a plain migration.
- Timestamps are `TIMESTAMPTZ`; local dates are `DATE`. Money is `BIGINT` cents with `currency CHAR(3) CHECK (currency = 'EUR')` where a currency is stored.

### System categories

- A migration defines `seed_system_categories(user_id UUID)` and an `AFTER INSERT ON users` trigger that calls it.
- Every user (owner, demo, test fixtures) gets §4.6: expense Food, TCGs, Trips, Subscriptions, Health, Utilities, Other; income Salary, Cardmarket sales, Metafy, Other income. All have `is_system = true`.

### Indexes

- `transactions (user_id, date DESC, id DESC)`: date-range queries and cursor pagination.
- `transactions (user_id, category_id, date)`: category breakdowns.
- `transactions (source_id)` and partial `transactions (to_source_id) WHERE to_source_id IS NOT NULL`: balances and the delete/archive check.
- Partial `recurring_rules (next_run_date) WHERE NOT paused`: the scheduler scan.
- `UNIQUE monthly_budgets (user_id, month)` with `CHECK (EXTRACT(DAY FROM month) = 1)`.
- `goal_contributions (goal_id)`, `UNIQUE refresh_tokens (token_hash)`.

## Alternatives considered

- **Signed `amount_cents` for adjustments only:** fewer columns, but it breaks the single "always positive" invariant, and every aggregate has to special-case it.
- **Separate `adjustment_in` / `adjustment_out` types:** changes the §4.1 type set and spreads the concept over two values.
- **Seeding categories from Go service code:** more visible, but every user-creation path (owner bootstrap, demo seed, tests) has to remember to call it.
- **`bigint` identity keys:** smaller indexes, but the IDs are guessable in public URLs.

## Consequences

- Balance and summary SQL each go through one view, and the sign rules live in one place.
- The trigger is implicit behaviour, so it is covered by a migration test that inserts a user and counts the categories.
- Phase 5 owns the "advance `next_run_date` atomically" rule described above.

### Rules left to the service layer

The database does not enforce these. The services own them, and they are tested there.

- **Category kind matches the type.** Expenses and expense rules must use `kind = 'expense'` categories, and incomes and income rules must use `kind = 'income'`. Enforcing this in SQL would need a denormalised kind column in a composite FK.
- **`adds_to_budget` default.** The column defaults to `false`, and a CHECK allows `true` only for extra income. The API applies the §4.1 rule "default true for extra income" when the field is omitted (Phase 3).
- **Recurring anchors.** `day_of_month` and `weekday` are optional. When absent, monthly, yearly and weekly rules anchor on `start_date` (Phase 5).
- **System categories** can be renamed but not deleted or archived (Phase 3).
