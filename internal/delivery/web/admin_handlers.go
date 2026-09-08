package web

import (
	"context"
	"encoding/json"
	"errors"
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
	s.renderAdminUsers(w, r, http.StatusOK, nil, nil)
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
	actor := *userFromContext(r.Context())
	query := r.URL.Query()
	filter := service.AuditFilter{
		From: query.Get("from"), To: query.Get("to"), Order: query.Get("sort"),
		Page: atoiDefault(query.Get("page"), 1),
	}
	overview, err := s.admin.Audit(r.Context(), actor, filter)
	if err != nil {
		var validation domain.ValidationErrors
		if errors.As(err, &validation) {
			s.renderAdminAudit(w, r, http.StatusUnprocessableEntity, domain.AdminOverview{
				AuditOrder: auditOrderForView(filter.Order),
				AuditFrom:  strings.TrimSpace(filter.From),
				AuditTo:    strings.TrimSpace(filter.To),
			}, validation.ByField())
			return
		}
		s.renderError(w, r, err)
		return
	}
	s.renderAdminAudit(w, r, http.StatusOK, overview, nil)
}

func (s *Server) renderAdminAudit(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	overview domain.AdminOverview,
	fields map[string]string,
) {
	data := s.baseData(r, "Журнал действий — ОТК", "Административные и пользовательские события.", "admin")
	data.Admin, data.AdminSection = overview, "audit"
	data.Errors = fields
	if err := s.render.Render(w, status, "admin-dashboard", data); err != nil {
		s.renderError(w, r, err)
	}
}

func auditOrderForView(value string) string {
	if strings.TrimSpace(value) == "oldest" {
		return "oldest"
	}
	return "newest"
}

func (s *Server) adminHolidayThemes(w http.ResponseWriter, r *http.Request) {
	s.renderAdminHolidayThemes(w, r, http.StatusOK, r.URL.Query().Get("theme"), nil, nil)
}

func (s *Server) adminHolidayThemesSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.renderAdminHolidayThemes(w, r, http.StatusUnprocessableEntity, "", nil, map[string]string{
			"_form": "Не удалось прочитать отправленные данные. Повторите попытку.",
		})
		return
	}
	actor := *userFromContext(r.Context())
	update, form := holidayThemeUpdateFromForm(r)
	if fields := validateHolidayThemeForm(form); len(fields) > 0 {
		s.renderAdminHolidayThemes(w, r, http.StatusUnprocessableEntity, string(update.ThemeKey), form, fields)
		return
	}
	if _, err := s.holiday.Save(r.Context(), actor, update, clientIP(r)); err != nil {
		var validation domain.ValidationErrors
		if errors.As(err, &validation) {
			s.renderAdminHolidayThemes(w, r, http.StatusUnprocessableEntity, string(update.ThemeKey), form, validation.ByField())
			return
		}
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/holiday-themes?theme="+url.QueryEscape(string(update.ThemeKey))+"&status=holiday-theme-saved", http.StatusSeeOther)
}

func (s *Server) renderAdminHolidayThemes(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	requestedTheme string,
	form, fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	settings, err := s.holiday.Settings(r.Context(), actor)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	selected, ok := selectHolidayTheme(settings, requestedTheme)
	if !ok {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	data := s.baseData(r, "Праздничные темы — ОТК", "Управление праздничным оформлением сайта.", "admin")
	data.HolidayThemes = settings
	data.EditHolidayTheme = selected
	data.HolidayThemeActiveName = holidayThemeName(settings, settings.State.ActiveThemeKey)
	data.AdminSection = "holiday-themes"
	if form == nil {
		form = holidayThemeForm(selected.Theme, settings.State.Enabled)
	}
	data.Form = form
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-holiday-themes", data); err != nil {
		s.renderError(w, r, err)
	}
}

func selectHolidayTheme(
	settings domain.HolidayThemeSettings,
	requested string,
) (domain.HolidayThemeConfiguration, bool) {
	requestedKey := domain.HolidayThemeKey(strings.TrimSpace(requested))
	if requestedKey != "" {
		for _, theme := range settings.Themes {
			if theme.Definition.Key == requestedKey {
				return theme, true
			}
		}
	}
	if settings.State.ActiveThemeKey != "" {
		for _, theme := range settings.Themes {
			if theme.Definition.Key == settings.State.ActiveThemeKey {
				return theme, true
			}
		}
	}
	if len(settings.Themes) == 0 {
		return domain.HolidayThemeConfiguration{}, false
	}
	return settings.Themes[0], true
}

