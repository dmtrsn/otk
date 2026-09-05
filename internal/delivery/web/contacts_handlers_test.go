package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
)

func TestContactsRendersConfiguredSupportAndSelectedOfficeMap(t *testing.T) {
	settingsRepository := &siteSettingsWebRepository{settings: domain.SiteSettings{
		SupportPhone: "+7 (846) 111-22-33", SupportEmail: "support@example.test",
		SupportText: "По будням 09:00–18:00",
	}}
	contentRepository := contactsContentRepository{offices: []domain.Office{
		{
			ID: "office-one", City: "Самара", Name: "Первый офис", Address: "ул. Первая, 1",
			Phone: "+7 (846) 111-11-11", Email: "one@example.test",
			WorkingTime: "Пн–Пт", Latitude: 53.1851, Longitude: 50.0867,
		},
		{
			ID: "office-two", City: "Тольятти", Name: "Второй офис", Address: "ул. Вторая, 2",
			Phone: "+7 (8482) 22-22-22", Email: "two@example.test",
			WorkingTime: "Ежедневно", Latitude: 53.5078, Longitude: 49.4204,
		},
	}}
	audit := &siteSettingsWebAudit{}
	clock := siteSettingsWebClock{}
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{
		config: ServerConfig{PublicURL: "https://example.test", CookieName: "session", MaxBodyBytes: 1 << 20},
		logger: slog.New(slog.NewTextHandler(io.Discard, nil)), render: renderer,
		auth: &service.Auth{}, content: service.NewContent(contentRepository, nil, audit, nil, clock),
		settings: service.NewSiteSettings(settingsRepository, audit, clock), limiter: newRateLimiter(),
	}

	request := httptest.NewRequest(http.MethodGet, "/contacts?office=office-two", nil)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /contacts status = %d; body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		`href="tel:&#43;78461112233"`, "&#43;7 (846) 111-22-33",
		`href="mailto:support@example.test"`, "По будням 09:00–18:00",
		`href="tel:&#43;78461111111"`, `href="mailto:one@example.test"`,
		`office=office-one#offices-map`, `office=office-two#offices-map`,
		"Второй офис на карте", "Координаты: 53.507800, 49.420400",
		"49.420400%2C53.507800", "50.086700%2C53.185100",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("contacts body does not contain %q", expected)
		}
	}
	for _, forbidden := range []string{
		"mode=search", "ОТК Самара", "50.100193", "53.195878",
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("contacts body contains legacy value %q", forbidden)
		}
	}
	policy := response.Header().Get("Content-Security-Policy")
	if !strings.Contains(policy, "frame-src https://yandex.ru https://yandex.com") ||
		strings.Contains(policy, "frame-src *") {
		t.Fatalf("map CSP is not intentionally restricted: %q", policy)
	}
}

type contactsContentRepository struct {
	ports.ContentRepository
	offices []domain.Office
}

func (contactsContentRepository) Menu(context.Context) ([]domain.Page, error) { return nil, nil }

func (contactsContentRepository) PageBySlug(_ context.Context, slug string, _ bool) (domain.Page, error) {
	if slug != "contacts" {
		return domain.Page{}, domain.ErrNotFound
	}
	return domain.Page{Slug: slug, Title: "Контакты", Lead: "Свяжитесь с нами"}, nil
}

func (repository contactsContentRepository) ListOffices(context.Context) ([]domain.Office, error) {
	return append([]domain.Office(nil), repository.offices...), nil
}
