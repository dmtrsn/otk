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

const (
	previewDraftPageID     = "11111111-1111-4111-8111-111111111111"
	previewCardsPageID     = "22222222-2222-4222-8222-222222222222"
	previewNewsPageID      = "33333333-3333-4333-8333-333333333333"
	previewDraftNewsID     = "44444444-4444-4444-8444-444444444444"
	previewPublishedNewsID = "55555555-5555-4555-8555-555555555555"
	previewMissingID       = "99999999-9999-4999-8999-999999999999"
)

func TestEditorCanPreviewSavedUnpublishedPageWithoutPublishingIt(t *testing.T) {
	server, repository := newPreviewWebServer(t)
	editor := previewEditor()

	response := previewRequestFor(t, server, "/admin/pages/"+previewDraftPageID+"/preview", editor)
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
	if repository.pageSaveCalls != 0 || repository.newsSaveCalls != 0 || repository.pages[previewDraftPageID].Published {
		t.Fatalf("preview changed persistence or publication state: saves page=%d news=%d page=%#v",
			repository.pageSaveCalls, repository.newsSaveCalls, repository.pages[previewDraftPageID])
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("page preview cache policy = %q, want no-store", response.Header().Get("Cache-Control"))
	}

	publicResponse := previewRequestFor(t, server, "/draft-page", nil)
	if publicResponse.Code != http.StatusNotFound {
		t.Fatalf("anonymous draft page status = %d, want 404; body = %s", publicResponse.Code, publicResponse.Body.String())
	}
}

func TestEditorCanPreviewSavedUnpublishedNewsWhilePublicRouteStaysPrivate(t *testing.T) {
	server, repository := newPreviewWebServer(t)

	response := previewRequestFor(t, server, "/admin/news/"+previewDraftNewsID+"/preview", previewEditor())
	if response.Code != http.StatusOK {
		t.Fatalf("editor news preview status = %d, body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{"Черновая новость", "Анонс черновика", `<article class="prose">`} {
		if !strings.Contains(body, expected) {
			t.Errorf("news preview does not use the public detail renderer for %q: %s", expected, body)
		}
	}
	if repository.newsSaveCalls != 0 || repository.news[previewDraftNewsID].Published {
		t.Fatalf("news preview changed persistence or publication state: saves=%d item=%#v", repository.newsSaveCalls, repository.news[previewDraftNewsID])
	}
	if response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("news preview cache policy = %q, want no-store", response.Header().Get("Cache-Control"))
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

	response := previewRequestFor(t, server, "/admin/pages/"+previewCardsPageID+"/preview", previewEditor())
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
	server, repository := newPreviewWebServer(t)

	anonymous := previewRequestFor(t, server, "/admin/pages/"+previewDraftPageID+"/preview", nil)
	if anonymous.Code != http.StatusSeeOther || anonymous.Header().Get("Location") != "/login?status=auth-required" {
		t.Fatalf("anonymous preview response = status %d, location %q", anonymous.Code, anonymous.Header().Get("Location"))
	}

	visitor := &domain.User{ID: "visitor", Login: "visitor", Role: domain.RoleUser, Active: true}
	forbidden := previewRequestFor(t, server, "/admin/news/"+previewDraftNewsID+"/preview", visitor)
	if forbidden.Code != http.StatusForbidden || !strings.Contains(forbidden.Body.String(), "Доступ ограничен") {
		t.Fatalf("non-editor preview response = status %d, body %s", forbidden.Code, forbidden.Body.String())
	}

	malformed := previewRequestFor(t, server, "/admin/pages/not-a-uuid/preview", previewEditor())
	if malformed.Code != http.StatusNotFound || repository.pageLookupCalls != 0 {
		t.Fatalf("malformed preview response = status %d, page lookups %d; body %s",
			malformed.Code, repository.pageLookupCalls, malformed.Body.String())
	}

	malformedNews := previewRequestFor(t, server, "/admin/news/not-a-uuid/preview", previewEditor())
	if malformedNews.Code != http.StatusNotFound || repository.newsLookupCalls != 0 {
		t.Fatalf("malformed news preview response = status %d, news lookups %d; body %s",
			malformedNews.Code, repository.newsLookupCalls, malformedNews.Body.String())
	}

	notFound := previewRequestFor(t, server, "/admin/pages/"+previewMissingID+"/preview", previewEditor())
	if notFound.Code != http.StatusNotFound || !strings.Contains(notFound.Body.String(), "Страница не найдена") {
		t.Fatalf("missing preview response = status %d, body %s", notFound.Code, notFound.Body.String())
	}

	navigationOnly := previewRequestFor(t, server, "/admin/pages/"+previewNewsPageID+"/preview", previewEditor())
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
		EditPage: domain.Page{ID: previewDraftPageID, Slug: "draft-page", Title: "Страница"},
		EditNews: domain.NewsItem{ID: previewDraftNewsID, Slug: "draft-news", Title: "Новость", PublishedAt: time.Now()},
	}
	for _, templateName := range []string{"admin-page-form", "admin-news-form"} {
		response := httptest.NewRecorder()
		if err := renderer.Render(response, http.StatusOK, templateName, data); err != nil {
			t.Fatalf("render %s: %v", templateName, err)
		}
		body := response.Body.String()
		var expected string
		if templateName == "admin-page-form" {
			expected = `href="/admin/pages/` + previewDraftPageID + `/preview"`
		} else {
			expected = `href="/admin/news/` + previewDraftNewsID + `/preview"`
		}
		if !strings.Contains(body, expected) || !strings.Contains(body, `target="_blank" rel="noopener noreferrer"`) ||
			!strings.Contains(body, "Предпросмотр сохранённой версии") {
			t.Errorf("%s preview link is not a safe authorized route: %s", templateName, body)
		}
	}

	data.EditPage.Slug = "news"
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "admin-page-form", data); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(response.Body.String(), "/admin/pages/"+previewDraftPageID+"/preview") {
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
			previewDraftPageID: {
				ID: previewDraftPageID, Slug: "draft-page", Title: "Черновая страница", Published: false,
				BodyHTML: `<p onclick="alert(1)">Безопасный <a href="/contacts">текст</a><script>alert(1)</script><a href="javascript:alert(1)">опасно</a></p>`,
			},
			previewCardsPageID: {ID: previewCardsPageID, Slug: "cards", Title: "Черновой вид карт", Lead: "Выберите карту", Published: false},
			previewNewsPageID:  {ID: previewNewsPageID, Slug: "news", Title: "Новости", Published: true},
		},
		news: map[string]domain.NewsItem{
			previewDraftNewsID: {
				ID: previewDraftNewsID, Slug: "draft-news", Title: "Черновая новость", Excerpt: "Анонс черновика",
				BodyHTML: `<p>Полный <strong>текст</strong></p>`, Published: false, PublishedAt: time.Date(2026, 9, 9, 12, 0, 0, 0, time.UTC),
			},
			previewPublishedNewsID: {
				ID: previewPublishedNewsID, Slug: "published-news", Title: "Опубликованная новость", Excerpt: "Публичный анонс",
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
	pages           map[string]domain.Page
	news            map[string]domain.NewsItem
	products        []domain.CardProduct
	pageSaveCalls   int
	newsSaveCalls   int
	pageLookupCalls int
	newsLookupCalls int
}

func (r *previewContentRepository) PageByID(_ context.Context, id string) (domain.Page, error) {
	r.pageLookupCalls++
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
	r.newsLookupCalls++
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