func holidayThemeName(settings domain.HolidayThemeSettings, key domain.HolidayThemeKey) string {
	for _, theme := range settings.Themes {
		if theme.Definition.Key == key {
			return theme.Definition.Name
		}
	}
	if key == "" {
		return "Не выбрана"
	}
	return "Неизвестная тема"
}

func holidayThemeForm(theme domain.ActiveHolidayTheme, enabled bool) map[string]string {
	form := map[string]string{
		"theme":             string(theme.Key),
		"greeting_title":    theme.GreetingTitle,
		"greeting_text":     theme.GreetingText,
		"primary":           theme.Palette.Primary,
		"primary_dark":      theme.Palette.PrimaryDark,
		"accent":            theme.Palette.Accent,
		"accent_soft":       theme.Palette.AccentSoft,
		"hero_background":   theme.Palette.HeroBackground,
		"footer_background": theme.Palette.FooterBackground,
		"surface":           theme.Palette.Surface,
		"text":              theme.Palette.Text,
		"intensity":         string(theme.Effects.Intensity),
	}
	if enabled {
		form["enabled"] = "on"
	}
	if theme.Effects.Enabled {
		form["effects_enabled"] = "on"
	}
	if theme.NewYear != nil {
		form["snow_density"] = strconv.Itoa(theme.NewYear.SnowDensity)
		if theme.NewYear.LightTwinkle {
			form["light_twinkle"] = "on"
		}
	}
	if theme.Spring != nil {
		form["petal_count"] = strconv.Itoa(theme.Spring.PetalCount)
		if theme.Spring.PetalDrift {
			form["petal_drift"] = "on"
		}
		if theme.Spring.BotanicalGrowth {
			form["botanical_growth"] = "on"
		}
	}
	return form
}

func holidayThemeUpdateFromForm(r *http.Request) (domain.HolidayThemeUpdate, map[string]string) {
	form := map[string]string{
		"theme":             r.FormValue("theme"),
		"enabled":           r.FormValue("enabled"),
		"greeting_title":    r.FormValue("greeting_title"),
		"greeting_text":     r.FormValue("greeting_text"),
		"primary":           r.FormValue("primary"),
		"primary_dark":      r.FormValue("primary_dark"),
		"accent":            r.FormValue("accent"),
		"accent_soft":       r.FormValue("accent_soft"),
		"hero_background":   r.FormValue("hero_background"),
		"footer_background": r.FormValue("footer_background"),
		"surface":           r.FormValue("surface"),
		"text":              r.FormValue("text"),
		"effects_enabled":   r.FormValue("effects_enabled"),
		"intensity":         r.FormValue("intensity"),
		"snow_density":      r.FormValue("snow_density"),
		"light_twinkle":     r.FormValue("light_twinkle"),
		"petal_count":       r.FormValue("petal_count"),
		"petal_drift":       r.FormValue("petal_drift"),
		"botanical_growth":  r.FormValue("botanical_growth"),
	}
	key := domain.HolidayThemeKey(form["theme"])
	update := domain.HolidayThemeUpdate{
		Enabled:       form["enabled"] == "on",
		ThemeKey:      key,
		GreetingTitle: form["greeting_title"],
		GreetingText:  form["greeting_text"],
		Palette: map[string]string{
			"primary":           form["primary"],
			"primary_dark":      form["primary_dark"],
			"accent":            form["accent"],
			"accent_soft":       form["accent_soft"],
			"hero_background":   form["hero_background"],
			"footer_background": form["footer_background"],
			"surface":           form["surface"],
			"text":              form["text"],
		},
		EffectConfig: map[string]json.RawMessage{
			"effects_enabled": holidayThemeBooleanValue(form["effects_enabled"]),
			"intensity":       holidayThemeStringValue(form["intensity"]),
		},
	}
	switch key {
	case domain.HolidayThemeNewYear:
		update.EffectConfig["snow_density"] = holidayThemeNumberValue(form["snow_density"])
		update.EffectConfig["light_twinkle"] = holidayThemeBooleanValue(form["light_twinkle"])
	case domain.HolidayThemeSpring:
		update.EffectConfig["petal_count"] = holidayThemeNumberValue(form["petal_count"])
		update.EffectConfig["petal_drift"] = holidayThemeBooleanValue(form["petal_drift"])
		update.EffectConfig["botanical_growth"] = holidayThemeBooleanValue(form["botanical_growth"])
	}
	return update, form
}

