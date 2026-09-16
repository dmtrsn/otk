package web

import (
	"context"
	"encoding/json"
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

func TestHolidayThemePublicShellIsActiveOnlyOnPublicPages(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	configureActiveHolidayTheme(repository, domain.HolidayThemeNewYear)

	request := httptest.NewRequest(http.MethodGet, "/cards", nil)
	data := server.baseData(request, "Карты — ОТК", "Описание", "cards")
	if !data.HolidayTheme.Enabled || data.HolidayTheme.Key != domain.HolidayThemeNewYear {
		t.Fatalf("public holiday view = %#v", data.HolidayTheme)
	}
	if data.HolidayTheme.NewYear == nil || data.HolidayTheme.NewYear.SnowDensity != 12 {
		t.Fatalf("public effect metadata = %#v", data.HolidayTheme.NewYear)
	}
	homeData := server.baseData(httptest.NewRequest(http.MethodGet, "/", nil), "ОТК", "Описание", "home")
	if !homeData.HolidayTheme.Enabled || homeData.HolidayTheme.Key != domain.HolidayThemeNewYear {
		t.Fatalf("homepage holiday view = %#v", homeData.HolidayTheme)
	}

	data.Status = http.StatusOK
	data.Message = "Содержимое"
	response := httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "error", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`<meta name="theme-color" content="#0B3B60">`,
		`href="/holiday-theme.css?v=`,
		`class="holiday-theme holiday-theme-new-year" data-holiday-theme="new-year"`,
		`aria-label="Праздничное поздравление"`,
		`&lt;strong&gt;С Новым годом&lt;/strong&gt;`,
		"Счастливых\nпоездок!",
	} {
		if !strings.Contains(body, expected) {
			t.Fatalf("active public output does not contain %q: %s", expected, body)
		}
	}
	for _, obsolete := range []string{"/static/css/new-year.css", "new-year-city-", "new-year-corner-hat", "new-year-snow-"} {
		if strings.Contains(body, obsolete) {
			t.Fatalf("active New Year shell still contains obsolete visual %q: %s", obsolete, body)
		}
	}

	adminRequest := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes", nil)
	adminData := server.baseData(adminRequest, "CMS", "", "admin")
	if adminData.HolidayTheme.Enabled {
		t.Fatalf("admin holiday view = %#v, want disabled", adminData.HolidayTheme)
	}
}

func TestHolidayThemeDisabledAndLookupFailurePreserveDefaultOutput(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	request := httptest.NewRequest(http.MethodGet, "/login", nil)
	data := server.baseData(request, "Вход — ОТК", "", "")
	data.Status = http.StatusOK
	data.Message = "Содержимое"

	response := httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "error", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if !strings.Contains(body, `<meta name="theme-color" content="#0b6aa9">`) ||
		!strings.Contains(body, `<body class="">`) {
		t.Fatalf("disabled output did not preserve default theme: %s", body)
	}
	for _, forbidden := range []string{"/holiday-theme.css", "data-holiday-theme=", "holiday-greeting"} {
		if strings.Contains(body, forbidden) {
			t.Fatalf("disabled output contains %q: %s", forbidden, body)
		}
	}

	repository.stateErr = errors.New("database unavailable")
	data = server.baseData(request, "Вход — ОТК", "", "")
	if data.HolidayTheme.Enabled {
		t.Fatalf("lookup failure holiday view = %#v, want disabled", data.HolidayTheme)
	}
}

