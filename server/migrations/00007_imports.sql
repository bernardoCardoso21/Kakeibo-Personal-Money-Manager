-- +goose Up
CREATE TABLE import_mappings (
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source_id  UUID NOT NULL,
    mapping    JSONB NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, source_id),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id) ON DELETE CASCADE
);

CREATE TABLE imports (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    source_id  UUID NOT NULL,
    file_name  TEXT NOT NULL CHECK (file_name <> ''),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, id),
    FOREIGN KEY (user_id, source_id) REFERENCES sources (user_id, id) ON DELETE CASCADE
);

ALTER TABLE transactions
    ADD COLUMN import_id UUID,
    ADD COLUMN import_key TEXT,
    ADD FOREIGN KEY (user_id, import_id) REFERENCES imports (user_id, id) ON DELETE SET NULL (import_id);
CREATE UNIQUE INDEX transactions_import_key ON transactions (user_id, import_key) WHERE import_key IS NOT NULL;
CREATE INDEX transactions_import_idx ON transactions (import_id) WHERE import_id IS NOT NULL;

-- +goose Down
ALTER TABLE transactions
    DROP COLUMN import_key,
    DROP COLUMN import_id;
DROP TABLE imports;
DROP TABLE import_mappings;
