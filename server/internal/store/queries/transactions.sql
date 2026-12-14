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
