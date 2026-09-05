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
	server, _, _ := newAdminUserWebServer(t)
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
		`name="password" minlength="8" autocomplete="new-password" required`,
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
	server, repository, _ := newAdminUserWebServer(t)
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
	server, repository, _ := newAdminUserWebServer(t)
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

func TestAdminUserDeleteRejectsSelf(t *testing.T) {
	server, repository, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	repository.users = []domain.User{actor}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserDeleteRequest(t, actor.ID, &actor))

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
	if repository.softDeleteCalls != 0 || repository.deleteSessionCalls != 0 {
		t.Fatalf("self-deletion mutated repository: delete calls = %d, session calls = %d", repository.softDeleteCalls, repository.deleteSessionCalls)
	}
	if len(audit.entries) != 0 {
		t.Fatalf("self-deletion audit entries = %#v, want none", audit.entries)
	}
}

func TestAdminUserDeleteSucceedsAndDeletedUserIsExcludedFromList(t *testing.T) {
	server, repository, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	target := domain.User{
		ID: "user-2", Login: "former.user", Email: "former@example.test",
		Role: domain.RoleUser, Active: true,
	}
	repository.users = []domain.User{actor, target}

	actionResponse := httptest.NewRecorder()
	actionRequest := httptest.NewRequest(http.MethodGet, "/admin/users/"+target.ID, nil)
	actionRequest = actionRequest.WithContext(context.WithValue(actionRequest.Context(), userContextKey, &actor))
	server.Handler().ServeHTTP(actionResponse, actionRequest)
	actionBody := actionResponse.Body.String()
	for _, expected := range []string{
		`method="post" action="/admin/users/` + target.ID + `/delete"`,
		`data-confirm="Удалить пользователя ` + target.Login,
		`name="_csrf"`,
	} {
		if !strings.Contains(actionBody, expected) {
			t.Fatalf("delete UI does not contain %q: %s", expected, actionBody)
		}
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserDeleteRequest(t, target.ID, &actor))

	if response.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if location := response.Header().Get("Location"); location != "/admin/users?status=user-deleted" {
		t.Fatalf("location = %q", location)
	}
	deleted, err := repository.UserByID(context.Background(), target.ID)
	if err != nil {
		t.Fatal(err)
	}
	if deleted.Active || deleted.DeletedAt == nil {
		t.Fatalf("deleted user = %#v, want inactive tombstone", deleted)
	}
	if repository.deleteSessionCalls != 1 || repository.deletedSessionUser != target.ID {
		t.Fatalf("session invalidation calls = %d for %q", repository.deleteSessionCalls, repository.deletedSessionUser)
	}
	if len(audit.entries) != 1 || audit.entries[0].Action != "delete" || audit.entries[0].EntityID != target.ID {
		t.Fatalf("audit entries = %#v", audit.entries)
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/admin/users", nil)
	listRequest = listRequest.WithContext(context.WithValue(listRequest.Context(), userContextKey, &actor))
	server.Handler().ServeHTTP(listResponse, listRequest)
	if listResponse.Code != http.StatusOK {
		t.Fatalf("list status = %d; body = %s", listResponse.Code, listResponse.Body.String())
	}
	if strings.Contains(listResponse.Body.String(), target.Login) {
		t.Fatalf("deleted user remained in admin list: %s", listResponse.Body.String())
	}

	detailResponse := httptest.NewRecorder()
	detailRequest := httptest.NewRequest(http.MethodGet, "/admin/users/"+target.ID, nil)
	detailRequest = detailRequest.WithContext(context.WithValue(detailRequest.Context(), userContextKey, &actor))
	server.Handler().ServeHTTP(detailResponse, detailRequest)
	if detailResponse.Code != http.StatusOK {
		t.Fatalf("detail status = %d; body = %s", detailResponse.Code, detailResponse.Body.String())
	}
	detailBody := detailResponse.Body.String()
	if !strings.Contains(detailBody, ">Удалён</span>") {
		t.Fatalf("deleted detail does not show tombstone state: %s", detailBody)
	}
	for _, forbidden := range []string{"/active\"", "/delete\""} {
		if strings.Contains(detailBody, "/admin/users/"+target.ID+forbidden) {
			t.Fatalf("deleted detail retained mutation action %q: %s", forbidden, detailBody)
		}
	}
}

func TestAdminUserDeleteRequiresCSRF(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	target := domain.User{ID: "user-2", Login: "target", Role: domain.RoleUser, Active: true}
	repository.users = []domain.User{actor, target}
	request := httptest.NewRequest(http.MethodPost, "/admin/users/"+target.ID+"/delete", nil)
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &actor))

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
	if repository.softDeleteCalls != 0 {
		t.Fatalf("delete calls = %d, want 0", repository.softDeleteCalls)
	}
}

