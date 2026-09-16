-- Restore normal OTK colors only for the untouched former New Year default.
-- Customized palettes, greetings, activation and saved effect options survive.
WITH updated AS (
    UPDATE holiday_theme_configs
    SET palette = '{"primary":"#0B6AA9","primary_dark":"#083D68","accent":"#0B6AA9","accent_soft":"#DFF1FC","hero_background":"#EAF6FC","footer_background":"#092F4C","surface":"#FFFFFF","text":"#172B3A"}'::jsonb,
        updated_at = now()
    WHERE theme_key = 'new-year'
      AND palette = '{"primary":"#174F73","primary_dark":"#071F35","accent":"#C99C46","accent_soft":"#EDE4C7","hero_background":"#E8F0F4","footer_background":"#071F35","surface":"#FFFFFF","text":"#152536"}'::jsonb
    RETURNING theme_key
)
UPDATE holiday_theme_state
SET updated_at = now()
WHERE active_theme_key IN (SELECT theme_key FROM updated);
