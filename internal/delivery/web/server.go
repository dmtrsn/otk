package web

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
)

type ServerConfig struct {
	PublicURL    string
	CookieName   string
	CookieSecure bool
	TrustProxy   bool
	UploadDir    string
	MaxBodyBytes int64
}

type Server struct {
	config     ServerConfig
	logger     *slog.Logger
	render     *Renderer
	auth       *service.Auth
	content    *service.Content
	navigation *service.Navigation
	account    *service.Account
	support    *service.Support
	admin      *service.Admin
	catalog    *service.Catalog
	references *service.References
	holiday    *service.HolidayThemes
	settings   *service.SiteSettings
	health     ports.HealthRepository
	limiter    *rateLimiter
}

type contextKey string

const (
	userContextKey      contextKey = "user"
	csrfContextKey      contextKey = "csrf"
	requestIDContextKey contextKey = "request-id"
	previewCanonicalKey contextKey = "preview-canonical"
)

func NewServer(
	config ServerConfig,
	logger *slog.Logger,
	auth *service.Auth,
	content *service.Content,
	navigation *service.Navigation,
	account *service.Account,
	support *service.Support,
	admin *service.Admin,
	catalog *service.Catalog,
	references *service.References,
	holiday *service.HolidayThemes,
	settings *service.SiteSettings,
	health ports.HealthRepository,
) (*Server, error) {
	renderer, err := NewRenderer()
	if err != nil {
		return nil, err
	}
	return &Server{
		config: config, logger: logger, render: renderer, auth: auth,
		content: content, navigation: navigation, account: account, support: support, admin: admin,
		catalog: catalog, references: references, holiday: holiday, settings: settings,
		health: health, limiter: newRateLimiter(),
	}, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	static, err := StaticFS()
	if err != nil {
		panic(err)
	}
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheFiles(http.FileServer(http.FS(static)))))
	mux.HandleFunc("GET /uploads/", s.serveUpload)

	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	mux.HandleFunc("GET /robots.txt", s.robots)
	mux.HandleFunc("GET /sitemap.xml", s.sitemap)
	mux.HandleFunc("GET /holiday-theme.css", s.holidayThemeCSS)
	mux.HandleFunc("GET /home-transport-card.css", s.homeTransportCardCSS)

	mux.HandleFunc("GET /", s.home)
	mux.HandleFunc("GET /news", s.newsList)
	mux.HandleFunc("GET /news/{slug}", s.newsDetail)
	mux.HandleFunc("GET /cards", s.cards)
	mux.HandleFunc("GET /tariffs", s.tariffs)
	mux.HandleFunc("GET /faq", s.faq)
	mux.HandleFunc("GET /documents", s.documents)
	mux.HandleFunc("GET /contacts", s.contacts)
	mux.Handle("POST /contacts", s.limit("feedback", 5, time.Minute, http.HandlerFunc(s.sendFeedback)))
	mux.HandleFunc("GET /fiscalization", s.fiscalization)
	mux.Handle("POST /fiscalization", s.limit("fiscal", 15, time.Minute, http.HandlerFunc(s.findReceipt)))

	mux.HandleFunc("GET /login", s.loginPage)
	mux.Handle("POST /login", s.limit("login", 8, 10*time.Minute, http.HandlerFunc(s.login)))
	mux.HandleFunc("GET /register", s.registerPage)
	mux.Handle("POST /register", s.limit("register", 5, time.Hour, http.HandlerFunc(s.register)))
	mux.Handle("POST /logout", s.requireUser(http.HandlerFunc(s.logout)))

	mux.Handle("GET /account", s.requireUser(http.HandlerFunc(s.accountPage)))
	mux.Handle("POST /account/cards", s.requireUser(http.HandlerFunc(s.addCard)))
	mux.Handle("POST /account/cards/{id}/delete", s.requireUser(http.HandlerFunc(s.deleteCard)))
	mux.Handle("POST /account/cards/{id}/top-up", s.requireUser(http.HandlerFunc(s.startTopUp)))
	mux.Handle("GET /account/payments/{id}/return", s.requireUser(http.HandlerFunc(s.paymentReturn)))

	mux.Handle("GET /admin", s.requireEditor(http.HandlerFunc(s.adminDashboard)))
	mux.Handle("GET /admin/pages", s.requireEditor(http.HandlerFunc(s.adminPagesList)))
	mux.Handle("GET /admin/pages/new", s.requireEditor(http.HandlerFunc(s.adminPageNew)))
	mux.Handle("GET /admin/pages/{id}", s.requireEditor(http.HandlerFunc(s.adminPageEdit)))
	mux.Handle("GET /admin/pages/{id}/preview", s.requireEditor(http.HandlerFunc(s.adminPagePreview)))
	mux.Handle("POST /admin/pages/save", s.requireEditor(http.HandlerFunc(s.adminPageSave)))
	mux.Handle("POST /admin/pages/{id}/delete", s.requireEditor(http.HandlerFunc(s.adminPageDelete)))
	mux.Handle("GET /admin/navigation", s.requireAdmin(http.HandlerFunc(s.adminNavigationList)))
	mux.Handle("GET /admin/navigation/new", s.requireAdmin(http.HandlerFunc(s.adminNavigationNew)))
	mux.Handle("GET /admin/navigation/{id}", s.requireAdmin(http.HandlerFunc(s.adminNavigationEdit)))
	mux.Handle("POST /admin/navigation/save", s.requireAdmin(http.HandlerFunc(s.adminNavigationSave)))
	mux.Handle("POST /admin/navigation/{id}/delete", s.requireAdmin(http.HandlerFunc(s.adminNavigationDelete)))
	mux.Handle("POST /admin/navigation/{id}/move", s.requireAdmin(http.HandlerFunc(s.adminNavigationMove)))
	mux.Handle("GET /admin/news", s.requireEditor(http.HandlerFunc(s.adminNewsList)))
	mux.Handle("GET /admin/news/new", s.requireEditor(http.HandlerFunc(s.adminNewsNew)))
	mux.Handle("GET /admin/news/{id}", s.requireEditor(http.HandlerFunc(s.adminNewsEdit)))
	mux.Handle("GET /admin/news/{id}/preview", s.requireEditor(http.HandlerFunc(s.adminNewsPreview)))
	mux.Handle("POST /admin/news/save", s.requireEditor(http.HandlerFunc(s.adminNewsSave)))
	mux.Handle("POST /admin/news/{id}/delete", s.requireEditor(http.HandlerFunc(s.adminNewsDelete)))
	mux.Handle("GET /admin/catalog/{kind}", s.requireEditor(http.HandlerFunc(s.adminCatalogList)))
	mux.Handle("GET /admin/catalog/{kind}/new", s.requireEditor(http.HandlerFunc(s.adminCatalogNew)))
	mux.Handle("GET /admin/catalog/{kind}/{id}", s.requireEditor(http.HandlerFunc(s.adminCatalogEdit)))
	mux.Handle("POST /admin/catalog/{kind}/save", s.requireEditor(http.HandlerFunc(s.adminCatalogSave)))
	mux.Handle("POST /admin/catalog/{kind}/{id}/delete", s.requireEditor(http.HandlerFunc(s.adminCatalogDelete)))
	mux.Handle("GET /admin/references/{kind}", s.requireAdmin(http.HandlerFunc(s.adminReferences)))
	mux.Handle("POST /admin/references/{kind}/save", s.requireAdmin(http.HandlerFunc(s.adminReferenceSave)))
	mux.Handle("POST /admin/references/{kind}/{id}/delete", s.requireAdmin(http.HandlerFunc(s.adminReferenceDelete)))
	mux.Handle("GET /admin/files", s.requireEditor(http.HandlerFunc(s.adminFiles)))
	mux.Handle("GET /admin/feedback", s.requireEditor(http.HandlerFunc(s.adminFeedback)))
	mux.Handle("POST /admin/feedback/{id}/claim", s.requireEditor(http.HandlerFunc(s.adminFeedbackClaim)))
	mux.Handle("POST /admin/feedback/{id}/close", s.requireEditor(http.HandlerFunc(s.adminFeedbackClose)))
	mux.Handle("POST /admin/feedback/{id}/reopen", s.requireEditor(http.HandlerFunc(s.adminFeedbackReopen)))
	mux.Handle("GET /admin/users", s.requireAdmin(http.HandlerFunc(s.adminUsers)))
	mux.Handle("GET /admin/users/{id}", s.requireAdmin(http.HandlerFunc(s.adminUserDetail)))
	mux.Handle("GET /admin/audit", s.requireAdmin(http.HandlerFunc(s.adminAudit)))
	mux.Handle("GET /admin/holiday-themes", s.requireAdmin(http.HandlerFunc(s.adminHolidayThemes)))
	mux.Handle("GET /admin/site-settings", s.requireAdmin(http.HandlerFunc(s.adminSiteSettings)))
	mux.Handle("GET /admin/home-transport-card-preview.css", s.requireAdmin(http.HandlerFunc(s.homeTransportCardPreviewCSS)))
	mux.Handle("POST /admin/users", s.requireAdmin(http.HandlerFunc(s.adminUserCreate)))
	mux.Handle("POST /admin/users/{id}/active", s.requireAdmin(http.HandlerFunc(s.adminUserActive)))
	mux.Handle("POST /admin/users/{id}/delete", s.requireAdmin(http.HandlerFunc(s.adminUserDelete)))
	mux.Handle("POST /admin/holiday-themes", s.requireAdmin(http.HandlerFunc(s.adminHolidayThemesSave)))
	mux.Handle("POST /admin/site-settings", s.requireAdmin(http.HandlerFunc(s.adminSiteSettingsSave)))
	mux.Handle("POST /admin/uploads", s.requireEditor(http.HandlerFunc(s.adminUpload)))

	mux.HandleFunc("GET /{slug}", s.staticPage)

	var handler http.Handler = mux
	handler = s.authenticate(handler)
	handler = s.csrf(handler)
	handler = s.maxBody(handler)
	handler = s.securityHeaders(handler)
	handler = s.accessLog(handler)
	handler = s.proxyHeaders(handler)
	handler = s.requestID(handler)
	handler = s.recoverer(handler)
	return handler
}

