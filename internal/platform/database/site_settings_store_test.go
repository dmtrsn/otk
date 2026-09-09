package database

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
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

func TestEmbeddedHomeTransportCardMigrationPreservesCurrentAppearanceDefaults(t *testing.T) {
	const migrationName = "migrations/019_home_transport_card_settings.sql"
	migration, err := migrations.ReadFile(migrationName)
	if err != nil {
		t.Fatalf("read %s: %v", migrationName, err)
	}

	sql := string(migration)
	for _, required := range []string{
		"ALTER TABLE site_settings",
		"home_card_background_color text NOT NULL DEFAULT '#0B73B6'",
		"home_card_background_style text NOT NULL DEFAULT 'gradient'",
		"home_card_background_image_url text NOT NULL DEFAULT ''",
		"home_card_background_image_mode text NOT NULL DEFAULT 'cover'",
		"home_card_icon_url text NOT NULL DEFAULT ''",
		"home_card_brand_enabled boolean NOT NULL DEFAULT true",
		"home_card_brand_text text NOT NULL DEFAULT 'ОТК'",
		"home_card_brand_color text NOT NULL DEFAULT '#FFFFFF'",
		"home_card_title_enabled boolean NOT NULL DEFAULT true",
		"home_card_title_text text NOT NULL DEFAULT 'Транспортная карта'",
		"home_card_title_color text NOT NULL DEFAULT '#BDD5E5'",
		"home_card_number_enabled boolean NOT NULL DEFAULT true",
		"home_card_number_text text NOT NULL DEFAULT '•••• •••• 4382'",
		"home_card_number_color text NOT NULL DEFAULT '#FFFFFF'",
		"home_card_region_enabled boolean NOT NULL DEFAULT true",
		"home_card_region_text text NOT NULL DEFAULT 'Самарская область'",
		"home_card_ticket_enabled boolean NOT NULL DEFAULT true",
		"home_card_ticket_text text NOT NULL DEFAULT 'Единый билет'",
	} {
		if !strings.Contains(sql, required) {
			t.Errorf("home-card migration does not contain %q", required)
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
		homeCard: domain.HomeTransportCardSettings{
			BackgroundColor: "#123456", BackgroundImageURL: "/uploads/card.png",
			BackgroundStyle: "solid", BackgroundImageMode: "contain", IconURL: "/uploads/icon.png",
			Brand:  domain.HomeTransportCardLabel{Enabled: true, Text: "Бренд", Color: "#FFFFFF"},
			Title:  domain.HomeTransportCardLabel{Enabled: false, Text: "Карта", Color: "#EEEEEE"},
			Number: domain.HomeTransportCardLabel{Enabled: true, Text: "1234", Color: "#DDDDDD"},
			Region: domain.HomeTransportCardLabel{Enabled: true, Text: "Регион", Color: "#CCCCCC"},
			Ticket: domain.HomeTransportCardLabel{Enabled: false, Text: "Билет", Color: "#BBBBBB"},
		},
		updatedBy: "admin-id", updatedAt: updatedAt,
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
		settings.HomeTransportCard.BackgroundColor != row.homeCard.BackgroundColor ||
		settings.HomeTransportCard.BackgroundStyle != row.homeCard.BackgroundStyle ||
		settings.HomeTransportCard.IconURL != row.homeCard.IconURL ||
		settings.HomeTransportCard.Title.Enabled != row.homeCard.Title.Enabled ||
		settings.HomeTransportCard.Ticket.Text != row.homeCard.Ticket.Text ||
		!settings.HomeTransportCard.Configured ||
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
	homeCard          domain.HomeTransportCardSettings
	updatedBy         string
	updatedAt         time.Time
	err               error
}

func (r siteSettingsTestRow) Scan(destinations ...any) error {
	if r.err != nil {
		return r.err
	}
	if len(destinations) != 31 {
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
	*destinations[9].(*string) = r.homeCard.BackgroundColor
	*destinations[10].(*string) = r.homeCard.BackgroundStyle
	*destinations[11].(*string) = r.homeCard.BackgroundImageURL
	*destinations[12].(*string) = r.homeCard.BackgroundImageMode
	*destinations[13].(*string) = r.homeCard.IconURL
	*destinations[14].(*bool) = r.homeCard.Brand.Enabled
	*destinations[15].(*string) = r.homeCard.Brand.Text
	*destinations[16].(*string) = r.homeCard.Brand.Color
	*destinations[17].(*bool) = r.homeCard.Title.Enabled
	*destinations[18].(*string) = r.homeCard.Title.Text
	*destinations[19].(*string) = r.homeCard.Title.Color
	*destinations[20].(*bool) = r.homeCard.Number.Enabled
	*destinations[21].(*string) = r.homeCard.Number.Text
	*destinations[22].(*string) = r.homeCard.Number.Color
	*destinations[23].(*bool) = r.homeCard.Region.Enabled
	*destinations[24].(*string) = r.homeCard.Region.Text
	*destinations[25].(*string) = r.homeCard.Region.Color
	*destinations[26].(*bool) = r.homeCard.Ticket.Enabled
	*destinations[27].(*string) = r.homeCard.Ticket.Text
	*destinations[28].(*string) = r.homeCard.Ticket.Color
	*destinations[29].(*string) = r.updatedBy
	*destinations[30].(*time.Time) = r.updatedAt
	return nil
}
