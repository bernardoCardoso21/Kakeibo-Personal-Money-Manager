-- name: ListTaxedCategories :many
SELECT c.id, c.name, c.color, c.tax_rate_bps, c.tax_from,
       COALESCE(SUM(t.amount_cents), 0)::BIGINT AS income_cents
FROM categories c
LEFT JOIN transactions t ON t.user_id = c.user_id AND t.category_id = c.id AND t.type = 'income' AND t.date >= c.tax_from
WHERE c.user_id = sqlc.arg(user_id) AND c.tax_rate_bps IS NOT NULL
GROUP BY c.id
ORDER BY c.sort_order, c.name, c.id;

-- name: TaxPaymentsTotal :one
SELECT COALESCE(SUM(t.amount_cents), 0)::BIGINT
FROM categories c
JOIN transactions t ON t.user_id = c.user_id AND t.category_id = c.id AND t.type = 'expense' AND t.date >= c.tax_from
WHERE c.user_id = sqlc.arg(user_id) AND c.tax_payments;
