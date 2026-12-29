-- name: UpsertMonthlyBudget :one
INSERT INTO monthly_budgets (user_id, month, amount_cents)
VALUES (sqlc.arg(user_id), sqlc.arg(month), sqlc.arg(amount_cents))
ON CONFLICT (user_id, month) DO UPDATE
SET amount_cents = EXCLUDED.amount_cents,
    updated_at   = now()
RETURNING *;

-- name: ListMonthlyBudgetsThrough :many
SELECT month, amount_cents
FROM monthly_budgets
WHERE user_id = sqlc.arg(user_id) AND month <= sqlc.arg(through)
ORDER BY month;

-- name: DailyTotals :many
SELECT date,
       COALESCE(SUM(amount_cents) FILTER (WHERE type = 'income'), 0)::BIGINT  AS income_cents,
       COALESCE(SUM(amount_cents) FILTER (WHERE type = 'expense'), 0)::BIGINT AS expense_cents,
       COALESCE(SUM(amount_cents) FILTER (WHERE type = 'income' AND income_kind = 'extra' AND adds_to_budget), 0)::BIGINT
           AS extra_budget_cents
FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND type IN ('income', 'expense')
  AND date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY date
ORDER BY date;

-- name: ExpenseByCategory :many
SELECT c.id, c.name, c.color, c.icon, SUM(t.amount_cents)::BIGINT AS amount_cents
FROM transactions t
JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)
  AND t.type = 'expense'
  AND t.date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY c.id
ORDER BY amount_cents DESC, c.name, c.id;

-- name: IncomeByCategoryMonth :many
SELECT c.id, c.name, c.color, c.icon,
       date_trunc('month', t.date)::date AS month,
       SUM(t.amount_cents)::BIGINT AS amount_cents
FROM transactions t
JOIN categories c ON c.user_id = t.user_id AND c.id = t.category_id
WHERE t.user_id = sqlc.arg(user_id)
  AND t.type = 'income'
  AND t.date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
GROUP BY c.id, date_trunc('month', t.date)::date
ORDER BY c.sort_order, c.name, c.id, month;

-- name: NetWorth :one
SELECT COALESCE(SUM(b.balance_cents), 0)::BIGINT
FROM source_balances b
JOIN sources s ON s.id = b.source_id
WHERE b.user_id = sqlc.arg(user_id) AND s.archived_at IS NULL;
