package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

func TestSiteSettingsUsesDefaultsWhenConfigurationIsMissing(t *testing.T) {
	repository := &siteSettingsRepositoryFake{loadErr: domain.ErrNotFound}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	adminValues, err := settings.Settings(context.Background(), siteSettingsAdmin())
	if err != nil {
		t.Fatalf("Settings() error = %v", err)
	}
	if adminValues.LogoURL != "" || adminValues.SupportPhone != DefaultSupportPhone ||
		adminValues.BrandShortName != DefaultBrandShortName || adminValues.BrandFullName != DefaultBrandFullName ||
		adminValues.SupportEmail != DefaultSupportEmail || adminValues.SupportText != DefaultSupportText ||
		adminValues.FooterCompanyName != DefaultFooterCompanyName ||
		adminValues.FooterDescription != DefaultFooterDescription || adminValues.FooterAddress != DefaultFooterAddress ||
		adminValues.HomeTransportCard != DefaultHomeTransportCard() {
		t.Fatalf("Settings() = %#v, want empty logo and site-content defaults", adminValues)
	}

	branding, err := settings.Branding(context.Background())
	if err != nil {
		t.Fatalf("Branding() error = %v", err)
	}
	if branding.LogoURL != DefaultSiteLogoURL || branding.FaviconURL != DefaultSiteFaviconURL || branding.LogoConfigured ||
		branding.ShortName != DefaultBrandShortName || branding.FullName != DefaultBrandFullName {
		t.Fatalf("Branding() = %#v, want built-in defaults", branding)
	}
}

func TestSiteSettingsSavesHomepageTransportCardVisualConfiguration(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	audit := &siteSettingsAuditFake{}
	settings := newSiteSettingsForTest(repository, audit)
	card := DefaultHomeTransportCard()
	card.BackgroundColor = " #123abc "
	card.BackgroundStyle = " SOLID "
	card.BackgroundImageURL = " /uploads/2026/09/card-background.PNG?version=2 "
	card.BackgroundImageMode = " CONTAIN "
	card.IconURL = "https://cdn.example.test/card-icon.webp"
	card.Brand = domain.HomeTransportCardLabel{Enabled: false, Text: " ГородКарта ", Color: " #fedcba "}
	card.Title = domain.HomeTransportCardLabel{Enabled: true, Text: " Карта пассажира ", Color: "#ABCDEF"}
	card.Number = domain.HomeTransportCardLabel{Enabled: false, Text: " •••• 2026 ", Color: "#112233"}
	card.Region = domain.HomeTransportCardLabel{Enabled: true, Text: " Самарская область ", Color: "#445566"}
	card.Ticket = domain.HomeTransportCardLabel{Enabled: false, Text: " Проездной ", Color: "#778899"}

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		HomeTransportCard: card,
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.HomeTransportCard.BackgroundColor != "#123ABC" ||
		saved.HomeTransportCard.BackgroundStyle != "solid" ||
		saved.HomeTransportCard.BackgroundImageURL != "/uploads/2026/09/card-background.PNG?version=2" ||
		saved.HomeTransportCard.BackgroundImageMode != "contain" ||
		saved.HomeTransportCard.IconURL != "https://cdn.example.test/card-icon.webp" {
		t.Fatalf("saved visual settings = %#v", saved.HomeTransportCard)
	}
	if saved.HomeTransportCard.Brand.Enabled || saved.HomeTransportCard.Brand.Text != "ГородКарта" ||
		saved.HomeTransportCard.Brand.Color != "#FEDCBA" || !saved.HomeTransportCard.Title.Enabled ||
		saved.HomeTransportCard.Title.Text != "Карта пассажира" || saved.HomeTransportCard.Title.Color != "#ABCDEF" ||
		saved.HomeTransportCard.Number.Enabled || saved.HomeTransportCard.Number.Text != "•••• 2026" ||
		saved.HomeTransportCard.Number.Color != "#112233" || !saved.HomeTransportCard.Region.Enabled ||
		saved.HomeTransportCard.Region.Text != "Самарская область" || saved.HomeTransportCard.Region.Color != "#445566" ||
		saved.HomeTransportCard.Ticket.Enabled || saved.HomeTransportCard.Ticket.Text != "Проездной" ||
		saved.HomeTransportCard.Ticket.Color != "#778899" {
		t.Fatalf("saved label settings = %#v", saved.HomeTransportCard)
	}
	_, _, _, publicCard, err := settings.Public(context.Background())
	if err != nil || publicCard.BackgroundImageURL != saved.HomeTransportCard.BackgroundImageURL ||
		publicCard.Number.Text != "•••• 2026" || publicCard.Ticket.Color != "#778899" {
		t.Fatalf("Public() card = %#v, %v", publicCard, err)
	}
	if repository.saveCalls != 1 || len(audit.entries) != 1 ||
		audit.entries[0].Metadata["home_transport_card"] != "updated" {
		t.Fatalf("save calls = %d, audit = %#v", repository.saveCalls, audit.entries)
	}
}

