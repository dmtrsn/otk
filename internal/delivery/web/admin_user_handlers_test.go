package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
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

func TestAdminUsersSeparatesActiveAndDeletedLists(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	deletedAt := time.Date(2026, time.September, 3, 12, 0, 0, 0, time.UTC)
	repository.users = []domain.User{
		{ID: "active-1", Login: "visible.active", Email: "active@example.test", Active: true},
		{ID: "deleted-1", Login: "visible.deleted", Email: "deleted@example.test", PasswordHash: "secret-hash", DeletedAt: &deletedAt},
	}

	activeResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(activeResponse, adminUserListRequest("/admin/users", &actor))
	if activeResponse.Code != http.StatusOK {
		t.Fatalf("active status = %d; body = %s", activeResponse.Code, activeResponse.Body.String())
	}
	activeBody := activeResponse.Body.String()
	if !strings.Contains(activeBody, "visible.active") || strings.Contains(activeBody, "visible.deleted") {
		t.Fatalf("active list did not isolate active users: %s", activeBody)
	}

	deletedResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(deletedResponse, adminUserListRequest("/admin/users?view=deleted", &actor))
	if deletedResponse.Code != http.StatusOK {
		t.Fatalf("deleted status = %d; body = %s", deletedResponse.Code, deletedResponse.Body.String())
	}
	deletedBody := deletedResponse.Body.String()
	for _, expected := range []string{"Удалённые пользователи", "visible.deleted", ">Удалённые</a>", ">Удалён</span>"} {
		if !strings.Contains(deletedBody, expected) {
			t.Fatalf("deleted list does not contain %q: %s", expected, deletedBody)
		}
	}
	for _, forbidden := range []string{"visible.active", "secret-hash", `/active"`, `data-dialog-open="add-user"`} {
		if strings.Contains(deletedBody, forbidden) {
			t.Fatalf("deleted list contains %q: %s", forbidden, deletedBody)
		}
	}
}

func TestAdminUsersSearchesLoginAndEmailCaseInsensitively(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	deletedAt := time.Date(2026, time.September, 3, 12, 0, 0, 0, time.UTC)
	repository.users = []domain.User{
		{ID: "active-login", Login: "Case.Login", Email: "login-only@sample.test", Active: true},
		{ID: "active-email", Login: "mail-user", Email: "Mail.Match@Example.test", Active: true},
		{ID: "deleted-login", Login: "case.deleted", Email: "former@sample.test", DeletedAt: &deletedAt},
		{ID: "deleted-email", Login: "former-mail", Email: "mail.match@example.test", DeletedAt: &deletedAt},
	}

	tests := []struct {
		name       string
		path       string
		included   string
		excluded   []string
		wantSearch string
		deleted    bool
	}{
		{
			name: "login", path: "/admin/users?q=CASE.LOGIN", included: "Case.Login",
			excluded: []string{"mail-user", "case.deleted"}, wantSearch: "CASE.LOGIN",
		},
		{
			name: "email", path: "/admin/users?q=MAIL.MATCH%40EXAMPLE.TEST", included: "mail-user",
			excluded: []string{"Case.Login", "former-mail"}, wantSearch: "MAIL.MATCH@EXAMPLE.TEST",
		},
		{
			name: "deleted login", path: "/admin/users?view=deleted&q=%20%20CASE.DELETED%20", included: "case.deleted",
			excluded: []string{"Case.Login", "former-mail"}, wantSearch: "CASE.DELETED", deleted: true,
		},
		{
			name: "deleted email", path: "/admin/users?view=deleted&q=MAIL.MATCH%40EXAMPLE.TEST", included: "former-mail",
			excluded: []string{"mail-user", "case.deleted"}, wantSearch: "MAIL.MATCH@EXAMPLE.TEST", deleted: true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, adminUserListRequest(test.path, &actor))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
			}
			body := response.Body.String()
			if !strings.Contains(body, test.included) {
				t.Fatalf("search result does not contain %q: %s", test.included, body)
			}
			for _, excluded := range test.excluded {
				if strings.Contains(body, excluded) {
					t.Fatalf("search result contains %q: %s", excluded, body)
				}
			}
			if repository.lastFilter.Search != test.wantSearch || repository.lastFilter.Deleted != test.deleted {
				t.Fatalf("filter = %#v, want search %q deleted %t", repository.lastFilter, test.wantSearch, test.deleted)
			}
			if !strings.Contains(body, `name="q" value="`+test.wantSearch+`"`) {
				t.Fatalf("search input did not preserve %q: %s", test.wantSearch, body)
			}
		})
	}
}

