-- Move only untouched legacy palettes to the refined visual defaults. Custom
-- administrator palettes and greetings remain authoritative. The returned
-- keys limit the public stylesheet cache-bust to configurations that changed.
WITH refined AS (
    UPDATE holiday_theme_configs AS config
    SET palette = defaults.refined_palette,
        updated_at = now()
    FROM (VALUES
        (
            'new-year',
            '{"primary":"#0B3B60","primary_dark":"#06243C","accent":"#C79A2B","accent_soft":"#F4E4B5","hero_background":"#EAF3F8","footer_background":"#06243C","surface":"#FFFFFF","text":"#132235"}'::jsonb,
            '{"primary":"#174F73","primary_dark":"#071F35","accent":"#C99C46","accent_soft":"#EDE4C7","hero_background":"#E8F0F4","footer_background":"#071F35","surface":"#FFFFFF","text":"#152536"}'::jsonb
        ),
        (
            'womens-day',
            '{"primary":"#7A3558","primary_dark":"#4E263F","accent":"#B94F79","accent_soft":"#F8DDE8","hero_background":"#FFF6FA","footer_background":"#4E263F","surface":"#FFFFFF","text":"#2E2230"}'::jsonb,
            '{"primary":"#466653","primary_dark":"#263E31","accent":"#9C4F70","accent_soft":"#F2E3ED","hero_background":"#FBF8F1","footer_background":"#263E31","surface":"#FFFFFF","text":"#26302A"}'::jsonb
        ),
        (
            'victory-day',
            '{"primary":"#8A292B","primary_dark":"#4E1D1D","accent":"#9A6A24","accent_soft":"#F2E2C4","hero_background":"#F8F1E6","footer_background":"#4E1D1D","surface":"#FFFFFF","text":"#2D2421"}'::jsonb,
            '{"primary":"#7B292D","primary_dark":"#3B1D1F","accent":"#A77A35","accent_soft":"#EFE3CF","hero_background":"#F7F2E8","footer_background":"#3B2523","surface":"#FFFFFF","text":"#292523"}'::jsonb
        )
    ) AS defaults(theme_key, legacy_palette, refined_palette)
    WHERE config.theme_key = defaults.theme_key
      AND config.palette = defaults.legacy_palette
    RETURNING config.theme_key
)
UPDATE holiday_theme_state
SET updated_at = now()
WHERE active_theme_key IN (SELECT theme_key FROM refined);
