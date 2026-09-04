package database

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestEmbeddedSiteBrandingRepairMigrationUpgradesLegacySettingsSchema(t *testing.T) {
	const migrationName = "migrations/009_site_branding_logo.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"CREATE TABLE IF NOT EXISTS site_settings",
		"ALTER TABLE site_settings",
		"ADD COLUMN IF NOT EXISTS logo_url",
		"ADD COLUMN IF NOT EXISTS updated_by",
		"ADD COLUMN IF NOT EXISTS updated_at",
		"INSERT INTO site_settings (id)",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("repair migration does not contain %q", required)
		}
	}
}

func TestScanSiteSettingsLoadsPersistedValues(t *testing.T) {
	updatedAt := time.Date(2026, time.September, 4, 18, 30, 0, 0, time.UTC)
	row := siteSettingsTestRow{
		logoURL: "/uploads/site-logo.png", updatedBy: "admin-id", updatedAt: updatedAt,
	}

	settings, err := scanSiteSettings(row)
	if err != nil {
		t.Fatalf("scanSiteSettings() error = %v", err)
	}
	if settings.LogoURL != row.logoURL || settings.UpdatedBy != row.updatedBy || !settings.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("scanSiteSettings() = %#v", settings)
	}
}

func TestScanSiteSettingsReturnsDatabaseError(t *testing.T) {
	want := errors.New("database unavailable")
	if _, err := scanSiteSettings(siteSettingsTestRow{err: want}); !errors.Is(err, want) {
		t.Fatalf("scanSiteSettings() error = %v, want %v", err, want)
	}
}

type siteSettingsTestRow struct {
	logoURL   string
	updatedBy string
	updatedAt time.Time
	err       error
}

func (r siteSettingsTestRow) Scan(destinations ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(destinations) != 3 {
		return errors.New("unexpected scan destination count")
	}
	*destinations[0].(*string) = r.logoURL
	*destinations[1].(*string) = r.updatedBy
	*destinations[2].(*time.Time) = r.updatedAt
	return nil
}
