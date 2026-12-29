-- name: CreateAdjustment :one
INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id, note)
VALUES (sqlc.arg(user_id), 'adjustment', sqlc.arg(amount_cents), sqlc.arg(direction),
        sqlc.arg(date), sqlc.arg(source_id), sqlc.narg(note)::text)
RETURNING *;

-- name: CreateTransaction :one
INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id, category_id,
                          income_kind, adds_to_budget, note)
VALUES (sqlc.arg(user_id), sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(date), sqlc.arg(source_id),
        sqlc.narg(to_source_id), sqlc.narg(category_id), sqlc.narg(income_kind), sqlc.arg(adds_to_budget),
        sqlc.narg(note))
RETURNING *;

-- name: GetTransaction :one
SELECT * FROM transactions
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: LockTransaction :one
SELECT * FROM transactions
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: UpdateTransaction :one
UPDATE transactions
SET amount_cents   = sqlc.arg(amount_cents),
    date           = sqlc.arg(date),
    source_id      = sqlc.arg(source_id),
    to_source_id   = sqlc.narg(to_source_id),
    category_id    = sqlc.narg(category_id),
    income_kind    = sqlc.narg(income_kind),
    adds_to_budget = sqlc.arg(adds_to_budget),
    note           = sqlc.narg(note),
    updated_at     = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
RETURNING *;

-- name: DeleteTransaction :exec
DELETE FROM transactions
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: ListTransactions :many
SELECT sqlc.embed(t)
FROM transactions t
LEFT JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(from_date)::date IS NULL OR t.date >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR t.date <= sqlc.narg(to_date)::date)
  AND (sqlc.narg(type)::text IS NULL OR t.type = sqlc.narg(type)::text)
  AND (sqlc.narg(source_id)::uuid IS NULL
       OR t.source_id = sqlc.narg(source_id)::uuid OR t.to_source_id = sqlc.narg(source_id)::uuid)
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(min_cents)::bigint IS NULL OR t.amount_cents >= sqlc.narg(min_cents)::bigint)
  AND (sqlc.narg(max_cents)::bigint IS NULL OR t.amount_cents <= sqlc.narg(max_cents)::bigint)
  AND (sqlc.narg(pattern)::text IS NULL
       OR t.note ILIKE sqlc.narg(pattern)::text OR c.name ILIKE sqlc.narg(pattern)::text)
  AND (sqlc.narg(cursor_date)::date IS NULL
       OR (t.date, t.id) < (sqlc.narg(cursor_date)::date, sqlc.narg(cursor_id)::uuid))
ORDER BY t.date DESC, t.id DESC
LIMIT sqlc.arg(row_limit);

-- name: SumTransactions :one
SELECT
  COALESCE(SUM(t.amount_cents) FILTER (WHERE t.type = 'expense'), 0)::bigint AS spent_cents,
  COALESCE(SUM(t.amount_cents) FILTER (WHERE t.type = 'income'), 0)::bigint AS received_cents
FROM transactions t
LEFT JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(from_date)::date IS NULL OR t.date >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR t.date <= sqlc.narg(to_date)::date)
  AND (sqlc.narg(type)::text IS NULL OR t.type = sqlc.narg(type)::text)
  AND (sqlc.narg(source_id)::uuid IS NULL
       OR t.source_id = sqlc.narg(source_id)::uuid OR t.to_source_id = sqlc.narg(source_id)::uuid)
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(min_cents)::bigint IS NULL OR t.amount_cents >= sqlc.narg(min_cents)::bigint)
  AND (sqlc.narg(max_cents)::bigint IS NULL OR t.amount_cents <= sqlc.narg(max_cents)::bigint)
  AND (sqlc.narg(pattern)::text IS NULL
       OR t.note ILIKE sqlc.narg(pattern)::text OR c.name ILIKE sqlc.narg(pattern)::text);

-- name: ExportTransactions :many
SELECT sqlc.embed(t), s.name AS source_name, ts.name AS to_source_name, c.name AS category_name
FROM transactions t
JOIN sources s ON s.user_id = t.user_id AND s.id = t.source_id
LEFT JOIN sources ts ON ts.user_id = t.user_id AND ts.id = t.to_source_id
LEFT JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)
  AND (sqlc.narg(from_date)::date IS NULL OR t.date >= sqlc.narg(from_date)::date)
  AND (sqlc.narg(to_date)::date IS NULL OR t.date <= sqlc.narg(to_date)::date)
  AND (sqlc.narg(type)::text IS NULL OR t.type = sqlc.narg(type)::text)
  AND (sqlc.narg(source_id)::uuid IS NULL
       OR t.source_id = sqlc.narg(source_id)::uuid OR t.to_source_id = sqlc.narg(source_id)::uuid)
  AND (sqlc.narg(category_id)::uuid IS NULL OR t.category_id = sqlc.narg(category_id)::uuid)
  AND (sqlc.narg(min_cents)::bigint IS NULL OR t.amount_cents >= sqlc.narg(min_cents)::bigint)
  AND (sqlc.narg(max_cents)::bigint IS NULL OR t.amount_cents <= sqlc.narg(max_cents)::bigint)
  AND (sqlc.narg(pattern)::text IS NULL
       OR t.note ILIKE sqlc.narg(pattern)::text OR c.name ILIKE sqlc.narg(pattern)::text)
ORDER BY t.date DESC, t.id DESC;
