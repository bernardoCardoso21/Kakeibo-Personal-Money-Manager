-- name: ListCategories :many
SELECT * FROM categories
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind))
  AND (sqlc.arg(include_archived)::boolean OR archived_at IS NULL)
ORDER BY kind, sort_order, name;
