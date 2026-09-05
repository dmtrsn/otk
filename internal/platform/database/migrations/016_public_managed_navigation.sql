-- Make the managed Navigation model the complete public-header structure.
-- Existing Page rows are referenced by stable slug; no Page content is copied
-- or created. The block is deliberately idempotent in addition to the normal
-- filename migration journal so interrupted/manual reapplication cannot add
-- duplicate initial items.
DO $$
DECLARE
    passenger_navigation_id uuid;
    home_page_id uuid;
    home_page_published boolean;
    desired_page_id uuid;
    desired_page_published boolean;
    selected_item_id uuid;
    desired record;
BEGIN
    SELECT id, published
    INTO home_page_id, home_page_published
    FROM pages
    WHERE slug = 'home';

    IF home_page_id IS NULL THEN
        RAISE EXCEPTION 'managed navigation requires the home Page';
    END IF;

    -- Reuse the Phase 1 item for the former /passengers Page when present.
    -- The CMS Page remains intact, while the managed label now targets the
    -- canonical passenger/home route as requested.
    SELECT n.id
    INTO passenger_navigation_id
    FROM navigation_items n
    LEFT JOIN pages p ON p.id = n.page_id
    WHERE n.label = 'Пассажирам' OR p.slug = 'passengers'
    ORDER BY
        CASE WHEN n.parent_id IS NULL THEN 0 ELSE 1 END,
        CASE WHEN p.slug = 'passengers' THEN 0 ELSE 1 END,
        n.sort_order,
        n.id
    LIMIT 1;

    IF passenger_navigation_id IS NULL THEN
        INSERT INTO navigation_items (
            label, target_type, page_id, custom_url, parent_id,
            sort_order, enabled, open_new_tab
        ) VALUES (
            'Пассажирам', 'page', home_page_id, '', NULL,
            10, home_page_published, false
        )
        RETURNING id INTO passenger_navigation_id;
    ELSE
        UPDATE navigation_items
        SET label = 'Пассажирам',
            target_type = 'page',
            page_id = home_page_id,
            custom_url = '',
            parent_id = NULL,
            sort_order = 10,
            enabled = home_page_published,
            open_new_tab = false,
            updated_at = now()
        WHERE id = passenger_navigation_id;
    END IF;

    -- Preserve children of any duplicate legacy passenger item before
    -- removing that competing header entry.
    UPDATE navigation_items
    SET parent_id = passenger_navigation_id,
        updated_at = now()
    WHERE parent_id IN (
        SELECT n.id
        FROM navigation_items n
        LEFT JOIN pages p ON p.id = n.page_id
        WHERE n.id <> passenger_navigation_id
          AND (n.label = 'Пассажирам' OR p.slug = 'passengers')
    );

    DELETE FROM navigation_items n
    USING pages p
    WHERE n.id <> passenger_navigation_id
      AND n.page_id = p.id
      AND p.slug = 'passengers';
    DELETE FROM navigation_items
    WHERE id <> passenger_navigation_id
      AND label = 'Пассажирам';

    -- Make room after the four required passenger links without discarding
    -- any other administrator-created children.
    UPDATE navigation_items n
    SET sort_order = CASE WHEN n.sort_order < 100 THEN n.sort_order + 100 ELSE n.sort_order END,
        updated_at = now()
    WHERE n.parent_id = passenger_navigation_id
      AND NOT EXISTS (
          SELECT 1
          FROM pages p
          WHERE p.id = n.page_id
            AND p.slug IN ('cards', 'bank-cards', 'tariffs', 'payment-methods')
      );

    FOR desired IN
        SELECT *
        FROM (VALUES
            ('cards', 'Виды карт', 10),
            ('bank-cards', 'Банковские карты', 20),
            ('tariffs', 'Тарифы', 30),
            ('payment-methods', 'Способы оплаты', 40)
        ) AS configured(slug, label, sort_order)
    LOOP
        SELECT id, published
        INTO desired_page_id, desired_page_published
        FROM pages
        WHERE slug = desired.slug;

        IF desired_page_id IS NULL THEN
            RAISE EXCEPTION 'managed navigation requires Page slug %', desired.slug;
        END IF;

        SELECT n.id
        INTO selected_item_id
        FROM navigation_items n
        WHERE n.page_id = desired_page_id
        ORDER BY
            CASE WHEN n.parent_id = passenger_navigation_id THEN 0 ELSE 1 END,
            n.sort_order,
            n.id
        LIMIT 1;

        IF selected_item_id IS NULL THEN
            INSERT INTO navigation_items (
                label, target_type, page_id, custom_url, parent_id,
                sort_order, enabled, open_new_tab
            ) VALUES (
                desired.label, 'page', desired_page_id, '', passenger_navigation_id,
                desired.sort_order, desired_page_published, false
            )
            RETURNING id INTO selected_item_id;
        ELSE
            -- A Phase 1 item such as `cards` may still own legacy children.
            -- Flatten them under Пассажирам before turning that item into a
            -- child itself, satisfying the established two-level constraint.
            UPDATE navigation_items
            SET parent_id = passenger_navigation_id,
                updated_at = now()
            WHERE parent_id = selected_item_id;

            UPDATE navigation_items
            SET label = desired.label,
                target_type = 'page',
                page_id = desired_page_id,
                custom_url = '',
                parent_id = passenger_navigation_id,
                sort_order = desired.sort_order,
                enabled = desired_page_published,
                open_new_tab = false,
                updated_at = now()
            WHERE id = selected_item_id;
        END IF;

    END LOOP;

    -- News is an ordinary managed Page target. Consolidating its Phase 1
    -- entry here guarantees that the former hard-coded/Page competition
    -- cannot survive as two Navigation Items.
    SELECT id, published
    INTO desired_page_id, desired_page_published
    FROM pages
    WHERE slug = 'news';

    IF desired_page_id IS NULL THEN
        RAISE EXCEPTION 'managed navigation requires the news Page';
    END IF;

    SELECT n.id
    INTO selected_item_id
    FROM navigation_items n
    WHERE n.page_id = desired_page_id
       OR n.label = 'Новости'
    ORDER BY
        CASE WHEN n.page_id = desired_page_id THEN 0 ELSE 1 END,
        CASE WHEN n.parent_id IS NULL THEN 0 ELSE 1 END,
        n.sort_order,
        n.id
    LIMIT 1;

    IF selected_item_id IS NULL THEN
        INSERT INTO navigation_items (
            label, target_type, page_id, custom_url, parent_id,
            sort_order, enabled, open_new_tab
        ) VALUES (
            'Новости', 'page', desired_page_id, '', NULL,
            0, desired_page_published, false
        )
        RETURNING id INTO selected_item_id;
    ELSE
        UPDATE navigation_items
        SET label = 'Новости',
            target_type = 'page',
            page_id = desired_page_id,
            custom_url = '',
            parent_id = NULL,
            sort_order = 0,
            enabled = desired_page_published,
            open_new_tab = false,
            updated_at = now()
        WHERE id = selected_item_id;
    END IF;

    UPDATE navigation_items
    SET parent_id = selected_item_id,
        updated_at = now()
    WHERE parent_id IN (
        SELECT id
        FROM navigation_items
        WHERE id <> selected_item_id
          AND (page_id = desired_page_id OR label = 'Новости')
    );
    DELETE FROM navigation_items
    WHERE id <> selected_item_id
      AND (page_id = desired_page_id OR label = 'Новости');
END;
$$;
