package web

import (
	"context"
	"errors"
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

func TestAdminUserCreateValidationRerendersDialogWithSubmittedSafeValues(t *testing.T) {
	server, _ := newAdminUserWebServer(t)
	response := httptest.NewRecorder()
	server.adminUserCreate(response, adminUserCreateRequest(t, url.Values{
		"login":    {"staff.member"},
		"email":    {"staff@example.test"},
		"password": {"onlylowercase"},
		"role":     {"admin"},
	}))

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Исправьте отмеченные поля и повторите попытку.",
		"нужны строчная, заглавная буквы и цифра",
		`name="login" value="staff.member"`,
		`name="email" value="staff@example.test"`,
		`<option value="admin" selected>`,
		`data-open-dialog="add-user"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("response does not contain %q: %s", expected, body)
		}
	}
	if strings.Contains(body, "onlylowercase") {
		t.Fatalf("response repopulated submitted password: %s", body)
	}
	if location := response.Header().Get("Location"); location != "" {
		t.Fatalf("validation response redirected to %q", location)
	}
}

func TestAdminUserCreateConflictRerendersUsefulFieldErrors(t *testing.T) {
	server, repository := newAdminUserWebServer(t)
	repository.createErr = domain.ErrConflict
	response := httptest.NewRecorder()
	server.adminUserCreate(response, adminUserCreateRequest(t, url.Values{
		"login":    {"occupied"},
		"email":    {"occupied@example.test"},
		"password": {"ValidPass1"},
		"role":     {"editor"},
	}))

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if occurrences := strings.Count(response.Body.String(), "Логин или почта уже используются"); occurrences != 2 {
		t.Fatalf("conflict field errors = %d, want 2; body = %s", occurrences, response.Body.String())
	}
}

func TestAdminUserCreateSuccessRedirects(t *testing.T) {
	server, repository := newAdminUserWebServer(t)
	response := httptest.NewRecorder()
	server.adminUserCreate(response, adminUserCreateRequest(t, url.Values{
		"login":    {"new.staff"},
		"email":    {"new.staff@example.test"},
		"password": {"ValidPass1"},
		"role":     {"editor"},
	}))

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if location := response.Header().Get("Location"); location != "/admin/users?status=user-created" {
		t.Fatalf("location = %q", location)
	}
	if len(repository.users) != 1 || repository.users[0].Role != domain.RoleEditor {
		t.Fatalf("created users = %#v", repository.users)
	}
}

func adminUserCreateRequest(t *testing.T, form url.Values) *http.Request {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/admin/users", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	actor := &domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	return request.WithContext(context.WithValue(request.Context(), userContextKey, actor))
}

func newAdminUserWebServer(t *testing.T) (*Server, *adminUserWebRepository) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := &adminUserWebRepository{}
	audit := &adminUserWebAudit{}
	clock := adminUserWebClock{}
	return &Server{
		config:  ServerConfig{PublicURL: "https://example.test"},
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:  renderer,
		auth:    service.NewAuth(repository, nil, audit, adminUserWebHasher{}, nil, adminUserWebMailer{}, clock, time.Hour),
		content: service.NewContent(adminUserWebContentRepository{}, audit, nil, clock),
		admin:   service.NewAdmin(nil, repository, nil, audit, nil, nil, nil, nil, nil, nil, clock),
		limiter: newRateLimiter(),
	}, repository
}

type adminUserWebRepository struct {
	ports.UserRepository
	users     []domain.User
	createErr error
}

func (r *adminUserWebRepository) CreateUser(_ context.Context, user domain.User) (domain.User, error) {
	if r.createErr != nil {
		return domain.User{}, r.createErr
	}
	user.ID = "user-" + string(rune('1'+len(r.users)))
	r.users = append(r.users, user)
	return user, nil
}

func (r *adminUserWebRepository) ListUsers(context.Context, int) ([]domain.User, error) {
	return append([]domain.User(nil), r.users...), nil
}

type adminUserWebContentRepository struct{ ports.ContentRepository }

func (adminUserWebContentRepository) Menu(context.Context) ([]domain.Page, error) { return nil, nil }

type adminUserWebAudit struct{ ports.AuditRepository }

func (*adminUserWebAudit) AppendAudit(context.Context, domain.AuditEntry) error { return nil }

type adminUserWebHasher struct{}

func (adminUserWebHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (adminUserWebHasher) Compare(string, string) error         { return errors.New("not implemented") }

type adminUserWebMailer struct{ ports.Mailer }

func (adminUserWebMailer) Send(context.Context, ports.Message) error { return nil }

type adminUserWebClock struct{}

func (adminUserWebClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