func TestSiteSettingsHomepageTransportCardVisibilityIsIndependent(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})
	card := DefaultHomeTransportCard()
	card.Title.Enabled = false
	card.Ticket.Enabled = false

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{HomeTransportCard: card}, "")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.HomeTransportCard.Title.Enabled || saved.HomeTransportCard.Ticket.Enabled ||
		!saved.HomeTransportCard.Brand.Enabled || !saved.HomeTransportCard.Number.Enabled ||
		!saved.HomeTransportCard.Region.Enabled {
		t.Fatalf("independent label visibility = %#v", saved.HomeTransportCard)
	}
}

func TestSiteSettingsRejectsUnsafeHomepageImagesAndInvalidColors(t *testing.T) {
	for _, test := range []struct {
		name  string
		field string
		edit  func(*domain.HomeTransportCardSettings)
	}{
		{"unsafe background URL", "home_card_background_image_url", func(card *domain.HomeTransportCardSettings) { card.BackgroundImageURL = "javascript:alert(1).png" }},
		{"insecure icon URL", "home_card_icon_url", func(card *domain.HomeTransportCardSettings) { card.IconURL = "http://example.test/icon.png" }},
		{"unsupported background type", "home_card_background_image_url", func(card *domain.HomeTransportCardSettings) { card.BackgroundImageURL = "/uploads/card.svg" }},
		{"invalid background color", "home_card_background_color", func(card *domain.HomeTransportCardSettings) { card.BackgroundColor = "red" }},
		{"invalid background style", "home_card_background_style", func(card *domain.HomeTransportCardSettings) { card.BackgroundStyle = "url(css)" }},
		{"invalid label color", "home_card_number_color", func(card *domain.HomeTransportCardSettings) { card.Number.Color = "rgb(1,2,3)" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			repository := &siteSettingsRepositoryFake{}
			settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})
			card := DefaultHomeTransportCard()
			test.edit(&card)
			_, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{HomeTransportCard: card}, "")
			if !catalogValidationContains(err, test.field) {
				t.Fatalf("Save() error = %v, want %s validation", err, test.field)
			}
			if repository.saveCalls != 0 {
				t.Fatalf("invalid settings reached repository %d times", repository.saveCalls)
			}
		})
	}
}

func TestSiteSettingsClearingHomepageImagesRestoresBuiltInFallbacks(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})
	card := DefaultHomeTransportCard()
	card.BackgroundImageURL = "  "
	card.IconURL = "\t"

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{HomeTransportCard: card}, "")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	_, _, _, publicCard, err := settings.Public(context.Background())
	if err != nil || saved.HomeTransportCard.BackgroundImageURL != "" || saved.HomeTransportCard.IconURL != "" ||
		publicCard.BackgroundColor != DefaultHomeCardBackgroundColor {
		t.Fatalf("cleared card = %#v, public = %#v, %v", saved.HomeTransportCard, publicCard, err)
	}

	repository.settings.HomeTransportCard.IconURL = "//unsafe.example/icon.png"
	_, _, _, publicCard, err = settings.Public(context.Background())
	if err == nil || publicCard.IconURL != "" || publicCard.BackgroundColor != DefaultHomeCardBackgroundColor ||
		publicCard.Number.Text != DefaultHomeTransportCard().Number.Text {
		t.Fatalf("invalid persisted icon fallback = %#v, %v", publicCard, err)
	}
}