func TestHolidayThemeStylesheetEndpointSupportsRevalidationAndDisable(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	configureActiveHolidayTheme(repository, domain.HolidayThemeNewYear)
	handler := server.Handler()

	request := httptest.NewRequest(http.MethodGet, "/holiday-theme.css", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("stylesheet status = %d, want %d", response.Code, http.StatusOK)
	}
	if contentType := response.Header().Get("Content-Type"); contentType != "text/css; charset=utf-8" {
		t.Fatalf("stylesheet Content-Type = %q", contentType)
	}
	if cacheControl := response.Header().Get("Cache-Control"); cacheControl != "public, max-age=0, must-revalidate" {
		t.Fatalf("stylesheet Cache-Control = %q", cacheControl)
	}
	stylesheet := response.Body.String()
	for _, expected := range []string{
		"--blue-700: #0B3B60;",
		"--muted: #132235;",
		"--theme-accent: #C79A2B;",
		"--theme-hero-background-end: #EAF3F8;",
		"--theme-footer-background: #06243C;",
	} {
		if !strings.Contains(stylesheet, expected) {
			t.Fatalf("stylesheet does not contain %q: %s", expected, stylesheet)
		}
	}
	etag := response.Header().Get("ETag")
	if etag == "" {
		t.Fatal("stylesheet ETag is empty")
	}

	request = httptest.NewRequest(http.MethodGet, "/holiday-theme.css", nil)
	request.Header.Set("If-None-Match", etag)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNotModified || response.Body.Len() != 0 {
		t.Fatalf("conditional stylesheet status = %d, body = %q", response.Code, response.Body.String())
	}

	repository.state.Enabled = false
	request = httptest.NewRequest(http.MethodGet, "/holiday-theme.css", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
		t.Fatalf("disabled stylesheet status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestHolidayThemeStylesheetFailsClosedForUntrustedPersistedColor(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	configureActiveHolidayTheme(repository, domain.HolidayThemeNewYear)
	config := repository.configs[domain.HolidayThemeNewYear]
	config.Palette["primary"] = "#0B3B60;}body{display:none"
	repository.configs[domain.HolidayThemeNewYear] = config

	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/holiday-theme.css", nil))
	if response.Code != http.StatusNoContent || response.Body.Len() != 0 {
		t.Fatalf("invalid stylesheet status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestHolidayThemeAdminRequiresAdministrator(t *testing.T) {
	server, _ := newHolidayThemeWebServer(t)
	handler := server.Handler()

	request := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("anonymous status = %d, want %d", response.Code, http.StatusSeeOther)
	}
	if location := response.Header().Get("Location"); location != "/login?status=auth-required" {
		t.Fatalf("anonymous location = %q", location)
	}

	editor := domain.User{ID: "editor-1", Login: "editor", Role: domain.RoleEditor, Active: true}
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &editor))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("editor status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestHolidayThemeAdminRendersSelectedThemeAndSave(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}

	request := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes?theme=spring", nil)
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	for _, expected := range []string{"Праздничные темы", "name=\"petal_count\"", "type=\"color\"", "Оформление выключено"} {
		if !strings.Contains(body, expected) {
			t.Fatalf("GET body does not contain %q", expected)
		}
	}

	form := validHolidayThemeForm(domain.HolidayThemeNewYear)
	form.Set("greeting_title", "<b>С Новым годом</b>")
	request = httptest.NewRequest(http.MethodPost, "/admin/holiday-themes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther {
		t.Fatalf("POST status = %d, want %d; body = %s", response.Code, http.StatusSeeOther, response.Body.String())
	}
	if location := response.Header().Get("Location"); location != "/admin/holiday-themes?theme=new-year&status=holiday-theme-saved" {
		t.Fatalf("POST location = %q", location)
	}
	if !repository.state.Enabled || repository.state.ActiveThemeKey != domain.HolidayThemeNewYear {
		t.Fatalf("saved state = %#v", repository.state)
	}

	request = httptest.NewRequest(http.MethodGet, "/admin/holiday-themes?theme=new-year", nil)
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if !strings.Contains(response.Body.String(), "&lt;b&gt;С Новым годом&lt;/b&gt;") {
		t.Fatalf("saved greeting was not HTML escaped: %s", response.Body.String())
	}
}

func TestHolidayThemeAdminSelectsEveryAdditionalTheme(t *testing.T) {
	server, _ := newHolidayThemeWebServer(t)
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}
	tests := []struct {
		key      domain.HolidayThemeKey
		name     string
		greeting string
	}{
		{domain.HolidayThemeDefendersDay, "День защитника Отечества", "С Днём защитника Отечества!"},
		{domain.HolidayThemeWomensDay, "Международный женский день", "С Международным женским днём!"},
		{domain.HolidayThemeVictoryDay, "День Победы", "С Днём Победы!"},
		{domain.HolidayThemeRussiaDay, "День России", "С Днём России!"},
		{domain.HolidayThemeKnowledgeDay, "День знаний", "С Днём знаний!"},
	}

	for _, test := range tests {
		t.Run(string(test.key), func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes?theme="+string(test.key), nil)
			request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusOK {
				t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
			}
			body := response.Body.String()
			for _, expected := range []string{
				`<input type="hidden" name="theme" value="` + string(test.key) + `">`,
				`value="` + test.greeting + `"`,
				`>` + test.name + `</option>`,
			} {
				if !strings.Contains(body, expected) {
					t.Errorf("selected theme form does not contain %q", expected)
				}
			}
		})
	}
}

