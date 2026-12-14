-- +goose Up
CREATE UNIQUE INDEX categories_active_name_key ON categories (user_id, kind, lower(name))
WHERE archived_at IS NULL;

-- +goose Down
DROP INDEX categories_active_name_key;
