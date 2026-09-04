ALTER TABLE users
    ADD COLUMN IF NOT EXISTS deleted_at timestamptz;

CREATE INDEX IF NOT EXISTS users_active_created_idx
    ON users (created_at DESC)
    WHERE deleted_at IS NULL;
