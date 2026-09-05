-- Keep public navigation in the CMS page model. The /news handler remains the
-- route for the news feed; this page record controls only its menu placement.
INSERT INTO pages (
    slug, title, lead, body_html, parent_slug, in_menu, menu_order,
    published, meta_title, meta_description
) VALUES (
    'news', 'Новости', 'Новости транспортной системы и компании ОТК', '', '', true, 0,
    true, '', ''
)
ON CONFLICT (slug) DO UPDATE
SET in_menu = true,
    parent_slug = '',
    updated_at = now();

-- The original home CMS record used the passenger-facing navigation title.
-- Hide only that uncustomized legacy entry: the dedicated page below owns the
-- public /passengers URL and its menu item.
UPDATE pages
SET in_menu = false,
    updated_at = now()
WHERE slug = 'home'
  AND title = 'Пассажирам'
  AND in_menu;

INSERT INTO pages (
    slug, title, lead, body_html, parent_slug, in_menu, menu_order,
    published, meta_title, meta_description
) VALUES (
    'passengers', 'Пассажирам', 'Информация и сервисы для пассажиров',
    '<h2>Сервисы для пассажиров</h2><p>Узнайте о видах транспортных карт, тарифах, способах оплаты и правилах пользования сервисом ОТК.</p>',
    '', true, 10, true, 'Пассажирам — ОТК', 'Информация о транспортных картах, тарифах и оплате проезда.'
)
ON CONFLICT (slug) DO UPDATE
SET in_menu = true,
    parent_slug = '',
    updated_at = now();
