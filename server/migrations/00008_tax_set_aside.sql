-- +goose Up
ALTER TABLE categories
    ADD COLUMN tax_rate_bps INTEGER CHECK (tax_rate_bps BETWEEN 1 AND 10000),
    ADD COLUMN tax_payments BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN tax_from     DATE,
    ADD CONSTRAINT categories_tax_rate_income CHECK (tax_rate_bps IS NULL OR kind = 'income'),
    ADD CONSTRAINT categories_tax_payments_expense CHECK (NOT tax_payments OR kind = 'expense'),
    ADD CONSTRAINT categories_tax_from CHECK ((tax_from IS NOT NULL) = (tax_rate_bps IS NOT NULL OR tax_payments));

-- +goose Down
ALTER TABLE categories
    DROP COLUMN tax_rate_bps,
    DROP COLUMN tax_payments,
    DROP COLUMN tax_from;
