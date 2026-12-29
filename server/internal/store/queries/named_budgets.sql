-- name: ListNamedBudgets :many
SELECT * FROM named_budgets
WHERE user_id = sqlc.arg(user_id)
  AND (sqlc.arg(include_archived)::boolean OR archived_at IS NULL)
ORDER BY created_at, lower(name), id;

-- name: GetNamedBudget :one
SELECT * FROM named_budgets
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: LockNamedBudget :one
SELECT * FROM named_budgets
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
FOR UPDATE;

-- name: CreateNamedBudget :one
INSERT INTO named_budgets (user_id, name, amount_cents, period, interval_weeks, start_week)
VALUES (sqlc.arg(user_id), sqlc.arg(name), sqlc.arg(amount_cents), sqlc.arg(period),
        sqlc.narg(interval_weeks), sqlc.narg(start_week))
RETURNING *;

-- name: UpdateNamedBudget :one
UPDATE named_budgets
SET name           = COALESCE(sqlc.narg(name)::text, name),
    amount_cents   = COALESCE(sqlc.narg(amount_cents)::bigint, amount_cents),
    period         = COALESCE(sqlc.narg(period)::text, period),
    interval_weeks = CASE WHEN sqlc.narg(period)::text IS NULL THEN interval_weeks ELSE sqlc.narg(interval_weeks)::smallint END,
    start_week     = CASE WHEN sqlc.narg(period)::text IS NULL THEN start_week ELSE sqlc.narg(start_week)::date END,
    archived_at    = CASE
                         WHEN sqlc.narg(archived)::boolean IS NULL THEN archived_at
                         WHEN sqlc.narg(archived)::boolean THEN COALESCE(archived_at, now())
                     END,
    updated_at     = now()
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id)
RETURNING *;

-- name: DeleteNamedBudget :execrows
DELETE FROM named_budgets
WHERE user_id = sqlc.arg(user_id) AND id = sqlc.arg(id);

-- name: ListNamedBudgetCategoryIDs :many
SELECT category_id FROM named_budget_categories
WHERE user_id = sqlc.arg(user_id) AND budget_id = sqlc.arg(budget_id)
ORDER BY category_id;

-- name: DeleteNamedBudgetCategories :exec
DELETE FROM named_budget_categories
WHERE user_id = sqlc.arg(user_id) AND budget_id = sqlc.arg(budget_id);

-- name: AddNamedBudgetCategories :exec
INSERT INTO named_budget_categories (user_id, budget_id, category_id)
SELECT sqlc.arg(user_id), sqlc.arg(budget_id), unnest(sqlc.arg(category_ids)::uuid[]);

-- name: NamedBudgetSpent :one
SELECT COALESCE(SUM(t.amount_cents), 0)::BIGINT
FROM named_budget_categories c
JOIN transactions t ON t.user_id = c.user_id AND t.category_id = c.category_id
WHERE c.user_id = sqlc.arg(user_id) AND c.budget_id = sqlc.arg(budget_id)
  AND t.type = 'expense'
  AND t.date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date;
