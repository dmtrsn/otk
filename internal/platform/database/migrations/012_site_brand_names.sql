-- Extend the existing site-settings singleton with the text shown next to the
-- logo in the global header and footer. Blank legacy values use safe defaults.
ALTER TABLE site_settings
    ADD COLUMN IF NOT EXISTS brand_short_name text NOT NULL DEFAULT 'ОТК',
    ADD COLUMN IF NOT EXISTS brand_full_name text NOT NULL DEFAULT 'Объединенная транспортная карта';

UPDATE site_settings
SET brand_short_name = CASE WHEN btrim(COALESCE(brand_short_name, '')) = '' THEN 'ОТК' ELSE brand_short_name END,
    brand_full_name = CASE WHEN btrim(COALESCE(brand_full_name, '')) = '' THEN 'Объединенная транспортная карта' ELSE brand_full_name END
WHERE btrim(COALESCE(brand_short_name, '')) = ''
   OR btrim(COALESCE(brand_full_name, '')) = '';

ALTER TABLE site_settings
    ALTER COLUMN brand_short_name SET NOT NULL,
    ALTER COLUMN brand_full_name SET NOT NULL;
