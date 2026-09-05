package web

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
)

func TestAnonymousFiscalizationGETAndPOSTUsePublicReceiptFlow(t *testing.T) {
	server, transport := newPublicComplianceWebServer(t)
	handler := server.Handler()

	getRequest := httptest.NewRequest(http.MethodGet, "/fiscalization", nil)
	getResponse := httptest.NewRecorder()
	handler.ServeHTTP(getResponse, getRequest)
	if getResponse.Code != http.StatusOK {
		t.Fatalf("anonymous GET /fiscalization status = %d; body = %s", getResponse.Code, getResponse.Body.String())
	}
	csrf := cookieNamed(getResponse.Result().Cookies(), "otk_csrf")
	if csrf == nil || csrf.Value == "" {
		t.Fatalf("anonymous fiscalization GET did not set a CSRF cookie: %#v", getResponse.Result().Cookies())
	}
	if !strings.Contains(getResponse.Body.String(), `method="post" action="/fiscalization"`) ||
		!strings.Contains(getResponse.Body.String(), `name="_csrf" value="`+csrf.Value+`"`) {
		t.Fatalf("anonymous fiscalization GET did not render its CSRF-protected form: %s", getResponse.Body.String())
	}

	form := url.Values{"_csrf": {csrf.Value}, "ticket_number": {"ticket-anonymous"}}
	postRequest := httptest.NewRequest(http.MethodPost, "/fiscalization", strings.NewReader(form.Encode()))
	postRequest.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRequest.AddCookie(csrf)
	postResponse := httptest.NewRecorder()
	handler.ServeHTTP(postResponse, postRequest)
	if postResponse.Code != http.StatusOK {
		t.Fatalf("anonymous POST /fiscalization status = %d; body = %s", postResponse.Code, postResponse.Body.String())
	}
	if transport.calls != 1 || transport.ticketNumber != "ticket-anonymous" || transport.paymentID != "" {
		t.Fatalf("receipt flow calls = %d, ticket = %q, payment = %q", transport.calls, transport.ticketNumber, transport.paymentID)
	}
	for _, expected := range []string{"Электронный чек", "ЧЕК-ANON", "ticket-anonymous"} {
		if !strings.Contains(postResponse.Body.String(), expected) {
			t.Errorf("anonymous fiscalization POST did not render %q", expected)
		}
	}
}

