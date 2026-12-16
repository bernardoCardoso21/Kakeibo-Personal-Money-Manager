-- +goose Up
-- A row here marks this database as the public demo's. Demo mode refuses to start without it and
-- normal mode refuses to start with it, so a swapped DATABASE_URL is caught either way.
CREATE TABLE demo_marker (
    id         BOOLEAN PRIMARY KEY DEFAULT true CHECK (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE demo_marker;
