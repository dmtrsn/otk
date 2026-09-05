package database

import (
	"strings"
	"testing"
)

func TestManagedNavigationMigrationCreatesRelationalModelAndCopiesLegacyMenu(t *testing.T) {
	const migrationName = "migrations/015_managed_navigation.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"CREATE TABLE navigation_items",
		"target_type IN ('page', 'custom_url', 'none')",
		"page_id uuid REFERENCES pages(id) ON DELETE RESTRICT",
		"parent_id uuid REFERENCES navigation_items(id) ON DELETE RESTRICT",
		"navigation_items_target_check",
		"navigation_items_parent_check",
		"CREATE TRIGGER navigation_items_hierarchy_trigger",
		"navigation depth cannot exceed two levels",
		"navigation child cannot contain children",
		"INSERT INTO navigation_items",
		"SELECT p.title, 'page', p.id",
		"WHERE p.in_menu AND p.parent_slug = ''",
		"JOIN navigation_items parent_navigation",
		"child.parent_slug",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration does not contain %q", required)
		}
	}
	if strings.Contains(sql, "ON DELETE CASCADE") {
		t.Error("navigation migration must not cascade-delete Pages or submenu children")
	}
	if !strings.Contains(sql, "p.menu_order, p.published") ||
		!strings.Contains(sql, "child.menu_order, child.published") {
		t.Error("legacy draft visibility is not preserved as disabled navigation state")
	}
}

func TestManagedNavigationMigrationDoesNotStorePageSlugAsTarget(t *testing.T) {
	migration, err := migrations.ReadFile("migrations/015_managed_navigation.sql")
	if err != nil {
		t.Fatal(err)
	}
	createTable := string(migration)
	if strings.Contains(createTable, "page_slug") {
		t.Error("navigation table must reference pages by ID instead of copying a slug")
	}
}
