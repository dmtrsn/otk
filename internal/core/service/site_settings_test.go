package service

import (
	"context"
	"errors"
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
	if adminValues.LogoURL != "" {
		t.Fatalf("Settings() logo = %q, want empty persisted value", adminValues.LogoURL)
	}

	branding, err := settings.Branding(context.Background())
	if err != nil {
		t.Fatalf("Branding() error = %v", err)
	}
	if branding.LogoURL != DefaultSiteLogoURL || branding.FaviconURL != DefaultSiteFaviconURL || branding.LogoConfigured {
		t.Fatalf("Branding() = %#v, want built-in defaults", branding)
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
}

func TestSiteSettingsSaveNormalizesValidLogoAndAudits(t *testing.T) {
	repository := &siteSettingsRepositoryFake{}
	audit := &siteSettingsAuditFake{}
	settings := newSiteSettingsForTest(repository, audit)

	saved, err := settings.Save(context.Background(), siteSettingsAdmin(), domain.SiteSettings{
		LogoURL: "  /uploads/2026/09/logo.PNG?version=2  ",
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.LogoURL != "/uploads/2026/09/logo.PNG?version=2" || repository.saveCalls != 1 {
		t.Fatalf("saved settings = %#v, calls = %d", saved, repository.saveCalls)
	}
	branding, err := settings.Branding(context.Background())
	if err != nil {
		t.Fatalf("Branding() error = %v", err)
	}
	if branding.LogoURL != saved.LogoURL || branding.FaviconMIME != "image/png" || !branding.LogoConfigured {
		t.Fatalf("configured branding = %#v", branding)
	}
	if len(audit.entries) != 1 || audit.entries[0].Entity != "site_settings" || audit.entries[0].Metadata["logo"] != "configured" {
		t.Fatalf("audit entries = %#v", audit.entries)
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