func (s *Server) baseData(r *http.Request, title, description, active string) ViewData {
	var navigationItems []domain.NavigationItem
	if s.navigation != nil {
		items, err := s.navigation.PublicItems(r.Context())
		if err != nil {
			s.logger.Error("load navigation", "error", err, "request_id", requestID(r))
		} else {
			navigationItems = items
		}
	}
	branding := service.DefaultSiteBranding()
	contacts := service.DefaultSiteContacts()
	footer := service.DefaultSiteFooter()
	homeTransportCard := service.DefaultHomeTransportCard()
	if s.settings != nil {
		loadedBranding, loadedContacts, loadedFooter, loadedHomeTransportCard, settingsErr := s.settings.Public(r.Context())
		branding, contacts, footer, homeTransportCard = loadedBranding, loadedContacts, loadedFooter, loadedHomeTransportCard
		if settingsErr != nil {
			s.logger.Error("load public site settings", "error", settingsErr, "request_id", requestID(r))
		}
	}
	canonicalPath := r.URL.Path
	if previewPath, ok := r.Context().Value(previewCanonicalKey).(string); ok && previewPath != "" {
		canonicalPath = previewPath
	}
	data := ViewData{
		Title: title, Description: description,
		Canonical: s.config.PublicURL + canonicalPath,
		Active:    active, Year: time.Now().Year(),
		RequestID: requestID(r), CSRF: csrfToken(r),
		Notice: noticeText(r.URL.Query().Get("status")),
		User:   userPointer(r), Menu: buildMenu(navigationItems, active, r.URL.Path),
		Form: map[string]string{}, Errors: map[string]string{},
		Branding: branding, Contacts: contacts, Footer: footer,
		HomeTransportCardVisual: TransportCardVisualView{Card: homeTransportCard},
	}
	if active == "home" || r.URL.Path == "/admin/site-settings" {
		data.TransportCardStylesheetURL = homeTransportCardStylesheetURL(homeTransportCard)
	}
	data.HolidayTheme = s.publicHolidayTheme(r)
	data.HomeTransportCardVisual.NewYearHat = active == "home" && data.HolidayTheme.Key == domain.HolidayThemeNewYear
	return data
}