func TestAdminUsersPaginationUsesTwentyRowsAndPreservesSearch(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	baseTime := time.Date(2026, time.September, 1, 12, 0, 0, 0, time.UTC)
	for index := 0; index < 45; index++ {
		repository.users = append(repository.users, domain.User{
			ID: fmt.Sprintf("user-%02d", index), Login: fmt.Sprintf("member-%02d", index),
			Email: fmt.Sprintf("member-%02d@example.test", index), Active: true,
			CreatedAt: baseTime.Add(time.Duration(index) * time.Minute),
		})
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/users?q=%20MeMbEr%20&page=2", &actor))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
	}
	body := response.Body.String()
	if repository.lastLimit != 20 || repository.lastOffset != 20 {
		t.Fatalf("page query limit/offset = %d/%d, want 20/20", repository.lastLimit, repository.lastOffset)
	}
	if rows := strings.Count(body, `class="user-link"`); rows != 20 {
		t.Fatalf("rendered user rows = %d, want 20", rows)
	}
	for _, expected := range []string{
		"member-24", "страница 2 из 3",
		`href="/admin/users?page=1&amp;q=MeMbEr" rel="prev"`,
		`href="/admin/users?page=3&amp;q=MeMbEr" rel="next"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("pagination does not contain %q: %s", expected, body)
		}
	}
	if strings.Contains(body, "member-44") {
		t.Fatalf("second page contains a first-page user: %s", body)
	}
}

func TestAdminDeletedUsersPaginationPreservesViewAndSearch(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	deletedAt := time.Date(2026, time.September, 3, 12, 0, 0, 0, time.UTC)
	for index := 0; index < 21; index++ {
		repository.users = append(repository.users, domain.User{
			ID: fmt.Sprintf("deleted-%02d", index), Login: fmt.Sprintf("former-%02d", index),
			Email: fmt.Sprintf("former-%02d@example.test", index), DeletedAt: &deletedAt,
		})
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/users?view=deleted&q=former", &actor))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
	}
	if expected := `href="/admin/users?page=2&amp;q=former&amp;view=deleted" rel="next"`; !strings.Contains(response.Body.String(), expected) {
		t.Fatalf("deleted pagination does not preserve view/search %q: %s", expected, response.Body.String())
	}
}

func TestAdminUsersInvalidPagesAreHandledSafely(t *testing.T) {
	server, repository, _ := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	for index := 0; index < 25; index++ {
		repository.users = append(repository.users, domain.User{
			ID: fmt.Sprintf("user-%02d", index), Login: fmt.Sprintf("user-%02d", index), Active: true,
		})
	}

	tests := []struct {
		page       string
		wantOffset int
		wantText   string
	}{
		{page: "malformed", wantOffset: 0, wantText: "страница 1 из 2"},
		{page: "0", wantOffset: 0, wantText: "страница 1 из 2"},
		{page: "-5", wantOffset: 0, wantText: "страница 1 из 2"},
		{page: "999", wantOffset: 20, wantText: "страница 2 из 2"},
	}
	for _, test := range tests {
		t.Run(test.page, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, adminUserListRequest("/admin/users?page="+test.page, &actor))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
			}
			if repository.lastOffset != test.wantOffset || repository.lastLimit != 20 {
				t.Fatalf("limit/offset = %d/%d, want 20/%d", repository.lastLimit, repository.lastOffset, test.wantOffset)
			}
			if !strings.Contains(response.Body.String(), test.wantText) {
				t.Fatalf("response does not contain %q: %s", test.wantText, response.Body.String())
			}
		})
	}
}

func TestAdminAuditDefaultsToNewestFirstWithDeterministicTies(t *testing.T) {
	server, _, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	timestamp := time.Date(2026, time.September, 5, 12, 0, 0, 0, time.UTC)
	audit.entries = []domain.AuditEntry{
		{ID: 7, Action: "update", Entity: "page", EntityID: "older", CreatedAt: timestamp.Add(-time.Minute)},
		{ID: 8, Action: "update", Entity: "page", EntityID: "tied-lower", CreatedAt: timestamp},
		{ID: 9, Action: "update", Entity: "page", EntityID: "tied-higher", CreatedAt: timestamp},
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/audit", &actor))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
	}
	if audit.lastAscending || audit.lastLimit != 50 || audit.lastOffset != 0 {
		t.Fatalf("query ascending/limit/offset = %t/%d/%d, want false/50/0", audit.lastAscending, audit.lastLimit, audit.lastOffset)
	}
	body := response.Body.String()
	if !strings.Contains(body, `<option value="newest" selected>`) {
		t.Fatalf("default sort is not selected: %s", body)
	}
	if strings.Index(body, "tied-higher") > strings.Index(body, "tied-lower") ||
		strings.Index(body, "tied-lower") > strings.Index(body, "older") {
		t.Fatalf("newest deterministic order is incorrect: %s", body)
	}
}

func TestAdminAuditOldestFirstAndPaginationPreserveSort(t *testing.T) {
	server, _, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	baseTime := time.Date(2026, time.September, 5, 12, 0, 0, 0, time.UTC)
	for index := 1; index <= 105; index++ {
		audit.entries = append(audit.entries, domain.AuditEntry{
			ID: int64(index), Action: "update", Entity: "page",
			EntityID: fmt.Sprintf("entry-%03d", index), CreatedAt: baseTime,
		})
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/audit?sort=oldest&page=2", &actor))
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
	}
	if !audit.lastAscending || audit.lastLimit != 50 || audit.lastOffset != 50 {
		t.Fatalf("query ascending/limit/offset = %t/%d/%d, want true/50/50", audit.lastAscending, audit.lastLimit, audit.lastOffset)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`<option value="oldest" selected>`, "страница 2 из 3", "entry-051", "entry-100",
		`href="/admin/audit?page=1&amp;sort=oldest" rel="prev"`,
		`href="/admin/audit?page=3&amp;sort=oldest" rel="next"`,
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("pagination does not contain %q: %s", expected, body)
		}
	}
	if strings.Contains(body, "entry-001") || strings.Contains(body, "entry-101") {
		t.Fatalf("second page contains records outside its range: %s", body)
	}
}

func TestAdminAuditMalformedParametersAndPermissionsAreHandledSafely(t *testing.T) {
	server, _, audit := newAdminUserWebServer(t)
	admin := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	for index := 1; index <= 51; index++ {
		audit.entries = append(audit.entries, domain.AuditEntry{ID: int64(index), Action: "update", Entity: "page", CreatedAt: time.Unix(int64(index), 0)})
	}
	for _, test := range []struct {
		path       string
		wantOffset int
	}{
		{path: "/admin/audit?sort=unexpected&page=malformed", wantOffset: 0},
		{path: "/admin/audit?sort=oldest&page=0", wantOffset: 0},
		{path: "/admin/audit?sort=oldest&page=999", wantOffset: 50},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, adminUserListRequest(test.path, &admin))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d; body = %s", response.Code, response.Body.String())
			}
			if audit.lastLimit != 50 || audit.lastOffset != test.wantOffset {
				t.Fatalf("limit/offset = %d/%d, want 50/%d", audit.lastLimit, audit.lastOffset, test.wantOffset)
			}
			if strings.Contains(test.path, "unexpected") && audit.lastAscending {
				t.Fatalf("unknown sort did not fall back to newest-first")
			}
		})
	}

	editor := domain.User{ID: "editor-1", Login: "editor", Role: domain.RoleEditor, Active: true}
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/audit", &editor))
	if response.Code != http.StatusForbidden {
		t.Fatalf("editor status = %d, want %d; body = %s", response.Code, http.StatusForbidden, response.Body.String())
	}
}

func TestAdminAuditDateRangesAreInclusiveAndDatabaseBacked(t *testing.T) {
	server, _, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	localDate := func(day int, hour, minute int) time.Time {
		return time.Date(2026, time.September, day, hour, minute, 0, 0, time.Local)
	}
	audit.entries = []domain.AuditEntry{
		{ID: 1, Action: "update", Entity: "page", EntityID: "before-range", CreatedAt: time.Date(2026, time.August, 31, 23, 59, 0, 0, time.Local)},
		{ID: 2, Action: "update", Entity: "page", EntityID: "range-start", CreatedAt: localDate(1, 0, 0)},
		{ID: 3, Action: "update", Entity: "page", EntityID: "range-end", CreatedAt: localDate(7, 23, 59)},
		{ID: 4, Action: "update", Entity: "page", EntityID: "after-range", CreatedAt: localDate(8, 0, 0)},
	}

	for _, test := range []struct {
		name          string
		path          string
		wantPresent   []string
		wantAbsent    []string
		wantAscending bool
	}{
		{"no boundaries newest", "/admin/audit", []string{"before-range", "range-start", "range-end", "after-range"}, nil, false},
		{"no boundaries oldest", "/admin/audit?sort=oldest", []string{"before-range", "range-start", "range-end", "after-range"}, nil, true},
		{"from newest", "/admin/audit?from=2026-09-01", []string{"range-start", "range-end", "after-range"}, []string{"before-range"}, false},
		{"from oldest", "/admin/audit?from=2026-09-01&sort=oldest", []string{"range-start", "range-end", "after-range"}, []string{"before-range"}, true},
		{"to newest", "/admin/audit?to=2026-09-07", []string{"before-range", "range-start", "range-end"}, []string{"after-range"}, false},
		{"to oldest", "/admin/audit?to=2026-09-07&sort=oldest", []string{"before-range", "range-start", "range-end"}, []string{"after-range"}, true},
		{"full range newest", "/admin/audit?from=2026-09-01&to=2026-09-07", []string{"range-start", "range-end"}, []string{"before-range", "after-range"}, false},
		{"full range oldest", "/admin/audit?from=2026-09-01&to=2026-09-07&sort=oldest", []string{"range-start", "range-end"}, []string{"before-range", "after-range"}, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, adminUserListRequest(test.path, &actor))
			if response.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
			}
			if audit.lastAscending != test.wantAscending || audit.lastLimit != 50 || audit.lastOffset != 0 {
				t.Fatalf("query = ascending %t, limit %d, offset %d", audit.lastAscending, audit.lastLimit, audit.lastOffset)
			}
			body := response.Body.String()
			for _, value := range test.wantPresent {
				if !strings.Contains(body, value) {
					t.Errorf("response does not contain %q: %s", value, body)
				}
			}
			for _, value := range test.wantAbsent {
				if strings.Contains(body, value) {
					t.Errorf("response unexpectedly contains %q: %s", value, body)
				}
			}
		})
	}

	if !audit.lastFilter.To.Equal(localDate(8, 0, 0)) {
		t.Fatalf("exclusive upper boundary = %s, want start of 2026-09-08", audit.lastFilter.To)
	}
}

func TestAdminAuditDateValidationAndPaginationRetainFilters(t *testing.T) {
	server, _, audit := newAdminUserWebServer(t)
	actor := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	for index := 1; index <= 51; index++ {
		audit.entries = append(audit.entries, domain.AuditEntry{
			ID: int64(index), Action: "update", Entity: "page", EntityID: fmt.Sprintf("range-%03d", index),
			CreatedAt: time.Date(2026, time.September, 4, 12, 0, 0, 0, time.Local),
		})
	}

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, adminUserListRequest("/admin/audit?from=2026-09-01&to=2026-09-07&sort=oldest&page=2", &actor))
	if response.Code != http.StatusOK {
		t.Fatalf("filtered pagination status = %d; body = %s", response.Code, response.Body.String())
	}
	for _, expected := range []string{
		`value="2026-09-01"`, `value="2026-09-07"`,
		`href="/admin/audit?from=2026-09-01&amp;page=1&amp;sort=oldest&amp;to=2026-09-07" rel="prev"`,
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("filtered audit page does not contain %q: %s", expected, response.Body.String())
		}
	}
	if audit.lastOffset != 50 || audit.lastLimit != 50 {
		t.Fatalf("filtered limit/offset = %d/%d, want 50/50", audit.lastLimit, audit.lastOffset)
	}

	for _, test := range []struct {
		path string
		text string
	}{
		{"/admin/audit?from=invalid&sort=oldest", "Укажите корректную дату."},
		{"/admin/audit?from=2026-09-08&to=2026-09-07", "Дата окончания не может быть раньше даты начала."},
	} {
		t.Run(test.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			server.Handler().ServeHTTP(response, adminUserListRequest(test.path, &actor))
			if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), test.text) {
				t.Fatalf("status/body = %d/%s, want validation %q", response.Code, response.Body.String(), test.text)
			}
		})
	}
}

func TestAdminUsersSectionsRemainAdminOnly(t *testing.T) {
	server, _, _ := newAdminUserWebServer(t)
	editor := domain.User{ID: "editor-1", Login: "editor", Role: domain.RoleEditor, Active: true}
	for _, path := range []string{"/admin/users", "/admin/users?view=deleted"} {
		response := httptest.NewRecorder()
		server.Handler().ServeHTTP(response, adminUserListRequest(path, &editor))
		if response.Code != http.StatusForbidden {
			t.Fatalf("%s status = %d, want %d; body = %s", path, response.Code, http.StatusForbidden, response.Body.String())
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

func adminUserListRequest(path string, actor *domain.User) *http.Request {
	request := httptest.NewRequest(http.MethodGet, path, nil)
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
	lastFilter         domain.UserListFilter
	lastLimit          int
	lastOffset         int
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

func (r *adminUserWebRepository) CountUsers(_ context.Context, filter domain.UserListFilter) (int, error) {
	return len(r.filteredUsers(filter)), nil
}

func (r *adminUserWebRepository) ListUsersPage(
	_ context.Context,
	filter domain.UserListFilter,
	limit, offset int,
) ([]domain.User, error) {
	r.lastFilter, r.lastLimit, r.lastOffset = filter, limit, offset
	users := r.filteredUsers(filter)
	if offset >= len(users) {
		return nil, nil
	}
	end := offset + limit
	if end > len(users) {
		end = len(users)
	}
	return users[offset:end], nil
}

func (r *adminUserWebRepository) filteredUsers(filter domain.UserListFilter) []domain.User {
	search := strings.ToLower(strings.TrimSpace(filter.Search))
	users := make([]domain.User, 0, len(r.users))
	for _, user := range r.users {
		if (user.DeletedAt != nil) != filter.Deleted {
			continue
		}
		if search != "" &&
			!strings.Contains(strings.ToLower(user.Login), search) &&
			!strings.Contains(strings.ToLower(user.Email), search) {
			continue
		}
		users = append(users, user)
	}
	sort.Slice(users, func(i, j int) bool {
		if users[i].CreatedAt.Equal(users[j].CreatedAt) {
			return users[i].ID > users[j].ID
		}
		return users[i].CreatedAt.After(users[j].CreatedAt)
	})
	return users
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

type adminUserWebAudit struct {
	ports.AuditRepository
	entries       []domain.AuditEntry
	lastAscending bool
	lastFilter    domain.AuditListFilter
	lastLimit     int
	lastOffset    int
}

func (a *adminUserWebAudit) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

func (a *adminUserWebAudit) CountAudit(_ context.Context, filter domain.AuditListFilter) (int, error) {
	return len(filterAuditEntries(a.entries, filter)), nil
}

func (a *adminUserWebAudit) ListAuditPage(_ context.Context, filter domain.AuditListFilter, limit, offset int) ([]domain.AuditEntry, error) {
	a.lastAscending, a.lastFilter, a.lastLimit, a.lastOffset = filter.Ascending, filter, limit, offset
	entries := filterAuditEntries(a.entries, filter)
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].CreatedAt.Equal(entries[j].CreatedAt) {
			if filter.Ascending {
				return entries[i].ID < entries[j].ID
			}
			return entries[i].ID > entries[j].ID
		}
		if filter.Ascending {
			return entries[i].CreatedAt.Before(entries[j].CreatedAt)
		}
		return entries[i].CreatedAt.After(entries[j].CreatedAt)
	})
	if offset >= len(entries) {
		return nil, nil
	}
	end := offset + limit
	if end > len(entries) {
		end = len(entries)
	}
	return entries[offset:end], nil
}

func filterAuditEntries(entries []domain.AuditEntry, filter domain.AuditListFilter) []domain.AuditEntry {
	filtered := make([]domain.AuditEntry, 0, len(entries))
	for _, entry := range entries {
		if !filter.From.IsZero() && entry.CreatedAt.Before(filter.From) {
			continue
		}
		if !filter.To.IsZero() && !entry.CreatedAt.Before(filter.To) {
			continue
		}
		filtered = append(filtered, entry)
	}
	return filtered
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
