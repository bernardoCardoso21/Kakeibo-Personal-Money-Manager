-- name: ListSources :many
SELECT sqlc.embed(s), b.balance_cents
FROM sources s
JOIN source_balances b ON b.source_id = s.id
WHERE s.user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_archived)::boolean OR s.archived_at IS NULL)
ORDER BY s.created_at, s.id;

-- name: GetSource :one
SELECT sqlc.embed(s), b.balance_cents
FROM sources s
JOIN source_balances b ON b.source_id = s.id
WHERE s.user_id = sqlc.arg(user_id) AND s.id = sqlc.arg(id);

-- name: CreateSource :one
INSERT INTO sources (user_id, name, kind, opening_balance_cents, color, icon)
VALUES (sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(kind), sqlc.arg(opening_balance_cents),
        COALESCE(sqlc.narg(color)::text, '#64748b'), COALESCE(sqlc.narg(icon)::text, 'wallet'))
RETURNING id;

-- name: UpdateSource :execrows
UPDATE sources
SET name                  = COALESCE(sqlc.narg(name)::text, name),
    kind                  = COALESCE(sqlc.narg(kind)::text, kind),
    opening_balance_cents = COALESCE(sqlc.narg(opening_balance_cents)::bigint, opening_balance_cents),
    color                 = COALESCE(sqlc.narg(color)::text, color),
    icon                  = COALESCE(sqlc.narg(icon)::text, icon),
    updated_at            = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: SetSourceArchived :execrows
UPDATE sources
SET archived_at = CASE WHEN sqlc.arg(archived)::boolean THEN COALESCE(archived_at, now()) END,
    updated_at  = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: DeleteSource :execrows
DELETE FROM sources
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);


-- name: LockSource :one
SELECT archived_at FROM sources
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: SourceBalance :one
SELECT balance_cents FROM source_balances
WHERE user_id = sqlc.arg(user_id) AND source_id = sqlc.arg(id);