func buildMenu(items []domain.NavigationItem, active, requestPath string) []MenuItem {
	roots := make([]MenuItem, 0)
	indices := make(map[string]int)
	for _, item := range items {
		if item.ParentID != "" {
			continue
		}
		indices[item.ID] = len(roots)
		itemActive := navigationItemActive(item, active, requestPath)
		roots = append(roots, MenuItem{
			Item: item, URL: navigationDestination(item), Active: itemActive, SectionActive: itemActive,
		})
	}
	for _, item := range items {
		if item.ParentID == "" {
			continue
		}
		if index, ok := indices[item.ParentID]; ok {
			itemActive := navigationItemActive(item, active, requestPath)
			roots[index].Children = append(roots[index].Children, MenuItem{
				Item: item, URL: navigationDestination(item), Active: itemActive, SectionActive: itemActive,
			})
			if itemActive {
				roots[index].SectionActive = true
			}
		}
	}
	sort.SliceStable(roots, func(i, j int) bool {
		if roots[i].Item.SortOrder == roots[j].Item.SortOrder {
			return roots[i].Item.ID < roots[j].Item.ID
		}
		return roots[i].Item.SortOrder < roots[j].Item.SortOrder
	})
	for rootIndex := range roots {
		sort.SliceStable(roots[rootIndex].Children, func(i, j int) bool {
			if roots[rootIndex].Children[i].Item.SortOrder == roots[rootIndex].Children[j].Item.SortOrder {
				return roots[rootIndex].Children[i].Item.ID < roots[rootIndex].Children[j].Item.ID
			}
			return roots[rootIndex].Children[i].Item.SortOrder < roots[rootIndex].Children[j].Item.SortOrder
		})
	}
	return roots
}

