package service

import (
	"context"
	"errors"
	"net/url"
	"path"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

const (
	DefaultSiteLogoURL    = "/static/img/logo.svg"
	DefaultSiteFaviconURL = "/static/img/favicon.svg"
)

type SiteSettings struct {
	repository ports.SiteSettingsRepository
	audit      ports.AuditRepository
	clock      ports.Clock
}

func NewSiteSettings(
	repository ports.SiteSettingsRepository,
	audit ports.AuditRepository,
	clock ports.Clock,
) *SiteSettings {
	return &SiteSettings{repository: repository, audit: audit, clock: clock}
}

// Settings returns the persisted CMS values. A missing singleton row is
// equivalent to empty settings so the admin recovery surface stays usable.
func (s *SiteSettings) Settings(
	ctx context.Context,
	actor domain.User,
) (domain.SiteSettings, error) {
	if !actor.Role.IsAdmin() {
		return domain.SiteSettings{}, domain.ErrForbidden
	}
	settings, err := s.repository.SiteSettings(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.SiteSettings{}, nil
	}
	return settings, err
}

// Branding resolves persisted settings into safe values for shared layout
// rendering. It always returns the built-in brand as its value on lookup or
// validation failure; callers may log the accompanying error.
func (s *SiteSettings) Branding(ctx context.Context) (domain.SiteBranding, error) {
	settings, err := s.repository.SiteSettings(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return DefaultSiteBranding(), nil
	}
	if err != nil {
		return DefaultSiteBranding(), err
	}
	branding, validation := siteBranding(settings.LogoURL)
	if len(validation) > 0 {
		return DefaultSiteBranding(), validation
	}
	return branding, nil
}

func (s *SiteSettings) Save(
	ctx context.Context,
	actor domain.User,
	settings domain.SiteSettings,
	ip string,
) (domain.SiteSettings, error) {
	if !actor.Role.IsAdmin() {
		return settings, domain.ErrForbidden
	}
	settings.LogoURL = strings.TrimSpace(settings.LogoURL)
	if _, validation := siteBranding(settings.LogoURL); len(validation) > 0 {
		return settings, validation
	}
	settings.UpdatedBy = actor.ID
	saved, err := s.repository.SaveSiteSettings(ctx, settings)
	if err != nil {
		return settings, err
	}
	logoState := "default"
	if saved.LogoURL != "" {
		logoState = "configured"
	}
	_ = s.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "update", Entity: "site_settings", EntityID: "singleton",
		Metadata: map[string]string{"logo": logoState}, IP: ip, CreatedAt: s.clock.Now(),
	})
	return saved, nil
}

func DefaultSiteBranding() domain.SiteBranding {
	return domain.SiteBranding{
		LogoURL: DefaultSiteLogoURL, FaviconURL: DefaultSiteFaviconURL,
		FaviconMIME: "image/svg+xml",
	}
}

func siteBranding(value string) (domain.SiteBranding, domain.ValidationErrors) {
	value = strings.TrimSpace(value)
	if value == "" {
		return DefaultSiteBranding(), nil
	}
	if len(value) > 2000 || !safeCatalogURL(value) {
		return domain.SiteBranding{}, domain.ValidationErrors{{
			Field: "logo_url", Message: "Укажите внутренний путь или HTTPS-адрес изображения",
		}}
	}
	mimeType := logoMIMEType(value)
	if mimeType == "" {
		return domain.SiteBranding{}, domain.ValidationErrors{{
			Field: "logo_url", Message: "Используйте SVG, PNG, JPG, WebP, GIF или ICO",
		}}
	}
	return domain.SiteBranding{
		LogoURL: value, FaviconURL: value, FaviconMIME: mimeType, LogoConfigured: true,
	}, nil
}

func logoMIMEType(value string) string {
	parsed, err := url.Parse(value)
	if err != nil {
		return ""
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".ico":
		return "image/x-icon"
	default:
		return ""
	}
}
