CREATE TABLE IF NOT EXISTS uploads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    url text NOT NULL UNIQUE,
    title varchar(260) NOT NULL,
    original_name varchar(260) NOT NULL DEFAULT '',
    mime_type varchar(120) NOT NULL DEFAULT '',
    size_bytes bigint NOT NULL DEFAULT 0,
    uploader_id uuid REFERENCES users(id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS uploads_created_idx ON uploads (created_at DESC);
CREATE INDEX IF NOT EXISTS uploads_title_lower_idx ON uploads (lower(title));
