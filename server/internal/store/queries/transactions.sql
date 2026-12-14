-- name: CreateAdjustment :one
INSERT INTO transactions (user_id, type, amount_cents, direction, date, source_id, note)
VALUES (sqlc.arg(user_id), 'adjustment', sqlc.arg(amount_cents), sqlc.arg(direction),
        sqlc.arg(date), sqlc.arg(source_id), sqlc.narg(note)::text)
RETURNING *;