func validateHolidayThemeForm(form map[string]string) map[string]string {
	if value := form["enabled"]; value != "" && value != "on" {
		return map[string]string{"enabled": "Некорректное значение переключателя оформления"}
	}
	return nil
}

func holidayThemeBooleanValue(value string) json.RawMessage {
	switch value {
	case "":
		return json.RawMessage("false")
	case "on":
		return json.RawMessage("true")
	default:
		return holidayThemeStringValue(value)
	}
}

func holidayThemeNumberValue(value string) json.RawMessage {
	number, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil {
		return holidayThemeStringValue(value)
	}
	encoded, _ := json.Marshal(number)
	return json.RawMessage(encoded)
}

func holidayThemeStringValue(value string) json.RawMessage {
	encoded, _ := json.Marshal(value)
	return json.RawMessage(encoded)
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

func (s *Server) renderAdminUsers(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form, fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	query := r.URL.Query()
	overview, err := s.admin.Users(r.Context(), actor, domain.UserListFilter{
		Search:  query.Get("q"),
		Deleted: strings.TrimSpace(query.Get("view")) == "deleted",
	}, atoiDefault(query.Get("page"), 1))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Панель управления — ОТК", "Управление содержимым сайта.", "admin")
	data.Admin, data.AdminSection = overview, "users"
	if form != nil {
		data.Form = form
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-dashboard", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) adminPageNew(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if !actor.Role.IsAdmin() {
		s.renderError(w, r, domain.ErrForbidden)
		return
	}
	// A content Page is never added to the header automatically. The legacy
	// menu fields intentionally keep their zero values during Phase 1.
	s.renderAdminPageForm(w, r, http.StatusOK, domain.Page{Published: true}, nil)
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
	page := domain.Page{
		ID: r.FormValue("id"), Slug: r.FormValue("slug"),
		Title: r.FormValue("title"), Lead: r.FormValue("lead"),
		BodyHTML:  r.FormValue("body_html"),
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
		if errors.Is(err, domain.ErrValidation) {
			page, loadErr := s.content.AdminPage(r.Context(), actor, r.PathValue("id"))
			if loadErr != nil {
				s.renderError(w, r, loadErr)
				return
			}
			s.renderAdminPageForm(w, r, http.StatusUnprocessableEntity, page, validationFields(err))
			return
		}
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
	title := "Редактирование страницы"
	if page.ID == "" {
		title = "Новая страница"
	}
	data := s.baseData(r, title+" — ОТК", "", "admin")
	data.EditPage, data.IsNew = page, page.ID == ""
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
	form := map[string]string{
		"login": r.FormValue("login"),
		"email": r.FormValue("email"),
		"role":  r.FormValue("role"),
	}
	role := domain.Role(strings.TrimSpace(form["role"]))
	_, err := s.auth.CreateStaff(r.Context(), actor, service.RegisterInput{
		Login: form["login"], Email: form["email"],
		Password: r.FormValue("password"),
	}, role, clientIP(r))
	if err != nil {
		var validation domain.ValidationErrors
		if errors.As(err, &validation) || errors.Is(err, domain.ErrValidation) || errors.Is(err, domain.ErrConflict) {
			fields := validationFields(err)
			if _, ok := fields["_form"]; !ok {
				fields["_form"] = "Исправьте отмеченные поля и повторите попытку."
			}
			s.renderAdminUsers(w, r, http.StatusUnprocessableEntity, form, fields)
			return
		}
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

func (s *Server) adminUserDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if err := s.auth.DeleteUser(
		r.Context(), actor, r.PathValue("id"), clientIP(r),
	); err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/users?status=user-deleted", http.StatusSeeOther)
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