func TestHolidayThemeAdminRetiredSelectionFallsBackWithoutStaleOption(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	repository.state = domain.HolidayThemeState{
		Enabled: true, ActiveThemeKey: domain.HolidayThemeKey("national-unity-day"),
	}
	repository.stateExists = true
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}
	request := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes?theme=national-unity-day", nil)
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d", response.Code, http.StatusOK)
	}
	body := response.Body.String()
	if !strings.Contains(body, "Оформление выключено") {
		t.Fatalf("retired selection did not present the neutral fallback: %s", body)
	}
	if strings.Contains(body, `value="national-unity-day"`) || strings.Contains(body, "День народного единства") {
		t.Fatalf("retired theme remains selectable: %s", body)
	}
}

func TestHolidayThemeAdminCanRecoverInvalidSavedConfiguration(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	configureActiveHolidayTheme(repository, domain.HolidayThemeNewYear)
	config := repository.configs[domain.HolidayThemeNewYear]
	config.EffectConfig["snow_density"] = json.RawMessage("99")
	repository.configs[domain.HolidayThemeNewYear] = config
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}
	request := httptest.NewRequest(http.MethodGet, "/admin/holiday-themes?theme=new-year", nil)
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("recovery GET status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	if !strings.Contains(body, "больше не проходят проверку безопасности") ||
		!strings.Contains(body, `name="snow_density" value="12"`) {
		t.Fatalf("recovery form did not show warning and safe defaults: %s", body)
	}
}

func TestHolidayThemeAdminRejectsInvalidConfigurationAndCSRF(t *testing.T) {
	server, _ := newHolidayThemeWebServer(t)
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}

	form := validHolidayThemeForm(domain.HolidayThemeNewYear)
	form.Set("primary", "#12345")
	request := httptest.NewRequest(http.MethodPost, "/admin/holiday-themes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST status = %d, want %d", response.Code, http.StatusUnprocessableEntity)
	}
	if !strings.Contains(response.Body.String(), "Введите цвет в формате #RRGGBB") {
		t.Fatalf("invalid POST did not render palette validation: %s", response.Body.String())
	}

	form = validHolidayThemeForm(domain.HolidayThemeNewYear)
	form.Set("enabled", "invalid")
	request = httptest.NewRequest(http.MethodPost, "/admin/holiday-themes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || !strings.Contains(response.Body.String(), "Некорректное значение переключателя") {
		t.Fatalf("invalid enabled value was not rejected: status = %d, body = %s", response.Code, response.Body.String())
	}

	form = validHolidayThemeForm(domain.HolidayThemeNewYear)
	form.Del("_csrf")
	request = httptest.NewRequest(http.MethodPost, "/admin/holiday-themes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("POST without CSRF status = %d, want %d", response.Code, http.StatusForbidden)
	}
}

