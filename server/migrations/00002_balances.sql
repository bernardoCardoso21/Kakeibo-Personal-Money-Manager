-- +goose Up
-- One signed row per (transaction, affected source). Transfers produce two rows.
CREATE VIEW source_ledger AS
SELECT t.user_id,
       t.source_id,
       t.id AS transaction_id,
       t.date,
       CASE
           WHEN t.type = 'income' THEN t.amount_cents
           WHEN t.type = 'adjustment' AND t.direction = 'increase' THEN t.amount_cents
           ELSE -t.amount_cents
       END AS delta_cents
FROM transactions t
UNION ALL
SELECT t.user_id, t.to_source_id, t.id, t.date, t.amount_cents
FROM transactions t
WHERE t.type = 'transfer';

CREATE VIEW source_balances AS
SELECT s.user_id,
       s.id AS source_id,
       (s.opening_balance_cents + COALESCE(SUM(l.delta_cents), 0))::BIGINT AS balance_cents
FROM sources s
LEFT JOIN source_ledger l ON l.source_id = s.id
GROUP BY s.id;

-- +goose Down
DROP VIEW source_balances;
DROP VIEW source_ledger;
