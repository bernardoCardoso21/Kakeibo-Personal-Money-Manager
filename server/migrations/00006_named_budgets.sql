-- +goose Up
CREATE TABLE named_budgets (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name           TEXT NOT NULL CHECK (name <> ''),
    amount_cents   BIGINT NOT NULL CHECK (amount_cents > 0),
    period         TEXT NOT NULL CHECK (period IN ('weeks', 'month', 'year')),
    interval_weeks SMALLINT CHECK (interval_weeks BETWEEN 1 AND 52),
    start_week     DATE CHECK (EXTRACT(ISODOW FROM start_week) = 1),
    archived_at    TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id),
    CONSTRAINT named_budgets_weeks_fields CHECK (
        (period = 'weeks') = (interval_weeks IS NOT NULL) AND (period = 'weeks') = (start_week IS NOT NULL)
    )
);
CREATE UNIQUE INDEX named_budgets_active_name_key ON named_budgets (user_id, lower(name))
WHERE archived_at IS NULL;

CREATE TABLE named_budget_categories (
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    budget_id   UUID NOT NULL,
    category_id UUID NOT NULL,
    PRIMARY KEY (budget_id, category_id),
    FOREIGN KEY (user_id, budget_id) REFERENCES named_budgets (user_id, id) ON DELETE CASCADE,
    FOREIGN KEY (user_id, category_id) REFERENCES categories (user_id, id)
);

-- +goose Down
DROP TABLE named_budget_categories;
DROP TABLE named_budgets;
