CREATE TABLE navigation_items (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    label varchar(160) NOT NULL,
    target_type varchar(20) NOT NULL CHECK (target_type IN ('page', 'custom_url', 'none')),
    page_id uuid REFERENCES pages(id) ON DELETE RESTRICT,
    custom_url text NOT NULL DEFAULT '',
    parent_id uuid REFERENCES navigation_items(id) ON DELETE RESTRICT,
    sort_order integer NOT NULL DEFAULT 100,
    enabled boolean NOT NULL DEFAULT true,
    open_new_tab boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT navigation_items_target_check CHECK (
        (target_type = 'page' AND page_id IS NOT NULL AND custom_url = '') OR
        (target_type = 'custom_url' AND page_id IS NULL AND custom_url <> '') OR
        (target_type = 'none' AND page_id IS NULL AND custom_url = '')
    ),
    CONSTRAINT navigation_items_parent_check CHECK (parent_id IS NULL OR parent_id <> id),
    CONSTRAINT navigation_items_new_tab_check CHECK (target_type <> 'none' OR NOT open_new_tab)
);

CREATE INDEX navigation_items_siblings_idx
    ON navigation_items (parent_id, sort_order, id);
CREATE INDEX navigation_items_page_idx
    ON navigation_items (page_id) WHERE page_id IS NOT NULL;

CREATE FUNCTION enforce_navigation_item_hierarchy()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    selected_parent_id uuid;
BEGIN
    IF NEW.parent_id IS NULL THEN
        RETURN NEW;
    END IF;

    IF NEW.parent_id = NEW.id THEN
        RAISE EXCEPTION 'navigation item cannot parent itself' USING ERRCODE = '23514';
    END IF;

    SELECT parent_id INTO selected_parent_id
    FROM navigation_items
    WHERE id = NEW.parent_id;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'navigation parent does not exist' USING ERRCODE = '23503';
    END IF;
    IF selected_parent_id IS NOT NULL THEN
        RAISE EXCEPTION 'navigation depth cannot exceed two levels' USING ERRCODE = '23514';
    END IF;
    IF EXISTS (SELECT 1 FROM navigation_items WHERE parent_id = NEW.id) THEN
        RAISE EXCEPTION 'navigation child cannot contain children' USING ERRCODE = '23514';
    END IF;
    RETURN NEW;
END;
$$;

CREATE TRIGGER navigation_items_hierarchy_trigger
BEFORE INSERT OR UPDATE OF parent_id ON navigation_items
FOR EACH ROW EXECUTE FUNCTION enforce_navigation_item_hierarchy();

-- Phase 1 compatibility migration: copy the Page records configured for the
-- legacy header. Draft targets become disabled items, preserving the current
-- public result. Page IDs remain the target; slugs are not duplicated.
INSERT INTO navigation_items (
    label, target_type, page_id, custom_url, parent_id, sort_order, enabled, open_new_tab
)
SELECT p.title, 'page', p.id, '', NULL, p.menu_order, p.published, false
FROM pages p
WHERE p.in_menu AND p.parent_slug = ''
ORDER BY p.menu_order, p.title, p.id;

INSERT INTO navigation_items (
    label, target_type, page_id, custom_url, parent_id, sort_order, enabled, open_new_tab
)
SELECT child.title, 'page', child.id, '', parent_navigation.id,
       child.menu_order, child.published, false
FROM pages child
JOIN pages parent_page
  ON parent_page.slug = child.parent_slug
 AND parent_page.in_menu
JOIN navigation_items parent_navigation
  ON parent_navigation.page_id = parent_page.id
 AND parent_navigation.parent_id IS NULL
WHERE child.in_menu
  AND child.parent_slug <> ''
ORDER BY child.parent_slug, child.menu_order, child.title, child.id;
