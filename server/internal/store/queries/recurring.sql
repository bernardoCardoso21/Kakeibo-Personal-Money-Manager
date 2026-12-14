-- name: CreateRecurringRule :one
INSERT INTO recurring_rules (user_id, type, amount_cents, source_id, category_id, income_kind, note, frequency,
                             interval_count, day_of_month, weekday, start_date, end_date, next_run_date)
VALUES (sqlc.arg(user_id), sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(source_id), sqlc.arg(category_id),
        sqlc.narg(income_kind), sqlc.narg(note), sqlc.arg(frequency), sqlc.arg(interval_count),
        sqlc.narg(day_of_month), sqlc.narg(weekday), sqlc.arg(start_date), sqlc.narg(end_date),
        sqlc.arg(next_run_date))
RETURNING *;

-- name: GetRecurringRule :one
SELECT * FROM recurring_rules
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: LockRecurringRule :one
SELECT * FROM recurring_rules
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR NO KEY UPDATE;

-- name: ListRecurringRules :many
SELECT * FROM recurring_rules
WHERE user_id = sqlc.arg(user_id)
ORDER BY created_at, id;

-- name: ListActiveRecurringRules :many
SELECT * FROM recurring_rules
WHERE user_id = sqlc.arg(user_id) AND NOT paused
  AND (sqlc.narg(type)::text IS NULL OR type = sqlc.narg(type)::text)
ORDER BY id;

-- name: UpdateRecurringRule :one
UPDATE recurring_rules
SET amount_cents   = sqlc.arg(amount_cents),
    source_id      = sqlc.arg(source_id),
    category_id    = sqlc.arg(category_id),
    income_kind    = sqlc.narg(income_kind),
    note           = sqlc.narg(note),
    frequency      = sqlc.arg(frequency),
    interval_count = sqlc.arg(interval_count),
    day_of_month   = sqlc.narg(day_of_month),
    weekday        = sqlc.narg(weekday),
    end_date       = sqlc.narg(end_date),
    next_run_date  = sqlc.arg(next_run_date),
    paused         = sqlc.arg(paused),
    updated_at     = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
RETURNING *;

-- name: SetRecurringNextRun :exec
UPDATE recurring_rules
SET next_run_date = sqlc.arg(next_run_date)
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: DeleteRecurringRule :execrows
DELETE FROM recurring_rules
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: ListDueRecurringRules :many
SELECT id, user_id FROM recurring_rules
WHERE NOT paused AND next_run_date <= sqlc.arg(today)
  AND (end_date IS NULL OR next_run_date <= end_date)
ORDER BY next_run_date, id;

-- name: PostOccurrence :execrows
INSERT INTO transactions (user_id, type, amount_cents, date, source_id, category_id, income_kind, adds_to_budget,
                          note, recurring_rule_id, occurrence_date)
VALUES (sqlc.arg(user_id), sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(date), sqlc.arg(source_id),
        sqlc.arg(category_id), sqlc.narg(income_kind), sqlc.arg(adds_to_budget), sqlc.narg(note),
        sqlc.arg(recurring_rule_id), sqlc.arg(date))
ON CONFLICT ON CONSTRAINT transactions_recurring_occurrence_key DO NOTHING;