func TestSiteSettingsBrandingFallsBackOnLookupAndPersistedValidationFailure(t *testing.T) {
	repository := &siteSettingsRepositoryFake{loadErr: errors.New("database unavailable")}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	branding, err := settings.Branding(context.Background())
	if err == nil || branding != DefaultSiteBranding() {
		t.Fatalf("lookup failure Branding() = %#v, %v", branding, err)
	}

	repository.loadErr = nil
	repository.settings.LogoURL = "javascript:alert(1).svg"
	branding, err = settings.Branding(context.Background())
	if err == nil || branding != DefaultSiteBranding() {
		t.Fatalf("invalid persisted Branding() = %#v, %v", branding, err)
	}

	repository.settings.LogoURL = ""
	repository.settings.BrandShortName = strings.Repeat("x", 101)
	branding, err = settings.Branding(context.Background())
	if err == nil || branding != DefaultSiteBranding() {
		t.Fatalf("invalid persisted brand name Branding() = %#v, %v", branding, err)
	}
}

func TestSiteSettingsSaveNormalizesValidLogoAndAudits(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	audit := &siteSettingsAuditFake{}
	settings := newSiteSettingsForTest(repository, audit)

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		LogoURL:        "  /uploads/2026/09/logo.PNG?version=2  ",
		BrandShortName: "  ОТК Плюс  ", BrandFullName: "  Карта для городских поездок  ",
		SupportPhone: "  +7 (846) 207-31-68  ", SupportEmail: "  HELP@EXAMPLE.TEST ",
		SupportText: "  Пн–Пт 09:00–18:00  ",
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.LogoURL != "/uploads/2026/09/logo.PNG?version=2" || repository.saveCalls != 1 {
		t.Fatalf("saved settings = %#v, calls = %d", saved, repository.saveCalls)
	}
	branding, contacts, footer, _, err := settings.Public(context.Background())
	if err != nil {
		t.Fatalf("Public() error = %v", err)
	}
	if branding.LogoURL != saved.LogoURL || branding.FaviconMIME != "image/png" || !branding.LogoConfigured {
		t.Fatalf("configured branding = %#v", branding)
	}
	if branding.ShortName != "ОТК Плюс" || branding.FullName != "Карта для городских поездок" {
		t.Fatalf("configured brand names = %#v", branding)
	}
	if contacts.SupportPhone != "+7 (846) 207-31-68" || contacts.PhoneDial != "+78462073168" ||
		contacts.SupportEmail != "help@example.test" || contacts.SupportText != "Пн–Пт 09:00–18:00" {
		t.Fatalf("configured contacts = %#v", contacts)
	}
	if footer != DefaultSiteFooter() {
		t.Fatalf("default footer = %#v", footer)
	}
	if len(audit.entries) != 1 || audit.entries[0].Entity != "site_settings" ||
		audit.entries[0].Metadata["logo"] != "configured" ||
		audit.entries[0].Metadata["brand_names"] != "updated" ||
		audit.entries[0].Metadata["support_contacts"] != "updated" {
		t.Fatalf("audit entries = %#v", audit.entries)
	}
}

func TestSiteSettingsUsesBrandNameDefaultsWhenTheyAreCleared(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		BrandShortName: " ", BrandFullName: "\t",
	}, "")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.BrandShortName != DefaultBrandShortName || saved.BrandFullName != DefaultBrandFullName {
		t.Fatalf("cleared brand names = %#v", saved)
	}
}

