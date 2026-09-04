-- A previous release line used 007_site_settings.sql for a different
-- site_settings schema. Keep this repair under a new immutable name so an
-- existing schema_migrations row cannot cause the branding upgrade to be
-- skipped.
CREATE TABLE IF NOT EXISTS site_settings (
    id smallint PRIMARY KEY CHECK (id = 1),
    logo_url text NOT NULL DEFAULT '' CHECK (char_length(logo_url) <= 2000),
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE site_settings
    ADD COLUMN IF NOT EXISTS logo_url text NOT NULL DEFAULT ''
        CHECK (char_length(logo_url) <= 2000),
    ADD COLUMN IF NOT EXISTS updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();

INSERT INTO site_settings (id)
VALUES (1)
ON CONFLICT (id) DO NOTHING;
