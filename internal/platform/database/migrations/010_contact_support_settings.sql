-- Extend the typed singleton introduced for site branding. Defaults preserve
-- the contact details shown before they became administrator-managed.
ALTER TABLE site_settings
    ADD COLUMN IF NOT EXISTS support_phone text NOT NULL DEFAULT '8 929 707-61-38',
    ADD COLUMN IF NOT EXISTS support_email text NOT NULL DEFAULT 'info@s-otk.ru',
    ADD COLUMN IF NOT EXISTS support_text text NOT NULL DEFAULT 'Ежедневно 08:00–20:00';

UPDATE site_settings
SET support_phone = CASE WHEN btrim(COALESCE(support_phone, '')) = '' THEN '8 929 707-61-38' ELSE support_phone END,
    support_email = CASE WHEN btrim(COALESCE(support_email, '')) = '' THEN 'info@s-otk.ru' ELSE support_email END,
    support_text = CASE WHEN btrim(COALESCE(support_text, '')) = '' THEN 'Ежедневно 08:00–20:00' ELSE support_text END
WHERE btrim(COALESCE(support_phone, '')) = ''
   OR btrim(COALESCE(support_email, '')) = ''
   OR btrim(COALESCE(support_text, '')) = '';

ALTER TABLE site_settings
    ALTER COLUMN support_phone SET DEFAULT '8 929 707-61-38',
    ALTER COLUMN support_email SET DEFAULT 'info@s-otk.ru',
    ALTER COLUMN support_text SET DEFAULT 'Ежедневно 08:00–20:00',
    ALTER COLUMN support_phone SET NOT NULL,
    ALTER COLUMN support_email SET NOT NULL,
    ALTER COLUMN support_text SET NOT NULL;
