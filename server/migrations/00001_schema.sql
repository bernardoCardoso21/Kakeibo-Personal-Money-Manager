-- +goose Up
CREATE TABLE users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email         TEXT NOT NULL CHECK (email <> ''),
    password_hash TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));

CREATE TABLE sources (
    id                    UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id               UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name                  TEXT NOT NULL CHECK (name <> ''),
    kind                  TEXT NOT NULL CHECK (kind IN ('bank', 'marketplace', 'platform', 'cash', 'savings')),
    opening_balance_cents BIGINT NOT NULL DEFAULT 0,
    currency              CHAR(3) NOT NULL DEFAULT 'EUR' CHECK (currency = 'EUR'),
    color                 TEXT NOT NULL DEFAULT '#64748b',
    icon                  TEXT NOT NULL DEFAULT 'wallet',
    archived_at           TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at            TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id)
);

CREATE TABLE categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name        TEXT NOT NULL CHECK (name <> ''),
    kind        TEXT NOT NULL CHECK (kind IN ('expense', 'income')),
    color       TEXT NOT NULL DEFAULT '#64748b',
    icon        TEXT NOT NULL DEFAULT 'tag',
    is_system   BOOLEAN NOT NULL DEFAULT false,
    archived_at TIMESTAMPTZ,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id)
);
CREATE INDEX categories_user_kind_idx ON categories (user_id, kind, sort_order);

CREATE TABLE recurring_rules (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type           TEXT NOT NULL CHECK (type IN ('expense', 'income')),
    amount_cents   BIGINT NOT NULL CHECK (amount_cents > 0),
    source_id      UUID NOT NULL,
    category_id    UUID NOT NULL,
    income_kind    TEXT CHECK (income_kind IN ('regular', 'extra')),
    note           TEXT,
    frequency      TEXT NOT NULL CHECK (frequency IN ('daily', 'weekly', 'monthly', 'yearly')),
    interval_count INTEGER NOT NULL DEFAULT 1 CHECK (interval_count >= 1),
    day_of_month   SMALLINT CHECK (day_of_month BETWEEN 1 AND 31),
    weekday        SMALLINT CHECK (weekday BETWEEN 1 AND 7),
    start_date     DATE NOT NULL,
    end_date       DATE CHECK (end_date >= start_date),
    next_run_date  DATE NOT NULL,
    paused         BOOLEAN NOT NULL DEFAULT false,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id),
    FOREIGN KEY (user_id, category_id) REFERENCES categories (user_id, id),
    CHECK ((type = 'income') = (income_kind IS NOT NULL))
);
CREATE INDEX recurring_rules_due_idx ON recurring_rules (next_run_date) WHERE NOT paused;

-- Sign rules and the recurring idempotency key: see docs/adr/0003-transaction-schema.md.
CREATE TABLE transactions (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type              TEXT NOT NULL CHECK (type IN ('expense', 'income', 'transfer', 'adjustment')),
    amount_cents      BIGINT NOT NULL CHECK (amount_cents > 0),
    direction         TEXT CHECK (direction IN ('increase', 'decrease')),
    date              DATE NOT NULL,
    source_id         UUID NOT NULL,
    to_source_id      UUID,
    category_id       UUID,
    income_kind       TEXT CHECK (income_kind IN ('regular', 'extra')),
    adds_to_budget    BOOLEAN NOT NULL DEFAULT false,
    note              TEXT,
    recurring_rule_id UUID,
    occurrence_date   DATE,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id),
    FOREIGN KEY (user_id, to_source_id) REFERENCES sources (user_id, id),
    FOREIGN KEY (user_id, category_id) REFERENCES categories (user_id, id),
    FOREIGN KEY (user_id, recurring_rule_id) REFERENCES recurring_rules (user_id, id)
        ON DELETE SET NULL (recurring_rule_id),
    CONSTRAINT transactions_transfer_target CHECK (
        (type = 'transfer') = (to_source_id IS NOT NULL) AND to_source_id IS DISTINCT FROM source_id
    ),
    CONSTRAINT transactions_category CHECK ((type IN ('expense', 'income')) = (category_id IS NOT NULL)),
    CONSTRAINT transactions_income_kind CHECK ((type = 'income') = (income_kind IS NOT NULL)),
    CONSTRAINT transactions_direction CHECK ((type = 'adjustment') = (direction IS NOT NULL)),
    CONSTRAINT transactions_adds_to_budget CHECK (NOT adds_to_budget OR income_kind = 'extra'),
    CONSTRAINT transactions_occurrence CHECK (recurring_rule_id IS NULL OR occurrence_date IS NOT NULL),
    CONSTRAINT transactions_recurring_occurrence_key UNIQUE (recurring_rule_id, occurrence_date)
);
CREATE INDEX transactions_user_date_idx ON transactions (user_id, date DESC, id DESC);
CREATE INDEX transactions_user_category_date_idx ON transactions (user_id, category_id, date);
CREATE INDEX transactions_source_idx ON transactions (source_id);
CREATE INDEX transactions_to_source_idx ON transactions (to_source_id) WHERE to_source_id IS NOT NULL;

CREATE TABLE monthly_budgets (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    month        DATE NOT NULL CHECK (EXTRACT(DAY FROM month) = 1),
    amount_cents BIGINT NOT NULL CHECK (amount_cents >= 0),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, month)
);

CREATE TABLE savings_goals (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name         TEXT NOT NULL CHECK (name <> ''),
    target_cents BIGINT NOT NULL CHECK (target_cents > 0),
    deadline     DATE,
    color        TEXT NOT NULL DEFAULT '#64748b',
    icon         TEXT NOT NULL DEFAULT 'piggy-bank',
    archived_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX savings_goals_user_idx ON savings_goals (user_id);

CREATE TABLE goal_contributions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    goal_id      UUID NOT NULL REFERENCES savings_goals (id) ON DELETE CASCADE,
    amount_cents BIGINT NOT NULL CHECK (amount_cents <> 0),
    date         DATE NOT NULL,
    note         TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX goal_contributions_goal_idx ON goal_contributions (goal_id, date);

CREATE TABLE refresh_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    family_id  UUID NOT NULL,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_family_idx ON refresh_tokens (family_id);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

-- +goose Down
DROP TABLE refresh_tokens;
DROP TABLE goal_contributions;
DROP TABLE savings_goals;
DROP TABLE monthly_budgets;
DROP TABLE transactions;
DROP TABLE recurring_rules;
DROP TABLE categories;
DROP TABLE sources;
DROP TABLE users;
