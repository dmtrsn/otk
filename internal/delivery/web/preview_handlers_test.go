package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
	"github.com/sotk/site/internal/platform/security"
)

func TestEditorCanPreviewSavedUnpublishedPageWithoutPublishingIt(t *testing.T) {
	server, repository := newPreviewWebServer(t)
	editor := previewEditor()

	response := previewRequestFor(t, server, "/admin/pages/page-draft/preview", editor)
	if response.Code != http.StatusOK {
		t.Fatalf("editor preview status = %d, body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Черновая страница", `<p>Безопасный <a href="/contacts">текст</a>`,
		`href="https://example.test/draft-page"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("preview does not render %q: %s", expected, body)
		}
	}
	for _, forbidden := range []string{"alert(1)", `href="javascript:`, `onclick="`} {
		if strings.Contains(body, forbidden) {
			t.Errorf("preview retained unsafe rich content %q: %s", forbidden, body)
		}
	}
	if repository.pageSaveCalls != 0 || repository.newsSaveCalls != 0 || repository.pages["page-draft"].Published {
		t.Fatalf("preview changed persistence or publication state: saves page=%d news=%d page=%#v",
			repository.pageSaveCalls, repository.newsSaveCalls, repository.pages["page-draft"])
	}

	publicResponse := previewRequestFor(t, server, "/draft-page", nil)
	if publicResponse.Code != http.StatusNotFound {
		t.Fatalf("anonymous draft page status = %d, want 404; body = %s", publicResponse.Code, publicResponse.Body.String())
	}
}

func TestEditorCanPreviewSavedUnpublishedNewsWhilePublicRouteStaysPrivate(t *testing.T) {
	server, repository := newPreviewWebServer(t)

	response := previewRequestFor(t, server, "/admin/news/news-draft/preview", previewEditor())
	if response.Code != http.StatusOK {
		t.Fatalf("editor news preview status = %d, body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{"Черновая новость", "Анонс черновика", `<article class="prose">`} {
		if !strings.Contains(body, expected) {
			t.Errorf("news preview does not use the public detail renderer for %q: %s", expected, body)
		}
	}
	if repository.newsSaveCalls != 0 || repository.news["news-draft"].Published {
		t.Fatalf("news preview changed persistence or publication state: saves=%d item=%#v", repository.newsSaveCalls, repository.news["news-draft"])
	}

	publicResponse := previewRequestFor(t, server, "/news/draft-news", nil)
	if publicResponse.Code != http.StatusNotFound {
		t.Fatalf("anonymous draft news status = %d, want 404; body = %s", publicResponse.Code, publicResponse.Body.String())
	}

	publishedResponse := previewRequestFor(t, server, "/news/published-news", nil)
	if publishedResponse.Code != http.StatusOK || !strings.Contains(publishedResponse.Body.String(), "Опубликованная новость") {
		t.Fatalf("published public news changed: status=%d body=%s", publishedResponse.Code, publishedResponse.Body.String())
	}
}

func TestPagePreviewUsesSpecialPublicRenderer(t *testing.T) {
	server, _ := newPreviewWebServer(t)

	response := previewRequestFor(t, server, "/admin/pages/page-cards/preview", previewEditor())
	if response.Code != http.StatusOK {
		t.Fatalf("cards preview status = %d, body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{"page-hero-cards", "Черновой вид карт", "Тестовая карта", "<strong>Описание</strong>"} {
		if !strings.Contains(body, expected) {
			t.Errorf("cards preview does not use the public cards renderer for %q: %s", expected, body)
		}
	}

	publicResponse := previewRequestFor(t, server, "/cards", nil)
	if publicResponse.Code != http.StatusNotFound {
		t.Fatalf("anonymous draft cards page status = %d, want 404; body = %s", publicResponse.Code, publicResponse.Body.String())
	}
}

func TestPreviewRequiresAnEditorAndReportsInvalidTargets(t *testing.T) {
	server, _ := newPreviewWebServer(t)

	anonymous := previewRequestFor(t, server, "/admin/pages/page-draft/preview", nil)
	if anonymous.Code != http.StatusSeeOther || anonymous.Header().Get("Location") != "/login?status=auth-required" {
		t.Fatalf("anonymous preview response = status %d, location %q", anonymous.Code, anonymous.Header().Get("Location"))
	}

	visitor := &domain.User{ID: "visitor", Login: "visitor", Role: domain.RoleUser, Active: true}
	forbidden := previewRequestFor(t, server, "/admin/news/news-draft/preview", visitor)
	if forbidden.Code != http.StatusForbidden || !strings.Contains(forbidden.Body.String(), "Доступ ограничен") {
		t.Fatalf("non-editor preview response = status %d, body %s", forbidden.Code, forbidden.Body.String())
	}

	notFound := previewRequestFor(t, server, "/admin/pages/missing/preview", previewEditor())
	if notFound.Code != http.StatusNotFound || !strings.Contains(notFound.Body.String(), "Страница не найдена") {
		t.Fatalf("missing preview response = status %d, body %s", notFound.Code, notFound.Body.String())
	}

	navigationOnly := previewRequestFor(t, server, "/admin/pages/page-news/preview", previewEditor())
	if navigationOnly.Code != http.StatusUnprocessableEntity || !strings.Contains(navigationOnly.Body.String(), "используется для навигации") {
		t.Fatalf("navigation-only preview response = status %d, body %s", navigationOnly.Code, navigationOnly.Body.String())
	}
}

func TestPreviewControlsUseAuthorizedSavedContentRoutes(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		CSRF: "token", User: previewEditor(), Form: map[string]string{}, Errors: map[string]string{},
		EditPage: domain.Page{ID: "page-id", Slug: "draft-page", Title: "Страница"},
		EditNews: domain.NewsItem{ID: "news-id", Slug: "draft-news", Title: "Новость", PublishedAt: time.Now()},
	}
	for _, templateName := range []string{"admin-page-form", "admin-news-form"} {
		response := httptest.NewRecorder()
		if err := renderer.Render(response, http.StatusOK, templateName, data); err != nil {
			t.Fatalf("render %s: %v", templateName, err)
		}
		body := response.Body.String()
		var expected string
		if templateName == "admin-page-form" {
			expected = `href="/admin/pages/page-id/preview"`
		} else {
			expected = `href="/admin/news/news-id/preview"`
		}
		if !strings.Contains(body, expected) || !strings.Contains(body, `target="_blank" rel="noopener noreferrer"`) {
			t.Errorf("%s preview link is not a safe authorized route: %s", templateName, body)
		}
	}

	data.EditPage.Slug = "news"
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "admin-page-form", data); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(response.Body.String(), "/admin/pages/page-id/preview") {
		t.Error("navigation-only news Page still exposes a misleading Preview action")
	}
}

func previewRequestFor(t *testing.T, server *Server, target string, user *domain.User) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, target, nil)
	if user != nil {
		request = request.WithContext(context.WithValue(request.Context(), userContextKey, user))
	}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	return response
}

func newPreviewWebServer(t *testing.T) (*Server, *previewContentRepository) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := &previewContentRepository{
		pages: map[string]domain.Page{
			"page-draft": {
				ID: "page-draft", Slug: "draft-page", Title: "Черновая страница", Published: false,
				BodyHTML: `<p onclick="alert(1)">Безопасный <a href="/contacts">текст</a><script>alert(1)</script><a href="javascript:alert(1)">опасно</a></p>`,
			},
			"page-cards": {ID: "page-cards", Slug: "cards", Title: "Черновой вид карт", Lead: "Выберите карту", Published: false},
			"page-news":  {ID: "page-news", Slug: "news", Title: "Новости", Published: true},
		},
		news: map[string]domain.NewsItem{
			"news-draft": {
				ID: "news-draft", Slug: "draft-news", Title: "Черновая новость", Excerpt: "Анонс черновика",
				BodyHTML: `<p>Полный <strong>текст</strong></p>`, Published: false, PublishedAt: time.Date(2026, 9, 9, 12, 0, 0, 0, time.UTC),
			},
			"news-published": {
				ID: "news-published", Slug: "published-news", Title: "Опубликованная новость", Excerpt: "Публичный анонс",
				BodyHTML: `<p>Публичный текст</p>`, Published: true, PublishedAt: time.Date(2026, 9, 8, 12, 0, 0, 0, time.UTC),
			},
		},
		products: []domain.CardProduct{{
			ID: "product", Name: "Тестовая карта", City: "Самара", Audience: "Для всех",
			Description: `<p><strong>Описание</strong></p>`, Published: true,
		}},
	}
	references := &previewReferenceRepository{cities: []domain.City{{ID: "samara", Name: "Самара", Enabled: true}}}
	return &Server{
		config:     ServerConfig{PublicURL: "https://example.test", CookieName: "session", MaxBodyBytes: 1 << 20},
		logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:     renderer,
		auth:       &service.Auth{},
		content:    service.NewContent(repository, nil, nil, security.HTMLCleaner{}, nil),
		references: service.NewReferences(references, nil, nil),
		limiter:    newRateLimiter(),
	}, repository
}

func previewEditor() *domain.User {
	return &domain.User{ID: "editor", Login: "editor", Role: domain.RoleEditor, Active: true}
}

type previewContentRepository struct {
	ports.ContentRepository
	pages         map[string]domain.Page
	news          map[string]domain.NewsItem
	products      []domain.CardProduct
	pageSaveCalls int
	newsSaveCalls int
}

func (r *previewContentRepository) PageByID(_ context.Context, id string) (domain.Page, error) {
	page, ok := r.pages[id]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, nil
}

func (r *previewContentRepository) PageBySlug(_ context.Context, slug string, includeDraft bool) (domain.Page, error) {
	for _, page := range r.pages {
		if page.Slug == slug && (page.Published || includeDraft) {
			return page, nil
		}
	}
	return domain.Page{}, domain.ErrNotFound
}

func (r *previewContentRepository) NewsByID(_ context.Context, id string) (domain.NewsItem, error) {
	item, ok := r.news[id]
	if !ok {
		return domain.NewsItem{}, domain.ErrNotFound
	}
	return item, nil
}

func (r *previewContentRepository) NewsBySlug(_ context.Context, slug string, includeDraft bool) (domain.NewsItem, error) {
	for _, item := range r.news {
		if item.Slug == slug && (item.Published || includeDraft) {
			return item, nil
		}
	}
	return domain.NewsItem{}, domain.ErrNotFound
}

func (r *previewContentRepository) ListCardProducts(context.Context, string) ([]domain.CardProduct, error) {
	return append([]domain.CardProduct(nil), r.products...), nil
}

func (r *previewContentRepository) SavePage(_ context.Context, page domain.Page) (domain.Page, error) {
	r.pageSaveCalls++
	return page, nil
}

func (r *previewContentRepository) SaveNews(_ context.Context, item domain.NewsItem) (domain.NewsItem, error) {
	r.newsSaveCalls++
	return item, nil
}

type previewReferenceRepository struct {
	ports.ReferenceRepository
	cities []domain.City
}

func (r *previewReferenceRepository) ListCities(context.Context, bool) ([]domain.City, error) {
	return append([]domain.City(nil), r.cities...), nil
}
