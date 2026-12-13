-- +goose Up
-- +goose StatementBegin
CREATE FUNCTION seed_system_categories(p_user_id UUID) RETURNS void
LANGUAGE sql AS $$
    INSERT INTO categories (user_id, name, kind, color, icon, is_system, sort_order) VALUES
        (p_user_id, 'Food',             'expense', '#f97316', 'utensils',        true, 10),
        (p_user_id, 'TCGs',             'expense', '#8b5cf6', 'layers',          true, 20),
        (p_user_id, 'Trips',            'expense', '#0ea5e9', 'plane',           true, 30),
        (p_user_id, 'Subscriptions',    'expense', '#ec4899', 'repeat',          true, 40),
        (p_user_id, 'Health',           'expense', '#10b981', 'heart-pulse',     true, 50),
        (p_user_id, 'Utilities',        'expense', '#eab308', 'plug',            true, 60),
        (p_user_id, 'Other',            'expense', '#64748b', 'ellipsis',        true, 999),
        (p_user_id, 'Salary',           'income',  '#22c55e', 'briefcase',       true, 10),
        (p_user_id, 'Cardmarket sales', 'income',  '#6366f1', 'store',           true, 20),
        (p_user_id, 'Metafy',           'income',  '#14b8a6', 'graduation-cap',  true, 30),
        (p_user_id, 'Other income',     'income',  '#64748b', 'ellipsis',        true, 999);
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE FUNCTION users_seed_system_categories() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    PERFORM seed_system_categories(NEW.id);
    RETURN NULL;
END;
$$;
-- +goose StatementEnd

CREATE TRIGGER users_seed_system_categories
AFTER INSERT ON users
FOR EACH ROW EXECUTE FUNCTION users_seed_system_categories();

-- +goose Down
DROP TRIGGER users_seed_system_categories ON users;
DROP FUNCTION users_seed_system_categories();
DROP FUNCTION seed_system_categories(UUID);
