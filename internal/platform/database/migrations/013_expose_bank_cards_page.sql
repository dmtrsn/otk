-- The bank-cards CMS page has existed since the initial seed but was hidden
-- from the public menu. Keep its content and placement editor-controlled while
-- making the required public section discoverable on existing installations.
UPDATE pages
SET in_menu = true,
    updated_at = now()
WHERE slug = 'bank-cards'
  AND in_menu = false;