func TestHolidayThemeAdminSaveFailureRendersGenericError(t *testing.T) {
	server, repository := newHolidayThemeWebServer(t)
	repository.saveErr = errors.New("sensitive database detail")
	handler := server.Handler()
	admin := domain.User{ID: "00000000-0000-0000-0000-000000000001", Login: "admin", Role: domain.RoleAdmin, Active: true}
	form := validHolidayThemeForm(domain.HolidayThemeNewYear)
	request := httptest.NewRequest(http.MethodPost, "/admin/holiday-themes", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, &admin))
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusInternalServerError {
		t.Fatalf("save failure status = %d, want %d", response.Code, http.StatusInternalServerError)
	}
	if strings.Contains(response.Body.String(), "sensitive database detail") {
		t.Fatalf("save failure exposed internal error: %s", response.Body.String())
	}
	if repository.stateExists {
		t.Fatalf("save failure changed state: %#v", repository.state)
	}
}

func validHolidayThemeForm(key domain.HolidayThemeKey) url.Values {
	form := url.Values{
		"_csrf":             {"token"},
		"theme":             {string(key)},
		"enabled":           {"on"},
		"greeting_title":    {""},
		"greeting_text":     {""},
		"primary":           {"#0B3B60"},
		"primary_dark":      {"#06243C"},
		"accent":            {"#C79A2B"},
		"accent_soft":       {"#F4E4B5"},
		"hero_background":   {"#EAF3F8"},
		"footer_background": {"#06243C"},
		"surface":           {"#FFFFFF"},
		"text":              {"#132235"},
		"effects_enabled":   {"on"},
		"intensity":         {"low"},
		"snow_density":      {"12"},
		"light_twinkle":     {"on"},
	}
	if key == domain.HolidayThemeSpring {
		form.Set("primary", "#2F6B46")
		form.Set("primary_dark", "#1E4930")
		form.Set("accent", "#B64874")
		form.Set("accent_soft", "#F6D9E4")
		form.Set("hero_background", "#F7F5EA")
		form.Set("footer_background", "#1E4930")
		form.Set("text", "#1D2A22")
		form.Set("petal_count", "6")
		form.Set("petal_drift", "on")
		form.Set("botanical_growth", "on")
	}
	return form
}

func newHolidayThemeWebServer(t *testing.T) (*Server, *holidayThemeWebRepository) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := &holidayThemeWebRepository{configs: make(map[domain.HolidayThemeKey]domain.HolidayThemeConfig)}
	audit := &holidayThemeWebAudit{}
	return &Server{
		config:  ServerConfig{PublicURL: "https://example.test", MaxBodyBytes: 1 << 20},
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:  renderer,
		auth:    &service.Auth{},
		content: service.NewContent(holidayThemeWebContentRepository{}, nil, audit, nil, nil),
		holiday: service.NewHolidayThemes(repository, audit, holidayThemeWebClock{}),
		limiter: newRateLimiter(),
	}, repository
}

type holidayThemeWebContentRepository struct {
	ports.ContentRepository
}

type holidayThemeWebRepository struct {
	state       domain.HolidayThemeState
	stateExists bool
	configs     map[domain.HolidayThemeKey]domain.HolidayThemeConfig
	stateErr    error
	configErr   error
	saveErr     error
}

func (r *holidayThemeWebRepository) HolidayThemeState(context.Context) (domain.HolidayThemeState, error) {
	if r.stateErr != nil {
		return domain.HolidayThemeState{}, r.stateErr
	}
	if !r.stateExists {
		return domain.HolidayThemeState{}, domain.ErrNotFound
	}
	return r.state, nil
}

func (r *holidayThemeWebRepository) HolidayThemeConfig(
	_ context.Context,
	key domain.HolidayThemeKey,
) (domain.HolidayThemeConfig, error) {
	if r.configErr != nil {
		return domain.HolidayThemeConfig{}, r.configErr
	}
	config, ok := r.configs[key]
	if !ok {
		return domain.HolidayThemeConfig{}, domain.ErrNotFound
	}
	return config, nil
}

