CREATE TABLE IF NOT EXISTS holiday_theme_configs (
    theme_key varchar(64) PRIMARY KEY,
    greeting_title varchar(160) NOT NULL DEFAULT '',
    greeting_text varchar(500) NOT NULL DEFAULT '',
    palette jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(palette) = 'object'),
    effect_config jsonb NOT NULL DEFAULT '{}'::jsonb CHECK (jsonb_typeof(effect_config) = 'object'),
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS holiday_theme_state (
    id smallint PRIMARY KEY CHECK (id = 1),
    enabled boolean NOT NULL DEFAULT false,
    active_theme_key varchar(64) REFERENCES holiday_theme_configs(theme_key),
    updated_by uuid REFERENCES users(id) ON DELETE SET NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (NOT enabled OR active_theme_key IS NOT NULL)
);

INSERT INTO holiday_theme_configs (
    theme_key, greeting_title, greeting_text, palette, effect_config
) VALUES
    (
        'new-year',
        '',
        '',
        '{"primary":"#0B3B60","primary_dark":"#06243C","accent":"#C79A2B","accent_soft":"#F4E4B5","hero_background":"#EAF3F8","footer_background":"#06243C","surface":"#FFFFFF","text":"#132235"}'::jsonb,
        '{"effects_enabled":true,"intensity":"low","snow_density":12,"light_twinkle":true}'::jsonb
    ),
    (
        'spring',
        '',
        '',
        '{"primary":"#2F6B46","primary_dark":"#1E4930","accent":"#B64874","accent_soft":"#F6D9E4","hero_background":"#F7F5EA","footer_background":"#1E4930","surface":"#FFFFFF","text":"#1D2A22"}'::jsonb,
        '{"effects_enabled":true,"intensity":"low","petal_count":6,"petal_drift":true,"botanical_growth":true}'::jsonb
    )
ON CONFLICT (theme_key) DO NOTHING;

INSERT INTO holiday_theme_state (id, enabled)
VALUES (1, false)
ON CONFLICT (id) DO NOTHING;