func navigationItemActive(item domain.NavigationItem, active, requestPath string) bool {
	switch item.TargetType {
	case domain.NavigationTargetPage:
		return item.PageSlug == active
	case domain.NavigationTargetCustomURL:
		parsed, err := url.Parse(item.CustomURL)
		return err == nil && !parsed.IsAbs() && parsed.Path == requestPath
	default:
		return false
	}
}

func (s *Server) renderError(w http.ResponseWriter, r *http.Request, err error) {
	status := http.StatusInternalServerError
	title := "Не удалось выполнить запрос"
	message := "Попробуйте ещё раз позднее."
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status, title, message = http.StatusNotFound, "Страница не найдена", "Проверьте адрес или вернитесь на главную."
	case errors.Is(err, domain.ErrForbidden):
		status, title, message = http.StatusForbidden, "Доступ ограничен", "У вашей учётной записи нет прав для этого действия."
	case errors.Is(err, domain.ErrUnauthorized):
		http.Redirect(w, r, "/login?status=auth-required", http.StatusSeeOther)
		return
	case errors.Is(err, domain.ErrExternalService):
		status, title, message = http.StatusServiceUnavailable, "Сервис временно недоступен", "Данные сохранены. Повторите попытку через несколько минут."
	case errors.Is(err, domain.ErrValidation):
		status, title, message = http.StatusUnprocessableEntity, "Проверьте данные", "Некоторые поля заполнены неверно."
	}
	if status >= 500 {
		s.logger.Error("request failed", "error", err, "request_id", requestID(r), "path", r.URL.Path)
	}
	data := s.baseData(r, title, message, "")
	data.Status, data.Message = status, message
	if renderErr := s.render.Render(w, status, "error", data); renderErr != nil {
		s.logger.Error("render error page", "error", renderErr)
		http.Error(w, title, status)
	}
}

