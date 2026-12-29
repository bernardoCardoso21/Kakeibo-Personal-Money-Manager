-- name: BalanceAsOf :one
SELECT (COALESCE((SELECT SUM(s.opening_balance_cents)
                  FROM sources s
                  WHERE s.user_id = sqlc.arg(user_id) AND s.archived_at IS NULL), 0)
      + COALESCE((SELECT SUM(l.delta_cents)
                  FROM source_ledger l
                  JOIN sources s ON s.user_id = l.user_id AND s.id = l.source_id
                  WHERE l.user_id = sqlc.arg(user_id) AND s.archived_at IS NULL
                    AND l.date <= sqlc.arg(today)::date), 0))::BIGINT AS balance_cents;

-- Manual means not posted by a recurring rule; occurrence_date survives deleting the rule.
-- name: ManualTotalsByMonth :many
SELECT date_trunc('month', t.date)::date AS month,
       COALESCE(SUM(t.amount_cents) FILTER (WHERE t.type = 'income'), 0)::BIGINT  AS income_cents,
       COALESCE(SUM(t.amount_cents) FILTER (WHERE t.type = 'expense'), 0)::BIGINT AS expense_cents
FROM transactions t
JOIN sources s ON s.user_id = t.user_id AND s.id = t.source_id
WHERE t.user_id = sqlc.arg(user_id)
  AND t.type IN ('income', 'expense')
  AND t.occurrence_date IS NULL
  AND t.date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(to_date)::date
  AND (t.date <= sqlc.arg(today)::date OR s.archived_at IS NULL)
GROUP BY date_trunc('month', t.date)::date;

-- name: FirstManualDate :one
SELECT MIN(date)::date AS first_date
FROM transactions
WHERE user_id = sqlc.arg(user_id)
  AND type IN ('income', 'expense')
  AND occurrence_date IS NULL;

-- name: ListFutureEntries :many
SELECT t.date, t.type, t.amount_cents, t.source_id, t.category_id, t.note
FROM transactions t
JOIN sources s ON s.user_id = t.user_id AND s.id = t.source_id
WHERE t.user_id = sqlc.arg(user_id)
  AND t.type IN ('income', 'expense')
  AND t.date > sqlc.arg(today)::date
  AND t.date <= sqlc.arg(to_date)::date
  AND s.archived_at IS NULL
ORDER BY t.date, t.id;

-- name: ListPostableRecurringRules :many
SELECT sqlc.embed(r)
FROM recurring_rules r
JOIN sources s ON s.user_id = r.user_id AND s.id = r.source_id
JOIN categories c ON c.user_id = r.user_id AND c.id = r.category_id
WHERE r.user_id = sqlc.arg(user_id)
  AND NOT r.paused
  AND s.archived_at IS NULL
  AND c.archived_at IS NULL
ORDER BY r.id;