func TestSiteSettingsRejectsOversizedBrandNames(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	_, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		BrandShortName: strings.Repeat("x", 101), BrandFullName: strings.Repeat("x", 301),
	}, "")
	for _, field := range []string{"brand_short_name", "brand_full_name"} {
		if !catalogValidationContains(err, field) {
			t.Errorf("Save() error = %v, want %s validation", err, field)
		}
	}
	if repository.saveCalls != 0 {
		t.Fatalf("invalid brand settings reached repository %d times", repository.saveCalls)
	}
}

func TestSiteSettingsRejectsInvalidSupportContacts(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	_, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		SupportPhone: "call-me", SupportEmail: "not-an-email",
		SupportText: strings.Repeat("x", 501),
	}, "")
	for _, field := range []string{"support_phone", "support_email", "support_text"} {
		if !catalogValidationContains(err, field) {
			t.Errorf("Save() error = %v, want %s validation", err, field)
		}
	}
	if repository.saveCalls != 0 {
		t.Fatalf("invalid support settings reached repository %d times", repository.saveCalls)
	}
}

func TestSiteSettingsPublicFallsBackFromInvalidPersistedContacts(t *testing.T) {
	repository := &siteSettingsRepositoryFake{settings: domain.SiteSettings{
		LogoURL: "/uploads/logo.svg", SupportPhone: "invalid",
		SupportEmail: "invalid", SupportText: "Работаем",
	}}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	branding, contacts, footer, _, err := settings.Public(context.Background())
	if err == nil {
		t.Fatal("Public() error = nil, want persisted contact validation error")
	}
	if branding.LogoURL != "/uploads/logo.svg" || contacts != DefaultSiteContacts() || footer != DefaultSiteFooter() {
		t.Fatalf("Public() = %#v, %#v, %#v, want valid branding and default public content", branding, contacts, footer)
	}
	branding, err = settings.Branding(context.Background())
	if err != nil || branding.LogoURL != "/uploads/logo.svg" {
		t.Fatalf("Branding() = %#v, %v, want contact-independent branding", branding, err)
	}
}

func TestSiteSettingsSavesFooterContentAndFallsBackFromInvalidPersistedValues(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	audit := &siteSettingsAuditFake{}
	settings := newSiteSettingsForTest(repository, audit)

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		FooterCompanyName: "  ООО «Тестовый оператор»  ",
		FooterDescription: "  Оплата проезда для пассажиров.  ",
		FooterAddress:     "  Самара, ул. Тестовая, д. 1  ",
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.FooterCompanyName != "ООО «Тестовый оператор»" ||
		saved.FooterDescription != "Оплата проезда для пассажиров." ||
		saved.FooterAddress != "Самара, ул. Тестовая, д. 1" {
		t.Fatalf("saved footer = %#v", saved)
	}
	_, _, footer, _, err := settings.Public(context.Background())
	if err != nil || footer.CompanyName != saved.FooterCompanyName || footer.Address != saved.FooterAddress {
		t.Fatalf("Public() footer = %#v, %v", footer, err)
	}
	if audit.entries[0].Metadata["footer_content"] != "updated" {
		t.Fatalf("audit metadata = %#v", audit.entries[0].Metadata)
	}

	repository.settings.FooterDescription = strings.Repeat("x", 601)
	_, contacts, footer, _, err := settings.Public(context.Background())
	if err == nil || contacts != DefaultSiteContacts() || footer != DefaultSiteFooter() {
		t.Fatalf("invalid persisted footer Public() = %#v, %#v, %v", contacts, footer, err)
	}
}

func TestSiteSettingsRejectsOversizedFooterContent(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	settings := newSiteSettingsForTest(repository, &siteSettingsAuditFake{})

	_, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		FooterCompanyName: strings.Repeat("x", 301),
		FooterDescription: strings.Repeat("x", 601),
		FooterAddress:     strings.Repeat("x", 501),
	}, "")
	for _, field := range []string{"footer_company_name", "footer_description", "footer_address"} {
		if !catalogValidationContains(err, field) {
			t.Errorf("Save() error = %v, want %s validation", err, field)
		}
	}
	if repository.saveCalls != 0 {
		t.Fatalf("invalid footer settings reached repository %d times", repository.saveCalls)
	}
}

