package web

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) adminDashboard(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "home")
}

func (s *Server) adminPagesList(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "pages")
}

func (s *Server) adminNewsList(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "news")
}

func (s *Server) adminCatalogList(w http.ResponseWriter, r *http.Request) {
	kind := r.PathValue("kind")
	switch kind {
	case "faqs", "documents", "cards", "tariffs", "offices":
		s.renderAdminSection(w, r, kind)
	default:
		s.renderError(w, r, domain.ErrNotFound)
	}
}

func (s *Server) adminFiles(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "files")
}

func (s *Server) adminFeedback(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "feedback")
}

func (s *Server) adminFeedbackClaim(w http.ResponseWriter, r *http.Request) {
	s.handleFeedbackAction(w, r, s.admin.ClaimFeedback, "feedback-claimed")
}

func (s *Server) adminFeedbackClose(w http.ResponseWriter, r *http.Request) {
	s.handleFeedbackAction(w, r, s.admin.CloseFeedback, "feedback-closed")
}

func (s *Server) adminFeedbackReopen(w http.ResponseWriter, r *http.Request) {
	s.handleFeedbackAction(w, r, s.admin.ReopenFeedback, "feedback-reopened")
}

func (s *Server) handleFeedbackAction(
	w http.ResponseWriter,
	r *http.Request,
	action func(context.Context, domain.User, string, string) error,
	status string,
) {
	actor := *userFromContext(r.Context())
	if err := action(r.Context(), actor, r.PathValue("id"), clientIP(r)); err != nil {
		s.renderError(w, r, err)
		return
	}
	next := "/admin/feedback?status=" + status
	if view := strings.TrimSpace(r.FormValue("view")); view != "" {
		next = "/admin/feedback?view=" + url.QueryEscape(view) + "&status=" + status
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}

func (s *Server) adminUsers(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "users")
}

func (s *Server) adminUserDetail(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	query := r.URL.Query()
	detail, err := s.admin.UserDetail(r.Context(), actor, r.PathValue("id"), service.UserDetailFilter{
		AuditAction: query.Get("action"),
		AuditOrder:  query.Get("order"),
		AuditPage:   atoiDefault(query.Get("audit_page"), 1),
		TxKind:      query.Get("kind"),
		TxCardID:    query.Get("card"),
		TxOrder:     query.Get("tx_order"),
		TxID:        query.Get("tx_id"),
		TxFrom:      query.Get("from"),
		TxTo:        query.Get("to"),
		TxPage:      atoiDefault(query.Get("tx_page"), 1),
	})
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, detail.User.Login+" — аналитика — ОТК",
		"Детальная аналитика действий пользователя.", "admin")
	data.AdminUser = detail
	data.AdminSection = "user-detail"
	if err := s.render.Render(w, http.StatusOK, "admin-user-detail", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) adminAudit(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSection(w, r, "audit")
}

func (s *Server) renderAdminSection(w http.ResponseWriter, r *http.Request, section string) {
	actor := *userFromContext(r.Context())
	overview, err := s.admin.Section(r.Context(), actor, section, r.URL.Query().Get("view"))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Панель управления — ОТК", "Управление содержимым сайта.", "admin")
	data.Admin, data.AdminSection = overview, section
	data.Form["upload"] = r.URL.Query().Get("upload")
	data.Form["upload_name"] = r.URL.Query().Get("name")
	if err := s.render.Render(w, http.StatusOK, "admin-dashboard", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) adminPageNew(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if !actor.Role.IsAdmin() {
		s.renderError(w, r, domain.ErrForbidden)
		return
	}
	s.renderAdminPageForm(w, r, http.StatusOK, domain.Page{
		InMenu: true, Published: true, MenuOrder: 100,
	}, nil)
}

func (s *Server) adminPageEdit(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	page, err := s.content.AdminPage(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderAdminPageForm(w, r, http.StatusOK, page, nil)
}

func (s *Server) adminPageSave(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	order, _ := strconv.Atoi(r.FormValue("menu_order"))
	page := domain.Page{
		ID: r.FormValue("id"), Slug: r.FormValue("slug"),
		Title: r.FormValue("title"), Lead: r.FormValue("lead"),
		BodyHTML: r.FormValue("body_html"), ParentSlug: r.FormValue("parent_slug"),
		InMenu: r.FormValue("in_menu") == "on", MenuOrder: order,
		Published: r.FormValue("published") == "on",
		MetaTitle: r.FormValue("meta_title"), MetaDesc: r.FormValue("meta_description"),
	}
	submitted, err := s.content.SavePage(r.Context(), actor, page, clientIP(r))
	if err != nil {
		s.renderAdminPageForm(w, r, http.StatusUnprocessableEntity, submitted, validationFields(err))
		return
	}
	http.Redirect(w, r, "/admin/pages?status=saved", http.StatusSeeOther)
}

func (s *Server) adminPageDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if err := s.content.DeletePage(
		r.Context(), actor, r.PathValue("id"), clientIP(r),
	); err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/pages?status=deleted", http.StatusSeeOther)
}

func (s *Server) renderAdminPageForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	page domain.Page,
	fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	pages, err := s.content.AdminPages(r.Context(), actor)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	title := "Редактирование страницы"
	if page.ID == "" {
		title = "Новая страница"
	}
	data := s.baseData(r, title+" — ОТК", "", "admin")
	data.EditPage, data.Admin.Pages, data.IsNew = page, pages, page.ID == ""
	data.AdminSection = "pages"
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-page-form", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) adminNewsNew(w http.ResponseWriter, r *http.Request) {
	s.renderAdminNewsForm(w, r, http.StatusOK, domain.NewsItem{
		Published: true, PublishedAt: time.Now(),
	}, nil)
}

