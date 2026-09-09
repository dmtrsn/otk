-- Add typed visual settings for the decorative transport-card composition on
-- the public homepage. These columns do not affect users' transport_cards.
-- Defaults reproduce the existing blue card, inscriptions, and built-in bus
-- icon immediately after migration.
ALTER TABLE site_settings
    ADD COLUMN IF NOT EXISTS home_card_background_color text NOT NULL DEFAULT '#0B73B6',
    ADD COLUMN IF NOT EXISTS home_card_background_style text NOT NULL DEFAULT 'gradient',
    ADD COLUMN IF NOT EXISTS home_card_background_image_url text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS home_card_background_image_mode text NOT NULL DEFAULT 'cover',
    ADD COLUMN IF NOT EXISTS home_card_icon_url text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS home_card_brand_enabled boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS home_card_brand_text text NOT NULL DEFAULT 'ОТК',
    ADD COLUMN IF NOT EXISTS home_card_brand_color text NOT NULL DEFAULT '#FFFFFF',
    ADD COLUMN IF NOT EXISTS home_card_title_enabled boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS home_card_title_text text NOT NULL DEFAULT 'Транспортная карта',
    ADD COLUMN IF NOT EXISTS home_card_title_color text NOT NULL DEFAULT '#BDD5E5',
    ADD COLUMN IF NOT EXISTS home_card_number_enabled boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS home_card_number_text text NOT NULL DEFAULT '•••• •••• 4382',
    ADD COLUMN IF NOT EXISTS home_card_number_color text NOT NULL DEFAULT '#FFFFFF',
    ADD COLUMN IF NOT EXISTS home_card_region_enabled boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS home_card_region_text text NOT NULL DEFAULT 'Самарская область',
    ADD COLUMN IF NOT EXISTS home_card_region_color text NOT NULL DEFAULT '#BDD5E5',
    ADD COLUMN IF NOT EXISTS home_card_ticket_enabled boolean NOT NULL DEFAULT true,
    ADD COLUMN IF NOT EXISTS home_card_ticket_text text NOT NULL DEFAULT 'Единый билет',
    ADD COLUMN IF NOT EXISTS home_card_ticket_color text NOT NULL DEFAULT '#BDD5E5';

ALTER TABLE site_settings
    DROP CONSTRAINT IF EXISTS site_settings_home_card_background_color_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_background_style_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_background_image_url_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_background_image_mode_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_icon_url_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_brand_text_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_brand_color_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_title_text_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_title_color_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_number_text_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_number_color_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_region_text_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_region_color_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_ticket_text_check,
    DROP CONSTRAINT IF EXISTS site_settings_home_card_ticket_color_check;

ALTER TABLE site_settings
    ADD CONSTRAINT site_settings_home_card_background_color_check CHECK (home_card_background_color ~ '^#[0-9A-Fa-f]{6}$'),
    ADD CONSTRAINT site_settings_home_card_background_style_check CHECK (home_card_background_style IN ('gradient', 'solid')),
    ADD CONSTRAINT site_settings_home_card_background_image_url_check CHECK (char_length(home_card_background_image_url) <= 2000),
    ADD CONSTRAINT site_settings_home_card_background_image_mode_check CHECK (home_card_background_image_mode IN ('cover', 'contain')),
    ADD CONSTRAINT site_settings_home_card_icon_url_check CHECK (char_length(home_card_icon_url) <= 2000),
    ADD CONSTRAINT site_settings_home_card_brand_text_check CHECK (char_length(home_card_brand_text) BETWEEN 1 AND 60),
    ADD CONSTRAINT site_settings_home_card_brand_color_check CHECK (home_card_brand_color ~ '^#[0-9A-Fa-f]{6}$'),
    ADD CONSTRAINT site_settings_home_card_title_text_check CHECK (char_length(home_card_title_text) BETWEEN 1 AND 80),
    ADD CONSTRAINT site_settings_home_card_title_color_check CHECK (home_card_title_color ~ '^#[0-9A-Fa-f]{6}$'),
    ADD CONSTRAINT site_settings_home_card_number_text_check CHECK (char_length(home_card_number_text) BETWEEN 1 AND 60),
    ADD CONSTRAINT site_settings_home_card_number_color_check CHECK (home_card_number_color ~ '^#[0-9A-Fa-f]{6}$'),
    ADD CONSTRAINT site_settings_home_card_region_text_check CHECK (char_length(home_card_region_text) BETWEEN 1 AND 80),
    ADD CONSTRAINT site_settings_home_card_region_color_check CHECK (home_card_region_color ~ '^#[0-9A-Fa-f]{6}$'),
    ADD CONSTRAINT site_settings_home_card_ticket_text_check CHECK (char_length(home_card_ticket_text) BETWEEN 1 AND 80),
    ADD CONSTRAINT site_settings_home_card_ticket_color_check CHECK (home_card_ticket_color ~ '^#[0-9A-Fa-f]{6}$');