func TestSiteSettingsSaveClearsLogoAndRejectsUnsafeValues(t *testing.T) {
	repository := &siteSettingsRepositoryFake{settings: domain.SiteSettings{LogoURL: "/uploads/logo.webp"}}
	audit := &siteSettingsAuditFake{}
	settings := newSiteSettingsForTest(repository, audit)

	for _, unsafe := range []string{
		"http://example.test/logo.svg",
		"//example.test/logo.png",
		"javascript:alert(1).svg",
		"/uploads/logo.pdf",
	} {
		if _, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{LogoURL: unsafe}, ""); err == nil {
			t.Errorf("Save(%q) succeeded, want validation error", unsafe)
		}
	}
	if repository.saveCalls != 0 {
		t.Fatalf("invalid saves reached repository %d times", repository.saveCalls)
	}

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{LogoURL: "  "}, "")
	if err != nil {
		t.Fatalf("clear Save() error = %v", err)
	}
	if saved.LogoURL != "" || repository.saveCalls != 1 || audit.entries[0].Metadata["logo"] != "default" {
		t.Fatalf("cleared settings = %#v, audit = %#v", saved, audit.entries)
	}
}

func TestSiteSettingsRequiresAdministrator(t *testing.T) {
	settings := newSiteSettingsForTest(&siteSettingsRepositoryFake{}, &siteSettingsAuditFake{})
	editor := domain.User{Role: domain.RoleEditor}
	if _, err := settings.Settings(context.Background(), editor); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Settings() error = %v, want ErrForbidden", err)
	}
	if _, err := settings.Save(context.Background(), editor, domain.SiteSettings{}, ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Save() error = %v, want ErrForbidden", err)
	}
}

func newSiteSettingsForTest(repository *siteSettingsRepositoryFake, audit *siteSettingsAuditFake) *SiteSettings {
	return NewSiteSettings(repository, audit, siteSettingsClock{})
}

func siteSettingsAdmin() domain.User {
	return domain.User{ID: "00000000-0000-0000-0000-000000000001", Role: domain.RoleAdmin}
}

type siteSettingsRepositoryFake struct {
	settings  domain.SiteSettings
	loadErr   error
	saveErr   error
	saveCalls int
}

func (r *siteSettingsRepositoryFake) SiteSettings(context.Context) (domain.SiteSettings, error) {
	if r.loadErr != nil {
		return domain.SiteSettings{}, r.loadErr
	}
	return r.settings, nil
}

func (r *siteSettingsRepositoryFake) SaveSiteSettings(_ context.Context, settings domain.SiteSettings) (domain.SiteSettings, error) {
	r.saveCalls++
	if r.saveErr != nil {
		return domain.SiteSettings{}, r.saveErr
	}
	settings.UpdatedAt = time.Date(2026, time.September, 4, 12, 1, 0, 0, time.UTC)
	r.settings = settings
	return settings, nil
}

type siteSettingsAuditFake struct {
	entries []domain.AuditEntry
}

func (a *siteSettingsAuditFake) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

func (*siteSettingsAuditFake) ListAudit(context.Context, int) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*siteSettingsAuditFake) CountAudit(context.Context, domain.AuditListFilter) (int, error) {
	return 0, nil
}

func (*siteSettingsAuditFake) ListAuditPage(context.Context, domain.AuditListFilter, int, int) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*siteSettingsAuditFake) ListAuditByActor(context.Context, string, int, string, bool) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*siteSettingsAuditFake) ListAuditActionsByActor(context.Context, string) ([]string, error) {
	return nil, nil
}

func (*siteSettingsAuditFake) AuditSummaryByActor(context.Context, string) (domain.UserAuditSummary, error) {
	return domain.UserAuditSummary{}, nil
}

type siteSettingsClock struct{}

func (siteSettingsClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
