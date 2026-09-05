package database

import (
	"strings"
	"testing"
)

func TestEmbeddedBankCardsNavigationMigrationExposesExistingCMSPage(t *testing.T) {
	const migrationName = "migrations/013_expose_bank_cards_page.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"UPDATE pages",
		"SET in_menu = true",
		"WHERE slug = 'bank-cards'",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration does not contain %q", required)
		}
	}
}
