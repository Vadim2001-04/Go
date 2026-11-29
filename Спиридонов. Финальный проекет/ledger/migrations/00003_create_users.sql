-- +goose Up
CREATE TABLE users (
    id VARCHAR(64) PRIMARY KEY,
    email VARCHAR(254) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Existing records from earlier homework stages are kept in a non-login legacy account.
INSERT INTO users (id, email, password_hash)
VALUES ('legacy', 'legacy@cashcraft.local', '!')
ON CONFLICT (id) DO NOTHING;

ALTER TABLE budgets
    ADD COLUMN user_id VARCHAR(64) NOT NULL DEFAULT 'legacy'
    REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE expenses
    ADD COLUMN user_id VARCHAR(64) NOT NULL DEFAULT 'legacy'
    REFERENCES users(id) ON DELETE CASCADE;

DROP INDEX IF EXISTS idx_expenses_category_date;

ALTER TABLE budgets DROP CONSTRAINT IF EXISTS budgets_category_key;
ALTER TABLE budgets
    ADD CONSTRAINT budgets_user_category_key UNIQUE (user_id, category);

CREATE INDEX idx_expenses_user_category_date
    ON expenses (user_id, category, date);

-- +goose Down
DROP INDEX IF EXISTS idx_expenses_user_category_date;

ALTER TABLE expenses DROP COLUMN IF EXISTS user_id;
CREATE INDEX IF NOT EXISTS idx_expenses_category_date ON expenses (category, date);

ALTER TABLE budgets DROP CONSTRAINT IF EXISTS budgets_user_category_key;
ALTER TABLE budgets DROP COLUMN IF EXISTS user_id;
ALTER TABLE budgets
    ADD CONSTRAINT budgets_category_key UNIQUE (category);

DELETE FROM users WHERE id = 'legacy';
DROP TABLE IF EXISTS users;