func adminUserCreateRequest(t *testing.T, form url.Values) *http.Request {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/admin/users", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	actor := &domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	return request.WithContext(context.WithValue(request.Context(), userContextKey, actor))
}

func adminUserDeleteRequest(t *testing.T, userID string, actor *domain.User) *http.Request {
	t.Helper()
	form := url.Values{"_csrf": {"csrf-token"}}
	request := httptest.NewRequest(http.MethodPost, "/admin/users/"+userID+"/delete", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "csrf-token"})
	return request.WithContext(context.WithValue(request.Context(), userContextKey, actor))
}

func newAdminUserWebServer(t *testing.T) (*Server, *adminUserWebRepository, *adminUserWebAudit) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := &adminUserWebRepository{}
	audit := &adminUserWebAudit{}
	clock := adminUserWebClock{}
	return &Server{
		config:  ServerConfig{PublicURL: "https://example.test", MaxBodyBytes: 1 << 20},
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:  renderer,
		auth:    service.NewAuth(repository, repository, audit, adminUserWebHasher{}, nil, adminUserWebMailer{}, clock, time.Hour),
		content: service.NewContent(adminUserWebContentRepository{}, nil, audit, nil, clock),
		admin: service.NewAdmin(
			nil, repository, nil, audit, nil,
			adminUserWebCards{}, adminUserWebPayments{}, nil, nil, nil, clock,
		),
		limiter: newRateLimiter(),
	}, repository, audit
}

type adminUserWebRepository struct {
	ports.UserRepository
	ports.SessionRepository
	users              []domain.User
	createErr          error
	softDeleteCalls    int
	deleteSessionCalls int
	deletedSessionUser string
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
	users := make([]domain.User, 0, len(r.users))
	for _, user := range r.users {
		if user.DeletedAt == nil {
			users = append(users, user)
		}
	}
	return users, nil
}

func (r *adminUserWebRepository) UserByID(_ context.Context, id string) (domain.User, error) {
	for _, user := range r.users {
		if user.ID == id {
			return user, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}

func (r *adminUserWebRepository) SoftDeleteUser(_ context.Context, id string, deletedAt time.Time) error {
	r.softDeleteCalls++
	for index := range r.users {
		if r.users[index].ID == id && r.users[index].DeletedAt == nil {
			r.users[index].Active = false
			r.users[index].DeletedAt = &deletedAt
			r.users[index].UpdatedAt = deletedAt
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *adminUserWebRepository) DeleteUserSessions(_ context.Context, userID string) error {
	r.deleteSessionCalls++
	r.deletedSessionUser = userID
	return nil
}

type adminUserWebContentRepository struct{ ports.ContentRepository }

func (adminUserWebContentRepository) Menu(context.Context) ([]domain.Page, error) { return nil, nil }

type adminUserWebAudit struct {
	ports.AuditRepository
	entries []domain.AuditEntry
}

func (a *adminUserWebAudit) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

func (*adminUserWebAudit) AuditSummaryByActor(context.Context, string) (domain.UserAuditSummary, error) {
	return domain.UserAuditSummary{}, nil
}

func (*adminUserWebAudit) ListAuditActionsByActor(context.Context, string) ([]string, error) {
	return nil, nil
}

func (*adminUserWebAudit) ListAuditByActor(context.Context, string, int, string, bool) ([]domain.AuditEntry, error) {
	return nil, nil
}

type adminUserWebCards struct{ ports.CardRepository }

func (adminUserWebCards) CardsByUser(context.Context, string) ([]domain.TransportCard, error) {
	return nil, nil
}

type adminUserWebPayments struct{ ports.PaymentRepository }

func (adminUserWebPayments) PaymentsByUser(context.Context, string, int) ([]domain.Payment, error) {
	return nil, nil
}

type adminUserWebHasher struct{}

func (adminUserWebHasher) Hash(password string) (string, error) { return "hash:" + password, nil }
func (adminUserWebHasher) Compare(string, string) error         { return errors.New("not implemented") }

type adminUserWebMailer struct{ ports.Mailer }

func (adminUserWebMailer) Send(context.Context, ports.Message) error { return nil }

type adminUserWebClock struct{}

func (adminUserWebClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
