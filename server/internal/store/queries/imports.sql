-- name: GetImportMapping :one
SELECT mapping FROM import_mappings
WHERE user_id = sqlc.arg(user_id) AND source_id = sqlc.arg(source_id);

-- name: SaveImportMapping :exec
INSERT INTO import_mappings (user_id, source_id, mapping)
VALUES (sqlc.arg(user_id), sqlc.arg(source_id), sqlc.arg(mapping))
ON CONFLICT (user_id, source_id) DO UPDATE
SET mapping = excluded.mapping, updated_at = now();

-- name: ListImportedKeys :many
SELECT import_key::text FROM transactions
WHERE user_id = sqlc.arg(user_id) AND import_key = ANY(sqlc.arg(keys)::text[]);

-- name: ListDuplicateCandidates :many
-- Transactions whose own line is in the file are left out. Those imported into this source only count between
-- the file's first and last date, or a daily purchase would match the end of the previous statement.
SELECT t.id, t.date, t.note, l.delta_cents::bigint AS delta_cents
FROM source_ledger l
JOIN transactions t ON t.user_id = l.user_id AND t.id = l.transaction_id
LEFT JOIN imports i ON i.user_id = t.user_id AND i.id = t.import_id
WHERE l.user_id = sqlc.arg(user_id) AND l.source_id = sqlc.arg(source_id)
  AND l.date BETWEEN sqlc.arg(first_date)::date - sqlc.arg(days)::int AND sqlc.arg(last_date)::date + sqlc.arg(days)::int
  AND (i.source_id IS DISTINCT FROM sqlc.arg(source_id)
       OR l.date BETWEEN sqlc.arg(first_date)::date AND sqlc.arg(last_date)::date)
  AND (t.import_key IS NULL OR t.import_key <> ALL(sqlc.arg(keys)::text[]))
ORDER BY t.date, t.created_at, t.id;

-- name: SuggestImportCategories :many
-- The latest transaction of each type with each description, ignoring case and archived categories.
SELECT DISTINCT ON (d.description, t.type)
       d.description::text AS description, t.type, t.category_id, t.income_kind
FROM unnest(sqlc.arg(descriptions)::text[]) AS d (description)
JOIN transactions t ON lower(t.note) = lower(d.description)
JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id) AND c.archived_at IS NULL
ORDER BY d.description, t.type, t.date DESC, t.created_at DESC, t.id DESC;

-- name: FallbackCategory :one
-- "Other" and "Other income" can be renamed, so they are found by their place at the end of the list.
SELECT id FROM categories
WHERE user_id = sqlc.arg(user_id) AND kind = sqlc.arg(kind) AND is_system
ORDER BY sort_order DESC, id
LIMIT 1;

-- name: CreateImport :one
INSERT INTO imports (user_id, source_id, file_name)
VALUES (sqlc.arg(user_id), sqlc.arg(source_id), sqlc.arg(file_name))
RETURNING id;

-- name: CreateImportedTransactions :batchone
INSERT INTO transactions (user_id, type, amount_cents, date, source_id, to_source_id, category_id,
                          income_kind, adds_to_budget, note, import_id, import_key)
VALUES (sqlc.arg(user_id), sqlc.arg(type), sqlc.arg(amount_cents), sqlc.arg(date), sqlc.arg(source_id),
        sqlc.narg(to_source_id), sqlc.narg(category_id), sqlc.narg(income_kind), sqlc.arg(adds_to_budget),
        sqlc.narg(note), sqlc.arg(import_id), sqlc.arg(import_key))
ON CONFLICT (user_id, import_key) WHERE import_key IS NOT NULL DO NOTHING
RETURNING id;

-- name: ListImports :many
SELECT sqlc.embed(i),
       (SELECT count(*) FROM transactions t WHERE t.user_id = i.user_id AND t.import_id = i.id) AS transaction_count
FROM imports i
WHERE i.user_id = sqlc.arg(user_id)
ORDER BY i.created_at DESC, i.id DESC
LIMIT 20;

-- name: LockImport :one
SELECT id FROM imports
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: LockImportTransactions :many
SELECT * FROM transactions
WHERE user_id = sqlc.arg(user_id) AND import_id = sqlc.arg(import_id)
ORDER BY id
FOR UPDATE;

-- name: DeleteImportTransactions :exec
DELETE FROM transactions
WHERE user_id = sqlc.arg(user_id) AND import_id = sqlc.arg(import_id);

-- name: DeleteImport :execrows
DELETE FROM imports
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);
