CREATE TABLE IF NOT EXISTS site_settings (
    id smallint PRIMARY KEY CHECK (id = 1),
    logo_url text NOT NULL DEFAULT '' CHECK (char_length(logo_url) <= 2000),
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO site_settings (id)
VALUES (1)
ON CONFLICT (id) DO NOTHING;