func TestAnonymousFiscalizationPOSTRetainsCSRFProtection(t *testing.T) {
	server, transport := newPublicComplianceWebServer(t)
	form := url.Values{"ticket_number": {"ticket-without-csrf"}}
	request := httptest.NewRequest(http.MethodPost, "/fiscalization", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("anonymous POST without CSRF status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
	if transport.calls != 0 {
		t.Fatalf("receipt flow calls = %d, want no call after CSRF rejection", transport.calls)
	}
}

func TestAnonymousFiscalizationPOSTRendersReceiptLookupError(t *testing.T) {
	server, transport := newPublicComplianceWebServer(t)
	transport.err = domain.ErrNotFound
	csrf := &http.Cookie{Name: "otk_csrf", Value: "anonymous-lookup-error-token"}
	form := url.Values{"_csrf": {csrf.Value}, "payment_id": {"payment-not-found"}}
	request := httptest.NewRequest(http.MethodPost, "/fiscalization", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(csrf)
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("anonymous fiscalization lookup error status = %d, want %d; body = %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if transport.calls != 1 || transport.paymentID != "payment-not-found" {
		t.Fatalf("receipt flow calls = %d, payment = %q", transport.calls, transport.paymentID)
	}
	if !strings.Contains(response.Body.String(), "Чек не найден. Проверьте идентификатор.") {
		t.Errorf("anonymous fiscalization lookup error was not rendered: %s", response.Body.String())
	}
}

func TestAnonymousFiscalizationPOSTRemainsRateLimited(t *testing.T) {
	server, transport := newPublicComplianceWebServer(t)
	handler := server.Handler()
	csrf := &http.Cookie{Name: "otk_csrf", Value: "anonymous-rate-limit-token"}
	form := url.Values{"_csrf": {csrf.Value}, "payment_id": {"payment-anonymous"}}

	for attempt := 1; attempt <= 15; attempt++ {
		request := httptest.NewRequest(http.MethodPost, "/fiscalization", strings.NewReader(form.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.RemoteAddr = "198.51.100.42:1234"
		request.AddCookie(csrf)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Fatalf("anonymous fiscalization attempt %d status = %d; body = %s", attempt, response.Code, response.Body.String())
		}
	}

	request := httptest.NewRequest(http.MethodPost, "/fiscalization", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.RemoteAddr = "198.51.100.42:1234"
	request.AddCookie(csrf)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusTooManyRequests {
		t.Fatalf("anonymous fiscalization rate-limited status = %d, want %d; body = %s", response.Code, http.StatusTooManyRequests, response.Body.String())
	}
	if response.Header().Get("Retry-After") != "60" {
		t.Errorf("Retry-After = %q, want 60", response.Header().Get("Retry-After"))
	}
	if transport.calls != 15 {
		t.Errorf("receipt flow calls = %d, want 15 before rate limit", transport.calls)
	}
}

func TestBankCardsPageIsPublicAndDiscoverableFromCMSMenu(t *testing.T) {
	server, _ := newPublicComplianceWebServer(t)
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/bank-cards", nil)

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET /bank-cards status = %d; body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"<h1>Банковские карты</h1>",
		"https://bilet.nspk.ru",
		"https://securepayments.sberbank.ru/sberbilet",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("bank cards page does not contain %q", expected)
		}
	}
	if count := strings.Count(body, `href="/bank-cards">Банковские карты</a>`); count != 1 {
		t.Errorf("bank cards menu entries = %d, want exactly one", count)
	}
}

func newPublicComplianceWebServer(t *testing.T) (*Server, *publicComplianceTransport) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := publicComplianceContentRepository{
		pages: map[string]domain.Page{
			"fiscalization": {
				Slug: "fiscalization", Title: "Получить чек",
				Lead: "Фискализация по номеру билета или платежа", Published: true,
			},
			"bank-cards": {
				Slug: "bank-cards", Title: "Банковские карты",
				Lead: "Оплачивайте проезд бесконтактной банковской картой", Published: true,
				BodyHTML: `<p><a href="https://bilet.nspk.ru">Личный кабинет пассажира НСПК</a></p>` +
					`<p><a href="https://securepayments.sberbank.ru/sberbilet">СберБилет</a></p>`,
			},
		},
		menu: []domain.Page{
			{Slug: "cards", Title: "Виды карт", InMenu: true, Published: true},
			{Slug: "bank-cards", Title: "Банковские карты", ParentSlug: "cards", InMenu: true, Published: true},
		},
	}
	transport := &publicComplianceTransport{}
	return &Server{
		config: ServerConfig{
			PublicURL: "https://example.test", CookieName: "session", MaxBodyBytes: 1 << 20,
		},
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:  renderer,
		auth:    &service.Auth{},
		content: service.NewContent(repository, nil, nil, nil),
		support: service.NewSupport(nil, transport, nil, nil, nil, ""),
		limiter: newRateLimiter(),
	}, transport
}

func cookieNamed(cookies []*http.Cookie, name string) *http.Cookie {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	return nil
}

type publicComplianceContentRepository struct {
	ports.ContentRepository
	pages map[string]domain.Page
	menu  []domain.Page
}

func (r publicComplianceContentRepository) Menu(context.Context) ([]domain.Page, error) {
	return append([]domain.Page(nil), r.menu...), nil
}

func (r publicComplianceContentRepository) PageBySlug(_ context.Context, slug string, _ bool) (domain.Page, error) {
	page, ok := r.pages[slug]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, nil
}

type publicComplianceTransport struct {
	ports.TransportGateway
	calls        int
	ticketNumber string
	paymentID    string
	err          error
}

func (t *publicComplianceTransport) FindReceipt(_ context.Context, ticketNumber, paymentID string) (domain.Receipt, error) {
	t.calls++
	t.ticketNumber = ticketNumber
	t.paymentID = paymentID
	if t.err != nil {
		return domain.Receipt{}, t.err
	}
	return domain.Receipt{
		Number: "ЧЕК-ANON", TicketNumber: ticketNumber, PaymentID: paymentID,
		AmountKopeks: 4_200, PaidAt: time.Date(2026, time.September, 5, 12, 0, 0, 0, time.UTC),
		Description: "Оплата проезда",
	}, nil
}