func (s *Server) adminNewsEdit(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	item, err := s.content.AdminNewsItem(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderAdminNewsForm(w, r, http.StatusOK, item, nil)
}

func (s *Server) adminNewsSave(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	publishedAt, err := time.ParseInLocation(
		"2006-01-02T15:04", r.FormValue("published_at"), time.Local,
	)
	if err != nil {
		publishedAt = time.Now()
	}
	item := domain.NewsItem{
		ID: r.FormValue("id"), CategoryID: r.FormValue("category_id"),
		Slug: r.FormValue("slug"), Title: r.FormValue("title"),
		Excerpt: r.FormValue("excerpt"), BodyHTML: r.FormValue("body_html"),
		CoverURL:  r.FormValue("cover_url"),
		Published: r.FormValue("published") == "on", PublishedAt: publishedAt,
	}
	submitted, err := s.content.SaveNews(r.Context(), actor, item, clientIP(r))
	if err != nil {
		s.renderAdminNewsForm(w, r, http.StatusUnprocessableEntity, submitted, validationFields(err))
		return
	}
	http.Redirect(w, r, "/admin/news?status=saved", http.StatusSeeOther)
}

func (s *Server) adminNewsDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if err := s.content.DeleteNews(
		r.Context(), actor, r.PathValue("id"), clientIP(r),
	); err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/news?status=deleted", http.StatusSeeOther)
}

func (s *Server) renderAdminNewsForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	item domain.NewsItem,
	fields map[string]string,
) {
	categories, err := s.content.NewsCategories(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	title := "Редактирование новости"
	if item.ID == "" {
		title = "Новая новость"
	}
	data := s.baseData(r, title+" — ОТК", "", "admin")
	data.EditNews, data.Categories, data.IsNew = item, categories, item.ID == ""
	data.AdminSection = "news"
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-news-form", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) adminUserCreate(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	role := domain.Role(strings.TrimSpace(r.FormValue("role")))
	_, err := s.auth.CreateStaff(r.Context(), actor, service.RegisterInput{
		Login: r.FormValue("login"), Email: r.FormValue("email"),
		Password: r.FormValue("password"),
	}, role, clientIP(r))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/users?status=user-created", http.StatusSeeOther)
}

func (s *Server) adminUserActive(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	active, _ := strconv.ParseBool(r.FormValue("active"))
	if err := s.auth.SetUserActive(
		r.Context(), actor, r.PathValue("id"), active, clientIP(r),
	); err != nil {
		s.renderError(w, r, err)
		return
	}
	next := strings.TrimSpace(r.FormValue("return_to"))
	if next == "" || !strings.HasPrefix(next, "/admin/users") {
		next = "/admin/users"
	}
	http.Redirect(w, r, next+"?status=user-updated", http.StatusSeeOther)
}

func (s *Server) adminUpload(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	file, header, err := r.FormFile("file")
	if err != nil {
		s.renderError(w, r, domain.ErrValidation)
		return
	}
	defer file.Close()
	upload, err := s.admin.Upload(r.Context(), actor, ports.UploadFile{
		Name: header.Filename, ContentType: header.Header.Get("Content-Type"),
		Size: header.Size, Reader: file,
	}, r.FormValue("title"), clientIP(r))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r,
		"/admin/files?status=saved&upload="+url.QueryEscape(upload.URL)+
			"&name="+url.QueryEscape(upload.Title),
		http.StatusSeeOther,
	)
}

func atoiDefault(value string, fallback int) int {
	parsed, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || parsed < 1 {
		return fallback
	}
	return parsed
}
