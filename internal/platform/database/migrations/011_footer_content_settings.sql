-- Keep footer organization details in the existing typed site-settings
-- singleton. Existing public values are installed as safe defaults.
ALTER TABLE site_settings
    ADD COLUMN IF NOT EXISTS footer_company_name text NOT NULL DEFAULT 'ООО «Объединённая транспортная карта»',
    ADD COLUMN IF NOT EXISTS footer_description text NOT NULL DEFAULT 'Единый оператор бесконтактной оплаты проезда в Самаре и Самарской области.',
    ADD COLUMN IF NOT EXISTS footer_address text NOT NULL DEFAULT 'Самара, ул. Крупской, д. 1';

UPDATE site_settings
SET footer_company_name = CASE WHEN btrim(COALESCE(footer_company_name, '')) = '' THEN 'ООО «Объединённая транспортная карта»' ELSE footer_company_name END,
    footer_description = CASE WHEN btrim(COALESCE(footer_description, '')) = '' THEN 'Единый оператор бесконтактной оплаты проезда в Самаре и Самарской области.' ELSE footer_description END,
    footer_address = CASE WHEN btrim(COALESCE(footer_address, '')) = '' THEN 'Самара, ул. Крупской, д. 1' ELSE footer_address END
WHERE btrim(COALESCE(footer_company_name, '')) = ''
   OR btrim(COALESCE(footer_description, '')) = ''
   OR btrim(COALESCE(footer_address, '')) = '';

ALTER TABLE site_settings
    ALTER COLUMN footer_company_name SET NOT NULL,
    ALTER COLUMN footer_description SET NOT NULL,
    ALTER COLUMN footer_address SET NOT NULL;