func (r *holidayThemeWebRepository) ListHolidayThemeConfigs(context.Context) ([]domain.HolidayThemeConfig, error) {
	configs := make([]domain.HolidayThemeConfig, 0, len(r.configs))
	for _, config := range r.configs {
		configs = append(configs, config)
	}
	return configs, nil
}

func (r *holidayThemeWebRepository) SaveHolidayTheme(
	_ context.Context,
	state domain.HolidayThemeState,
	config domain.HolidayThemeConfig,
) (domain.HolidayThemeState, error) {
	if r.saveErr != nil {
		return domain.HolidayThemeState{}, r.saveErr
	}
	state.UpdatedAt = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
	r.state, r.stateExists = state, true
	r.configs[config.ThemeKey] = config
	return state, nil
}

type holidayThemeWebAudit struct {
	ports.AuditRepository
}

func (*holidayThemeWebAudit) AppendAudit(context.Context, domain.AuditEntry) error {
	return nil
}

type holidayThemeWebClock struct{}

func (holidayThemeWebClock) Now() time.Time {
	return time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)
}

func configureActiveHolidayTheme(repository *holidayThemeWebRepository, key domain.HolidayThemeKey) {
	updatedAt := time.Date(2026, time.January, 2, 3, 4, 5, 6, time.UTC)
	repository.state = domain.HolidayThemeState{
		Enabled: true, ActiveThemeKey: key, UpdatedAt: updatedAt,
	}
	repository.stateExists = true
	repository.configs[key] = domain.HolidayThemeConfig{
		ThemeKey:      key,
		GreetingTitle: "<strong>С Новым годом</strong>",
		GreetingText:  "Счастливых\nпоездок!",
		Palette: map[string]string{
			"primary":           "#0B3B60",
			"primary_dark":      "#06243C",
			"accent":            "#C79A2B",
			"accent_soft":       "#F4E4B5",
			"hero_background":   "#EAF3F8",
			"footer_background": "#06243C",
			"surface":           "#FFFFFF",
			"text":              "#132235",
		},
		EffectConfig: map[string]json.RawMessage{
			"effects_enabled": json.RawMessage("true"),
			"intensity":       json.RawMessage(`"low"`),
			"snow_density":    json.RawMessage("12"),
			"light_twinkle":   json.RawMessage("true"),
		},
		UpdatedAt: updatedAt.Add(-time.Hour),
	}
}

func TestNewYearPaletteKeepsNativeShadesAndCustomColors(t *testing.T) {
	server, _ := newHolidayThemeWebServer(t)
	settings, err := server.holiday.Settings(context.Background(), domain.User{Role: domain.RoleAdmin})
	if err != nil {
		t.Fatal(err)
	}
	palette := settings.Themes[0].Theme.Palette
	css := HolidayThemeStylesheet(palette, domain.HolidayThemeNewYear)
	for _, token := range []string{"--blue-600: #1382c4;", "--blue-800: #075589;", "--muted: #637685;", "--theme-hero-background-start: #f7fbfe;"} {
		if !strings.Contains(css, token) {
			t.Errorf("native shade missing: %s", token)
		}
		if strings.Contains(HolidayThemeStylesheet(palette, domain.HolidayThemeSpring), token) {
			t.Errorf("New Year shade leaked into another theme: %s", token)
		}
	}
	palette.Primary = "#125080"
	palette.PrimaryDark = "#123456"
	palette.Text = "#102030"
	palette.HeroBackground = "#FAF5ED"
	custom := HolidayThemeStylesheet(palette, domain.HolidayThemeNewYear)
	if custom != HolidayThemeStylesheet(palette) {
		t.Fatal("New Year changed customized palette values")
	}
}
