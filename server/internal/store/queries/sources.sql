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
