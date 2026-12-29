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
INSERT INTO categories (user_id, name, kind, color, icon, sort_order, tax_rate_bps, tax_payments, tax_from)
VALUES (sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(kind),
        COALESCE(sqlc.narg(color)::text, '#64748b'), COALESCE(sqlc.narg(icon)::text, 'tag'),
        COALESCE(sqlc.narg(sort_order)::integer,
                 (SELECT COALESCE(MAX(sort_order) FILTER (WHERE sort_order < 999), 0) + 10 FROM categories
                  WHERE user_id = sqlc.arg(user_id) AND kind = sqlc.arg(kind))),
        sqlc.narg(tax_rate_bps), sqlc.arg(tax_payments), sqlc.narg(tax_from))
RETURNING *;

-- name: UpdateCategory :one
UPDATE categories
SET name         = COALESCE(sqlc.narg(name)::text, name),
    color        = COALESCE(sqlc.narg(color)::text, color),
    icon         = COALESCE(sqlc.narg(icon)::text, icon),
    sort_order   = COALESCE(sqlc.narg(sort_order)::integer, sort_order),
    tax_rate_bps = CASE WHEN sqlc.arg(set_tax)::boolean THEN sqlc.narg(tax_rate_bps)::integer ELSE tax_rate_bps END,
    tax_payments = CASE WHEN sqlc.arg(set_tax)::boolean THEN sqlc.arg(tax_payments)::boolean ELSE tax_payments END,
    tax_from     = CASE WHEN sqlc.arg(set_tax)::boolean THEN sqlc.narg(tax_from)::date ELSE tax_from END,
    updated_at   = now()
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