func (s *Server) requireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if userFromContext(r.Context()) == nil {
			http.Redirect(w, r, "/login?status=auth-required", http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireEditor(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userFromContext(r.Context())
		if user == nil {
			http.Redirect(w, r, "/login?status=auth-required", http.StatusSeeOther)
			return
		}
		if !user.Role.CanEdit() {
			s.renderError(w, r, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := userFromContext(r.Context())
		if user == nil {
			http.Redirect(w, r, "/login?status=auth-required", http.StatusSeeOther)
			return
		}
		if !user.Role.IsAdmin() {
			s.renderError(w, r, domain.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(s.config.CookieName)
		if err == nil && cookie.Value != "" {
			user, authErr := s.auth.Authenticate(r.Context(), cookie.Value)
			if authErr == nil {
				r = r.WithContext(context.WithValue(r.Context(), userContextKey, &user))
			} else if !errors.Is(authErr, domain.ErrUnauthorized) {
				s.logger.Warn("session lookup", "error", authErr, "request_id", requestID(r))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) csrf(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := ""
		if cookie, err := r.Cookie("otk_csrf"); err == nil {
			token = cookie.Value
		}
		if token == "" {
			token = randomToken(32)
			http.SetCookie(w, &http.Cookie{
				Name: "otk_csrf", Value: token, Path: "/", HttpOnly: true,
				Secure: s.config.CookieSecure, SameSite: http.SameSiteLaxMode,
				MaxAge: 86400,
			})
		}
		r = r.WithContext(context.WithValue(r.Context(), csrfContextKey, token))
		if r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions {
			submitted := r.Header.Get("X-CSRF-Token")
			if submitted == "" {
				if err := r.ParseMultipartForm(s.config.MaxBodyBytes); err != nil &&
					!errors.Is(err, http.ErrNotMultipart) {
					s.renderError(w, r, domain.ErrValidation)
					return
				}
				submitted = r.FormValue("_csrf")
			}
			if !sameToken(token, submitted) {
				s.logger.Warn("csrf rejected", "path", r.URL.Path, "request_id", requestID(r))
				s.renderError(w, r, domain.ErrForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) maxBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, s.config.MaxBodyBytes)
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy",
			"default-src 'self'; img-src 'self' data: https:; style-src 'self'; script-src 'self'; "+
				"font-src 'self'; connect-src 'self'; frame-src https://yandex.ru https://yandex.com; "+
				"base-uri 'self'; form-action 'self' https://*.sberbank.ru; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) proxyHeaders(next http.Handler) http.Handler {
	if !s.config.TrustProxy {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if forwarded := net.ParseIP(strings.TrimSpace(r.Header.Get("X-Real-IP"))); forwarded != nil {
			r = r.Clone(r.Context())
			r.RemoteAddr = net.JoinHostPort(forwarded.String(), "0")
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := randomToken(12)
		w.Header().Set("X-Request-ID", id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDContextKey, id)))
	})
}

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Info("http request",
			"method", r.Method, "path", r.URL.Path, "status", recorder.status,
			"bytes", recorder.bytes, "duration_ms", time.Since(started).Milliseconds(),
			"ip", clientIP(r), "request_id", requestID(r),
		)
	})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if value := recover(); value != nil {
				s.logger.Error("panic", "value", value, "stack", string(debug.Stack()), "request_id", requestID(r))
				s.renderError(w, r, fmt.Errorf("panic: %v", value))
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) limit(name string, allowed int, window time.Duration, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.limiter.Allow(name+":"+clientIP(r), allowed, window) {
			w.Header().Set("Retry-After", fmt.Sprint(int(window.Seconds())))
			data := s.baseData(r, "Слишком много запросов", "Повторите попытку позднее.", "")
			data.Status = http.StatusTooManyRequests
			data.Message = "Слишком много попыток. Подождите и попробуйте снова."
			_ = s.render.Render(w, http.StatusTooManyRequests, "error", data)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) serveUpload(w http.ResponseWriter, r *http.Request) {
	relative := filepath.Clean(strings.TrimPrefix(r.URL.Path, "/uploads/"))
	root, err := filepath.Abs(s.config.UploadDir)
	if err != nil || relative == "." || strings.HasPrefix(relative, "..") {
		http.NotFound(w, r)
		return
	}
	target := filepath.Join(root, relative)
	if !strings.HasPrefix(target, root+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}
	info, err := os.Stat(target)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	if contentType := mime.TypeByExtension(filepath.Ext(target)); contentType != "" {
		w.Header().Set("Content-Type", contentType)
	}
	w.Header().Set("Cache-Control", "public, max-age=86400")
	http.ServeFile(w, r, target)
}

func (s *Server) live(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.health.Ping(ctx); err != nil {
		http.Error(w, `{"status":"unavailable"}`, http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) robots(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintf(w, "User-agent: *\nAllow: /\nDisallow: /admin\nDisallow: /account\nSitemap: %s/sitemap.xml\n", s.config.PublicURL)
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	menu, err := s.navigation.PublicItems(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	fmt.Fprint(w, `<?xml version="1.0" encoding="UTF-8"?><urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">`)
	fmt.Fprintf(w, "<url><loc>%s/</loc></url>", s.config.PublicURL)
	seen := map[string]struct{}{"/": {}}
	for _, item := range menu {
		if item.TargetType == domain.NavigationTargetNone {
			continue
		}
		path := navigationDestination(item)
		parsed, parseErr := url.Parse(path)
		if parseErr != nil || parsed.IsAbs() || !strings.HasPrefix(parsed.Path, "/") {
			continue
		}
		path = parsed.EscapedPath()
		if parsed.RawQuery != "" {
			path += "?" + parsed.RawQuery
		}
		if _, duplicate := seen[path]; duplicate {
			continue
		}
		seen[path] = struct{}{}
		fmt.Fprintf(w, "<url><loc>%s%s</loc></url>", s.config.PublicURL, path)
	}
	fmt.Fprint(w, "</urlset>")
}

func userFromContext(ctx context.Context) *domain.User {
	user, _ := ctx.Value(userContextKey).(*domain.User)
	return user
}

func userPointer(r *http.Request) *domain.User {
	return userFromContext(r.Context())
}

func csrfToken(r *http.Request) string {
	token, _ := r.Context().Value(csrfContextKey).(string)
	return token
}

func requestID(r *http.Request) string {
	id, _ := r.Context().Value(requestIDContextKey).(string)
	return id
}

func randomToken(size int) string {
	value := make([]byte, size)
	if _, err := rand.Read(value); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(value)
}

func sameToken(expected, actual string) bool {
	if len(expected) == 0 || len(expected) != len(actual) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) == 1
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func noticeText(code string) string {
	switch code {
	case "registered":
		return "Учётная запись создана. Добро пожаловать!"
	case "logged-out":
		return "Вы вышли из личного кабинета."
	case "auth-required":
		return "Войдите, чтобы продолжить."
	case "card-added":
		return "Транспортная карта добавлена."
	case "card-deleted":
		return "Транспортная карта удалена."
	case "payment-paid":
		return "Платёж выполнен. Пополнение передано в транспортную систему."
	case "payment-pending":
		return "Платёж ещё обрабатывается."
	case "feedback-sent":
		return "Обращение отправлено. Подтверждение придёт на вашу почту."
	case "saved":
		return "Изменения сохранены."
	case "deleted":
		return "Материал удалён."
	case "user-created":
		return "Сотрудник добавлен."
	case "user-updated":
		return "Статус пользователя изменён."
	case "user-deleted":
		return "Пользователь удалён. История операций сохранена."
	case "feedback-claimed":
		return "Обращение взято в работу."
	case "feedback-closed":
		return "Обращение закрыто."
	case "feedback-reopened":
		return "Обращение снова открыто."
	case "holiday-theme-saved":
		return "Настройки праздничной темы сохранены."
	case "site-settings-saved":
		return "Настройки сайта сохранены."
	case "navigation-saved":
		return "Пункт навигации сохранён."
	case "navigation-deleted":
		return "Пункт навигации удалён. Связанная страница сохранена."
	case "navigation-moved":
		return "Порядок навигации изменён."
	default:
		return ""
	}
}

func cacheFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status      int
	bytes       int
	wroteHeader bool
}

func (w *statusRecorder) WriteHeader(status int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusRecorder) Write(payload []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	written, err := w.ResponseWriter.Write(payload)
	w.bytes += written
	return written, err
}

type rateEntry struct {
	count   int
	expires time.Time
}

type rateLimiter struct {
	mu      sync.Mutex
	entries map[string]rateEntry
}

func newRateLimiter() *rateLimiter {
	return &rateLimiter{entries: make(map[string]rateEntry)}
}

func (l *rateLimiter) Allow(key string, limit int, window time.Duration) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	entry := l.entries[key]
	if now.After(entry.expires) {
		entry = rateEntry{expires: now.Add(window)}
	}
	entry.count++
	l.entries[key] = entry
	if len(l.entries) > 10_000 {
		for currentKey, current := range l.entries {
			if now.After(current.expires) {
				delete(l.entries, currentKey)
			}
		}
	}
	return entry.count <= limit
}
