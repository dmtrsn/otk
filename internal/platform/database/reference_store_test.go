package database

import (
	"strings"
	"testing"
)

func TestManagedCatalogReferenceMigrationPreservesAndReferencesLegacyValues(t *testing.T) {
	t.Parallel()
	const migrationName = "migrations/017_managed_catalog_references.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}
	sql := string(migration)

	for _, required := range []string{
		"CREATE TABLE cities",
		"CREATE TABLE tariff_periods",
		"SELECT city FROM card_products",
		"SELECT city FROM tariffs",
		"SELECT city FROM offices",
		"SELECT DISTINCT btrim(period)",
		"ALTER TABLE card_products ADD COLUMN city_id uuid",
		"ALTER TABLE tariffs ADD COLUMN city_id uuid",
		"ALTER TABLE offices ADD COLUMN city_id uuid",
		"ALTER TABLE tariffs ADD COLUMN period_id uuid",
		"reference.name = btrim(item.city)",
		"reference.name = btrim(item.period)",
		"FOREIGN KEY (city_id) REFERENCES cities(id) ON DELETE RESTRICT",
		"FOREIGN KEY (period_id) REFERENCES tariff_periods(id) ON DELETE RESTRICT",
		"ALTER TABLE card_products DROP COLUMN city, DROP COLUMN accent",
		"ALTER TABLE tariffs DROP COLUMN city, DROP COLUMN period",
		"ALTER TABLE offices DROP COLUMN city",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("migration does not contain %q", required)
		}
	}
	if strings.Count(sql, "CREATE TABLE cities") != 1 ||
		strings.Contains(sql, "card_cities") || strings.Contains(sql, "tariff_cities") || strings.Contains(sql, "office_cities") {
		t.Error("migration must create exactly one shared City directory")
	}
	if strings.Contains(sql, "ON DELETE CASCADE") {
		t.Error("reference deletion must never cascade into catalog records")
	}
}

func TestManagedCatalogReferenceMigrationSeedsWithoutDuplicates(t *testing.T) {
	t.Parallel()
	migration, err := migrations.ReadFile("migrations/017_managed_catalog_references.sql")
	if err != nil {
		t.Fatal(err)
	}
	sql := string(migration)
	for _, city := range []string{"Самара", "Тольятти", "Сызрань", "Новокуйбышевск", "Жигулёвск", "Кинель"} {
		if !strings.Contains(sql, "'"+city+"'") {
			t.Errorf("default city %q is missing", city)
		}
	}
	for _, required := range []string{
		"ON CONFLICT (name) DO NOTHING",
		"WHERE NOT EXISTS",
		"lower(name) = lower(defaults.name)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("duplicate-safe migration does not contain %q", required)
		}
	}
}
