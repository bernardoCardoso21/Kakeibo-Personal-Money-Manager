-- name: ListCategories :many
SELECT * FROM categories
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.narg(kind)::text IS NULL OR kind = sqlc.narg(kind))
  AND (sqlc.arg(include_archived)::boolean OR archived_at IS NULL)
ORDER BY kind, sort_order, name;

-- name: GetCategory :one
SELECT * FROM categories
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: CreateCategory :one
INSERT INTO categories (user_id, name, kind, color, icon, sort_order)
VALUES (sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(kind),
        COALESCE(sqlc.narg(color)::text, '#64748b'), COALESCE(sqlc.narg(icon)::text, 'tag'),
        COALESCE(sqlc.narg(sort_order)::integer,
                 (SELECT COALESCE(MAX(sort_order) FILTER (WHERE sort_order < 999), 0) + 10 FROM categories
                  WHERE user_id = sqlc.arg(user_id) AND kind = sqlc.arg(kind))))
RETURNING *;

-- name: UpdateCategory :one
UPDATE categories
SET name       = COALESCE(sqlc.narg(name)::text, name),
    color      = COALESCE(sqlc.narg(color)::text, color),
    icon       = COALESCE(sqlc.narg(icon)::text, icon),
    sort_order = COALESCE(sqlc.narg(sort_order)::integer, sort_order),
    updated_at = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
RETURNING *;

-- name: ArchiveCategory :one
UPDATE categories
SET archived_at = COALESCE(archived_at, now()),
    updated_at  = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id) AND NOT is_system
RETURNING *;

-- name: LockCategoryShare :one
SELECT * FROM categories
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR SHARE;
