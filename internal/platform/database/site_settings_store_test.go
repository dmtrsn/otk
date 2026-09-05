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

func TestEmbeddedContactSettingsMigrationExtendsSingleton(t *testing.T) {
	const migrationName = "migrations/010_contact_support_settings.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"ALTER TABLE site_settings",
		"ADD COLUMN IF NOT EXISTS support_phone",
		"ADD COLUMN IF NOT EXISTS support_email",
		"ADD COLUMN IF NOT EXISTS support_text",
		"ALTER COLUMN support_phone SET NOT NULL",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("contact migration does not contain %q", required)
		}
	}
}

func TestEmbeddedFooterContentMigrationExtendsSingleton(t *testing.T) {
	const migrationName = "migrations/011_footer_content_settings.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"ALTER TABLE site_settings",
		"ADD COLUMN IF NOT EXISTS footer_company_name",
		"ADD COLUMN IF NOT EXISTS footer_description",
		"ADD COLUMN IF NOT EXISTS footer_address",
		"ALTER COLUMN footer_company_name SET NOT NULL",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("footer migration does not contain %q", required)
		}
	}
}

func TestEmbeddedBrandNamesMigrationExtendsSingleton(t *testing.T) {
	const migrationName = "migrations/012_site_brand_names.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"ALTER TABLE site_settings",
		"ADD COLUMN IF NOT EXISTS brand_short_name",
		"ADD COLUMN IF NOT EXISTS brand_full_name",
		"ALTER COLUMN brand_short_name SET NOT NULL",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("brand-name migration does not contain %q", required)
		}
	}
}

func TestScanSiteSettingsLoadsPersistedValues(t *testing.T) {
	updatedAt := time.Date(2026, time.September, 4, 18, 30, 0, 0, time.UTC)
	row := siteSettingsTestRow{
		logoURL: "/uploads/site-logo.png", supportPhone: "+7 (846) 000-00-00",
		supportEmail: "help@example.test", supportText: "Пн–Пт 09:00–18:00",
		brandShortName: "ОТК Тест", brandFullName: "Тестовая транспортная карта",
		footerCompanyName: "ООО «ОТК»", footerDescription: "Оператор оплаты",
		footerAddress: "Самара, ул. Тестовая, д. 1",
		updatedBy:     "admin-id", updatedAt: updatedAt,
	}

	settings, err := scanSiteSettings(row)
	if err != nil {
		t.Fatalf("scanSiteSettings() error = %v", err)
	}
	if settings.LogoURL != row.logoURL || settings.BrandShortName != row.brandShortName ||
		settings.BrandFullName != row.brandFullName || settings.SupportPhone != row.supportPhone ||
		settings.SupportEmail != row.supportEmail || settings.SupportText != row.supportText ||
		settings.FooterCompanyName != row.footerCompanyName ||
		settings.FooterDescription != row.footerDescription || settings.FooterAddress != row.footerAddress ||
		settings.UpdatedBy != row.updatedBy || !settings.UpdatedAt.Equal(updatedAt) {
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
	logoURL           string
	brandShortName    string
	brandFullName     string
	supportPhone      string
	supportEmail      string
	supportText       string
	footerCompanyName string
	footerDescription string
	footerAddress     string
	updatedBy         string
	updatedAt         time.Time
	err               error
}

func (r siteSettingsTestRow) Scan(destinations ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(destinations) != 11 {
		return errors.New("unexpected scan destination count")
	}
	*destinations[0].(*string) = r.logoURL
	*destinations[1].(*string) = r.brandShortName
	*destinations[2].(*string) = r.brandFullName
	*destinations[3].(*string) = r.supportPhone
	*destinations[4].(*string) = r.supportEmail
	*destinations[5].(*string) = r.supportText
	*destinations[6].(*string) = r.footerCompanyName
	*destinations[7].(*string) = r.footerDescription
	*destinations[8].(*string) = r.footerAddress
	*destinations[9].(*string) = r.updatedBy
	*destinations[10].(*time.Time) = r.updatedAt
	return nil
}
