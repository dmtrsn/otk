package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
	"golang.org/x/net/html"
)

func TestTemplatesParse(t *testing.T) {
	t.Parallel()
	if _, err := NewRenderer(); err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
}

func TestTemplatesExposeHolidayDecorationHooks(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for page, view := range renderer.templates {
		for _, hook := range []string{
			"holiday-header-decoration",
			"holiday-footer-decoration",
			"holiday-home-decoration",
		} {
			if view.Lookup(hook) == nil {
				t.Errorf("template %s does not expose %s", page, hook)
			}
		}
	}
}

func TestTemplatesExecute(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	user := domain.User{ID: "user-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	page := domain.Page{ID: "page-1", Slug: "about", Title: "О компании", BodyHTML: "<p>Текст</p>", Published: true}
	news := domain.NewsItem{
		ID: "news-1", Slug: "news", Title: "Новость", Excerpt: "Анонс",
		BodyHTML: "<p>Текст</p>", Published: true, PublishedAt: now,
	}
	card := domain.TransportCard{
		ID: "card-1", UserID: user.ID, MaskedNumber: "•••• 1234",
		Name: "Карта", City: "Самара", BalanceKopeks: 10000, LastSyncedAt: now,
	}
	payment := domain.Payment{
		ID: "payment-1", UserID: user.ID, CardID: card.ID,
		AmountKopeks: 50000, Status: domain.PaymentPaid, CreatedAt: now,
	}
	data := ViewData{
		Title: "ОТК", Description: "Описание", Canonical: "https://example.test",
		Year: now.Year(), CSRF: "token", User: &user,
		Form: map[string]string{}, Errors: map[string]string{},
		Branding: service.DefaultSiteBranding(),
		Footer:   service.DefaultSiteFooter(),
		Page:     page, EditPage: page, EditNews: news,
		Home: domain.HomeContent{
			Page: page, News: []domain.NewsItem{news},
			FAQs:         []domain.FAQ{{Question: "Вопрос?", Answer: "Ответ."}},
			CardProducts: []domain.CardProduct{{Name: "Карта", City: "Самара"}},
		},
		NewsPage:   domain.NewsPage{Items: []domain.NewsItem{news}, Page: 1, TotalPages: 1},
		NewsItem:   news,
		Categories: []domain.NewsCategory{{ID: "category-1", Slug: "company", Name: "Компания"}},
		FAQs:       []domain.FAQ{{Question: "Вопрос?", Answer: "Ответ."}},
		Documents:  []domain.Document{{Title: "Документ", FileURL: "/rules", FileType: "HTML"}},
		Offices:    []OfficeView{{Office: domain.Office{City: "Самара", Name: "Офис", Address: "Адрес"}}},
		Products:   []domain.CardProduct{{Name: "Карта", City: "Самара"}},
		Tariffs:    []domain.Tariff{{Name: "Тариф", City: "Самара", PriceKopeks: 4000}},
		Cities:     []domain.City{{ID: "city-1", Name: "Самара", Enabled: true}},
		Receipt:    &domain.Receipt{Number: "1", AmountKopeks: 4000, PaidAt: now},
		Account: domain.AccountOverview{
			Cards:    []domain.TransportCard{card},
			Trips:    map[string][]domain.Trip{card.ID: {{Route: "24", OccurredAt: now}}},
			Payments: []domain.Payment{payment},
		},
		Admin: domain.AdminOverview{
			Pages: []domain.Page{page}, News: []domain.NewsItem{news},
			Users: []domain.User{user},
			Feedback: []domain.Feedback{{
				Topic: "Тема", Message: "Текст", Status: domain.FeedbackNew,
			}},
			FeedbackView:   "open",
			FeedbackCounts: domain.FeedbackCounts{Total: 2, New: 1, InProgress: 1, Mine: 1},
			AuditEntries: []domain.AuditEntry{{
				Action: "update", Entity: "page", ActorLogin: "admin",
				Metadata: map[string]string{"slug": "about"}, CreatedAt: now,
			}},
		},
		AdminUser: domain.AdminUserDetail{
			User: user,
			Summary: domain.UserAuditSummary{
				TotalActions: 3, LoginCount: 1, LastLoginAt: now, LastActionAt: now,
			},
			AuditEntries: []domain.AuditEntry{{
				Action: "login", Entity: "session", CreatedAt: now,
			}},
			Cards:    []domain.TransportCard{card},
			Payments: []domain.Payment{payment},
			Transactions: []domain.CardTransaction{{
				Kind: domain.TxKindTopUp, ID: payment.ID, CardID: card.ID,
				CardMask: card.MaskedNumber, CardName: card.Name,
				AmountKopeks: payment.AmountKopeks, Status: payment.Status,
				Title: "Пополнение", OccurredAt: now,
			}, {
				Kind: domain.TxKindTrip, ID: "trip-1", CardID: card.ID,
				CardMask: card.MaskedNumber, CardName: card.Name,
				AmountKopeks: 3500, Title: "24", Detail: "Автобус",
				OccurredAt: now,
			}},
			PaidTotal: payment.AmountKopeks, SpentTotal: 3500,
			PaymentCount: 1, TripCount: 1,
			TxPage: 1, TxTotalPages: 1, TxTotal: 2,
			AuditPage: 1, AuditTotalPages: 1, AuditTotal: 1,
		},
		AdminSection: "home",
		AuthMode:     "register",
	}
	for name, view := range renderer.templates {
		name, view := name, view
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			if err := view.ExecuteTemplate(&output, "layout", data); err != nil {
				t.Fatalf("execute %s: %v", name, err)
			}
			if output.Len() == 0 {
				t.Fatalf("execute %s returned empty output", name)
			}
		})
	}
}

func TestSharedLayoutRendersConfiguredAndDefaultBranding(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name      string
		branding  domain.SiteBranding
		expected  []string
		forbidden []string
	}{
		{
			name:     "default",
			branding: service.DefaultSiteBranding(),
			expected: []string{
				`<link rel="icon" href="/static/img/favicon.svg" type="image/svg&#43;xml">`,
				`class="brand-mark" src="/static/img/logo.svg"`,
				`<strong>ОТК</strong><small>Объединенная транспортная карта</small>`,
			},
			forbidden: []string{`class="brand-mark-configured"`, `<svg class="brand-mark"`},
		},
		{
			name: "configured raster",
			branding: domain.SiteBranding{
				LogoURL: "/uploads/brand.png?revision=2", FaviconURL: "/uploads/brand.png?revision=2",
				FaviconMIME: "image/png", LogoConfigured: true,
				ShortName: "ГородКарта", FullName: "Городская транспортная карта",
			},
			expected: []string{
				`<link rel="icon" href="/uploads/brand.png?revision=2" type="image/png">`,
				`class="brand-mark brand-mark-configured" src="/uploads/brand.png?revision=2"`,
				`data-fallback-src="/static/img/logo.svg"`,
				`<strong>ГородКарта</strong><small>Городская транспортная карта</small>`,
			},
			forbidden: []string{
				`<link rel="icon" href="/static/img/favicon.svg"`,
				`<svg class="brand-mark"`,
			},
		},
	}

	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			response := httptest.NewRecorder()
			data := ViewData{
				Title: "ОТК", Year: 2026, Status: 200, Message: "Содержимое",
				Branding: test.branding, Form: map[string]string{}, Errors: map[string]string{},
			}
			if err := renderer.Render(response, 200, "error", data); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			for _, expected := range test.expected {
				if !strings.Contains(body, expected) {
					t.Errorf("output does not contain %q", expected)
				}
			}
			for _, forbidden := range test.forbidden {
				if strings.Contains(body, forbidden) {
					t.Errorf("output contains obsolete branding %q", forbidden)
				}
			}
			if count := strings.Count(body, ` src="`+test.branding.LogoURL+`"`); count != 2 {
				t.Errorf("logo render count = %d, want header and footer", count)
			}
			if count := strings.Count(body, `<strong>`+test.branding.ShortName+`</strong><small>`+test.branding.FullName+`</small>`); count != 2 {
				t.Errorf("brand-name render count = %d, want header and footer", count)
			}
		})
	}
}

func TestSharedLayoutRendersConfiguredFooterAndGlobalContacts(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	data := ViewData{
		Title: "ОТК", Year: 2026, Status: 200, Message: "Содержимое",
		Branding: service.DefaultSiteBranding(),
		Contacts: domain.SiteContacts{
			SupportPhone: "+7 (846) 111-22-33", PhoneDial: "+78461112233",
			SupportEmail: "help@example.test",
		},
		Footer: domain.SiteFooter{
			CompanyName: "ООО «Тестовый оператор»", Description: "Оплата проезда для пассажиров.",
			Address: "Самара, ул. Тестовая, д. 1",
		},
		Form: map[string]string{}, Errors: map[string]string{},
	}
	if err := renderer.Render(response, 200, "error", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Оплата проезда для пассажиров.", "© 2026 ООО «Тестовый оператор»", "Самара, ул. Тестовая, д. 1",
		`href="tel:&#43;78461112233">&#43;7 (846) 111-22-33`, `href="mailto:help@example.test">help@example.test`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("footer output does not contain %q", expected)
		}
	}
	for _, forbidden := range []string{`href="tel:+79297076138"`, `href="mailto:info@s-otk.ru"`} {
		if strings.Contains(body, forbidden) {
			t.Errorf("footer output contains hard-coded contact %q", forbidden)
		}
	}
}

func TestManagedHeaderDropdownSemanticsAndActiveState(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	data := ViewData{
		Title: "ОТК", Year: 2026, Status: http.StatusOK, Message: "Содержимое",
		Branding: service.DefaultSiteBranding(), Form: map[string]string{}, Errors: map[string]string{},
		Menu: []MenuItem{
			{
				Item: domain.NavigationItem{
					ID: "passengers", Label: "Пассажирам", TargetType: domain.NavigationTargetPage,
					PageSlug: "home", PagePublished: true, Enabled: true,
				},
				URL: "/", SectionActive: true,
				Children: []MenuItem{{
					Item: domain.NavigationItem{
						ID: "bank-cards", Label: "Банковские карты", TargetType: domain.NavigationTargetPage,
						PageSlug: "bank-cards", PagePublished: true, Enabled: true,
					},
					URL: "/bank-cards", Active: true, SectionActive: true,
				}},
			},
			{
				Item: domain.NavigationItem{
					ID: "help", Label: "Справка", TargetType: domain.NavigationTargetNone, Enabled: true,
				},
				Children: []MenuItem{{
					Item: domain.NavigationItem{
						ID: "contacts", Label: "Контакты", TargetType: domain.NavigationTargetCustomURL,
						CustomURL: "/contacts", Enabled: true,
					},
					URL: "/contacts",
				}},
			},
		},
	}
	if err := renderer.Render(response, http.StatusOK, "error", data); err != nil {
		t.Fatal(err)
	}
	navigation := headerNavigation(response.Body.String())
	for _, expected := range []string{
		`class="nav-parent-link section-active" href="/">Пассажирам</a>`,
		`class="submenu-toggle" type="button" aria-expanded="false" aria-controls="navigation-submenu-passengers"`,
		`class="active" href="/bank-cards" aria-current="page">Банковские карты</a>`,
		`class="nav-group-toggle submenu-toggle" type="button" aria-expanded="false" aria-controls="navigation-submenu-help"`,
		`<span>Справка</span>`,
	} {
		if !strings.Contains(navigation, expected) {
			t.Errorf("managed navigation does not contain %q: %s", expected, navigation)
		}
	}
	for _, forbidden := range []string{`href="#"`, `href="">Справка</a>`, `href="Группа без ссылки"`} {
		if strings.Contains(navigation, forbidden) {
			t.Errorf("managed navigation contains fake no-link target %q: %s", forbidden, navigation)
		}
	}
	if !strings.Contains(response.Body.String(), `class="brand" href="/"`) {
		t.Error("header logo no longer links to the home route")
	}

	css, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	javascript, err := assets.ReadFile("static/js/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		".has-submenu:hover:not(.submenu-closed) .submenu",
		".has-submenu:not(.linkless-submenu):focus-within:not(.submenu-closed) .submenu",
		".has-submenu.submenu-open .submenu",
		".nav-group-toggle",
		".nav-group-toggle.submenu-toggle {\n  width: auto;\n  height: auto;\n  gap: .35rem;\n  margin-left: 0;\n  padding: .72rem .66rem;\n  color: #314a5b;",
		".nav-group-toggle.submenu-toggle svg {\n  color: var(--muted);",
		".has-submenu.submenu-open > .nav-group-toggle",
		"box-shadow: 0 0 0 2px rgba(11, 106, 169, .16);",
		".slug-input input:focus {\n  border-color: var(--blue-700);",
		".icon-button[data-copy]:focus-visible",
		"grid-column: 1 / -1",
	} {
		if !strings.Contains(string(css), expected) {
			t.Errorf("responsive dropdown CSS does not contain %q", expected)
		}
	}
	for _, expected := range []string{
		`document.querySelectorAll(".has-submenu")`,
		`button.setAttribute("aria-expanded", String(open))`,
		`if (event.key !== "Escape") return`,
	} {
		if !strings.Contains(string(javascript), expected) {
			t.Errorf("dropdown behavior does not contain %q", expected)
		}
	}
}

func TestPageEditorHasNoLegacyHeaderControls(t *testing.T) {
	t.Parallel()
	templateSource, err := assets.ReadFile("templates/admin-page-form.gohtml")
	if err != nil {
		t.Fatal(err)
	}
	for _, obsolete := range []string{"in_menu", "menu_order", "parent_slug", "Показывать в меню", "Показывать в шапке"} {
		if strings.Contains(string(templateSource), obsolete) {
			t.Errorf("Page editor still contains legacy navigation control %q", obsolete)
		}
	}
}

func TestAdminNavigationIncludesSiteSettingsForAdministrators(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	admin := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	response := httptest.NewRecorder()
	data := ViewData{
		Title: "CMS", Year: 2026, User: &admin, AdminSection: "site-settings",
		Branding: service.DefaultSiteBranding(), Form: map[string]string{}, Errors: map[string]string{},
	}
	if err := renderer.Render(response, 200, "admin-dashboard", data); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(response.Body.String(), `class="active" href="/admin/site-settings"`) ||
		!strings.Contains(response.Body.String(), "Настройки сайта") {
		t.Fatalf("admin navigation does not expose site settings: %s", response.Body.String())
	}
}

func TestNormalAdminPagesRenderTheSharedShellWithTheirActiveSection(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	admin := domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	data := ViewData{
		Title: "CMS", Year: 2026, CSRF: "token", User: &admin,
		Branding: service.DefaultSiteBranding(), Footer: service.DefaultSiteFooter(),
		Form: map[string]string{}, Errors: map[string]string{},
	}
	cases := []struct {
		name, templateName, section, activeHref string
		catalogMode, referenceKind              string
	}{
		{"dashboard", "admin-dashboard", "home", "/admin", "", ""},
		{"pages", "admin-dashboard", "pages", "/admin/pages", "", ""},
		{"page editor", "admin-page-form", "pages", "/admin/pages", "", ""},
		{"news", "admin-dashboard", "news", "/admin/news", "", ""},
		{"news editor", "admin-news-form", "news", "/admin/news", "", ""},
		{"FAQ", "admin-dashboard", "faqs", "/admin/catalog/faqs", "", ""},
		{"FAQ editor", "admin-catalog-form", "faqs", "/admin/catalog/faqs", "faqs", ""},
		{"documents", "admin-dashboard", "documents", "/admin/catalog/documents", "", ""},
		{"document editor", "admin-catalog-form", "documents", "/admin/catalog/documents", "documents", ""},
		{"cards", "admin-catalog-form", "cards", "/admin/catalog/cards", "cards", ""},
		{"tariffs", "admin-catalog-form", "tariffs", "/admin/catalog/tariffs", "tariffs", ""},
		{"offices", "admin-catalog-form", "offices", "/admin/catalog/offices", "offices", ""},
		{"files", "admin-dashboard", "files", "/admin/files", "", ""},
		{"feedback", "admin-dashboard", "feedback", "/admin/feedback", "", ""},
		{"users", "admin-dashboard", "users", "/admin/users", "", ""},
		{"deleted users", "admin-dashboard", "users", "/admin/users", "", ""},
		{"user detail", "admin-user-detail", "user-detail", "/admin/users", "", ""},
		{"audit", "admin-dashboard", "audit", "/admin/audit", "", ""},
		{"navigation", "admin-navigation", "navigation", "/admin/navigation", "", ""},
		{"navigation editor", "admin-navigation-form", "navigation", "/admin/navigation", "", ""},
		{"reference cities", "admin-references", "references", "/admin/references/cities", "", "cities"},
		{"tariff periods", "admin-references", "references", "/admin/references/cities", "", "tariff-periods"},
		{"site settings", "admin-site-settings", "site-settings", "/admin/site-settings", "", ""},
		{"holiday themes", "admin-holiday-themes", "holiday-themes", "/admin/holiday-themes", "", ""},
	}

	for _, testCase := range cases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			pageData := data
			pageData.AdminSection = testCase.section
			pageData.CatalogMode = testCase.catalogMode
			pageData.ReferenceKind = testCase.referenceKind
			response := httptest.NewRecorder()
			if err := renderer.Render(response, http.StatusOK, testCase.templateName, pageData); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			if strings.Count(body, `<section class="admin-shell">`) != 1 || strings.Count(body, `<nav class="admin-nav"`) != 1 {
				t.Fatalf("%s does not render one shared admin shell and navigation: %s", testCase.name, body)
			}
			if !strings.Contains(body, `class="active" href="`+testCase.activeHref+`"`) {
				t.Errorf("%s does not activate %s", testCase.name, testCase.activeHref)
			}
		})
	}
}

func TestAdminShellKeepsNavigationRoleAwareAndOutOfLogin(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	editor := domain.User{ID: "editor-1", Login: "editor", Role: domain.RoleEditor, Active: true}
	data := ViewData{
		Title: "CMS", Year: 2026, CSRF: "token", User: &editor, AdminSection: "pages",
		Branding: service.DefaultSiteBranding(), Footer: service.DefaultSiteFooter(),
		Form: map[string]string{}, Errors: map[string]string{}, EditPage: domain.Page{Title: "Страница"},
	}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "admin-page-form", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if !strings.Contains(body, `class="active" href="/admin/pages"`) {
		t.Fatal("editor page form does not keep the Pages navigation item active")
	}
	for _, forbidden := range []string{
		`href="/admin/navigation"`, `href="/admin/references/cities"`, `href="/admin/users"`,
		`href="/admin/audit"`, `href="/admin/site-settings"`, `href="/admin/holiday-themes"`,
	} {
		if strings.Contains(body, forbidden) {
			t.Errorf("editor navigation exposes administrator-only route %s", forbidden)
		}
	}

	login := httptest.NewRecorder()
	loginData := ViewData{
		Title: "Вход", Year: 2026, AuthMode: "login", Form: map[string]string{}, Errors: map[string]string{},
		Branding: service.DefaultSiteBranding(), Footer: service.DefaultSiteFooter(),
	}
	if err := renderer.Render(login, http.StatusOK, "auth", loginData); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(login.Body.String(), `<nav class="admin-nav"`) {
		t.Fatal("login page must not render administrator navigation")
	}
}

func TestAdminShellNavigationHasStickyDesktopAndCompactMobileRules(t *testing.T) {
	t.Parallel()
	css, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	source := string(css)
	for _, expected := range []string{
		".admin-nav {\n  position: sticky;\n  top: 125px;\n  max-height: calc(100dvh - 145px);",
		"overflow-y: auto;\n  overscroll-behavior: contain;",
		".admin-nav {\n    position: static;\n    max-height: none;\n    display: flex;\n    overflow-x: auto;\n    overflow-y: hidden;",
	} {
		if !strings.Contains(source, expected) {
			t.Errorf("admin navigation responsive rule does not contain %q", expected)
		}
	}
}

func TestCatalogAdminFormsUseManagedReferencesAndRemoveCardColor(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "CMS", Year: 2026, CSRF: "token", IsNew: false,
		User:     &domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true},
		Branding: service.DefaultSiteBranding(), Form: map[string]string{}, Errors: map[string]string{},
		Cities: []domain.City{
			{ID: "city-1", Name: "Самара", Enabled: true},
			{ID: "city-old", Name: "Архивный город", Enabled: false},
		},
		TariffPeriods: []domain.TariffPeriod{
			{ID: "period-1", Name: "за поездку", Enabled: true},
			{ID: "period-old", Name: "старый период", Enabled: false},
		},
		EditProduct: domain.CardProduct{ID: "card-1", CityID: "city-old", Name: "Карта"},
		EditTariff: domain.Tariff{
			ID: "tariff-1", CityID: "city-1", PeriodID: "period-old", Name: "Тариф",
		},
		EditOffice: domain.Office{ID: "office-1", CityID: "city-1", Name: "Офис"},
	}

	for _, mode := range []string{"cards", "tariffs", "offices"} {
		data.CatalogMode = mode
		response := httptest.NewRecorder()
		if err := renderer.Render(response, http.StatusOK, "admin-catalog-form", data); err != nil {
			t.Fatalf("render %s form: %v", mode, err)
		}
		body := response.Body.String()
		if !strings.Contains(body, `select name="city_id"`) || strings.Contains(body, `input name="city"`) {
			t.Errorf("%s form does not use the shared City select", mode)
		}
		if !strings.Contains(body, `value="city-1"`) {
			t.Errorf("%s form does not render persisted City IDs", mode)
		}
		if mode == "tariffs" {
			if !strings.Contains(body, `select name="period_id"`) || strings.Contains(body, `input name="period"`) ||
				!strings.Contains(body, `value="period-old" selected>старый период (отключён)`) {
				t.Error("tariff form does not preserve its managed disabled period")
			}
		}
		if mode == "cards" {
			if strings.Contains(body, `name="accent"`) || strings.Contains(body, ">Цвет<") {
				t.Error("Card color remains administrator-controlled")
			}
			if !strings.Contains(body, `value="city-old" selected>Архивный город (отключён)`) {
				t.Error("card form does not preserve its managed disabled city")
			}
		}
	}
}

func TestAdminReferenceDirectoryRendersManagementControls(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	data := ViewData{
		Title: "CMS", Year: 2026, CSRF: "token", AdminSection: "references",
		ReferenceKind: "cities", IsNew: true,
		User:     &domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true},
		Branding: service.DefaultSiteBranding(), Form: map[string]string{}, Errors: map[string]string{},
		Cities:   []domain.City{{ID: "city-1", Name: "Самара", Enabled: true, SortOrder: 10}},
		EditCity: domain.City{Enabled: true, SortOrder: 100},
	}
	if err := renderer.Render(response, http.StatusOK, "admin-references", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`href="/admin/references/cities"`, `href="/admin/references/tariff-periods"`,
		`class="reference-form" method="post" action="/admin/references/cities/save"`, `name="enabled"`, `name="sort_order"`,
		`action="/admin/references/cities/city-1/delete"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("reference UI does not contain %q", expected)
		}
	}
	css, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(css), ".reference-form {\n  display: grid;\n  gap: 1rem;") {
		t.Error("reference form does not use the shared stacked-form spacing")
	}
}

func TestRichEditorControlsDoNotBlockAdminFormSubmission(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "ОТК", Year: 2026, CSRF: "token",
		User: &domain.User{ID: "admin-1", Login: "admin", Role: domain.RoleAdmin, Active: true},
		Form: map[string]string{}, Errors: map[string]string{},
		EditPage:    domain.Page{Title: "Страница", BodyHTML: "<p>Текст</p>", Published: true},
		EditNews:    domain.NewsItem{Title: "Новость", Excerpt: "Анонс", BodyHTML: "<p>Текст</p>", Published: true},
		EditProduct: domain.CardProduct{Description: "<p>Описание</p>"},
		EditTariff:  domain.Tariff{Description: "<p>Описание</p>"},
	}
	forms := []struct {
		name        string
		catalogMode string
	}{
		{name: "admin-page-form"},
		{name: "admin-news-form"},
		{name: "admin-catalog-form", catalogMode: "cards"},
		{name: "admin-catalog-form", catalogMode: "tariffs"},
	}
	for _, form := range forms {
		form := form
		t.Run(form.name+"-"+form.catalogMode, func(t *testing.T) {
			data.CatalogMode = form.catalogMode
			var output bytes.Buffer
			if err := renderer.templates[form.name].ExecuteTemplate(&output, "layout", data); err != nil {
				t.Fatalf("execute %s: %v", form.name, err)
			}
			document, err := html.Parse(strings.NewReader(output.String()))
			if err != nil {
				t.Fatalf("parse %s: %v", form.name, err)
			}
			assertRichEditorControlsAreSafe(t, document)
		})
	}
}

func TestCatalogPublicTemplatesRenderRichDescriptionsAndImageFallback(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "ОТК", Page: domain.Page{Title: "Каталог"}, Form: map[string]string{}, Errors: map[string]string{},
		Products: []domain.CardProduct{
			{Name: "Карта с изображением", City: "Самара", Description: `<p><strong>Форматированное</strong> описание</p>`, ImageURL: "/uploads/card.jpg"},
			{Name: "Карта без изображения", City: "Самара", Description: "Обычное описание"},
		},
		Tariffs: []domain.Tariff{{Name: "Тариф", City: "Самара", Description: `<ul><li>Список</li></ul>`, PriceKopeks: 4000, Period: "за поездку"}},
	}
	data.Home.CardProducts = data.Products

	for _, page := range []string{"cards", "home", "tariffs"} {
		response := httptest.NewRecorder()
		if err := renderer.Render(response, 200, page, data); err != nil {
			t.Fatalf("Render(%q) error = %v", page, err)
		}
		body := response.Body.String()
		if page == "cards" || page == "home" {
			for _, expected := range []string{
				`class="product-image" src="/uploads/card.jpg" alt="Карта с изображением" data-product-image`,
				`<strong>Форматированное</strong> описание`, `class="product-card-mini"`,
			} {
				if !strings.Contains(body, expected) {
					t.Errorf("cards output does not contain %q", expected)
				}
			}
			if count := strings.Count(body, `class="product-card-mini"`); count != len(data.Products) {
				t.Errorf("fallback illustration count = %d, want %d", count, len(data.Products))
			}
			if strings.Contains(body, "accent-") {
				t.Error("public card rendering still depends on administrator color accents")
			}
			continue
		}
		if !strings.Contains(body, `<ul><li>Список</li></ul>`) ||
			!strings.Contains(body, `<span>за поездку</span>`) || !strings.Contains(body, `<span class="tag">Самара</span>`) {
			t.Errorf("tariffs output does not contain rich description: %s", body)
		}
	}
}

func assertRichEditorControlsAreSafe(t *testing.T, node *html.Node) {
	t.Helper()
	var walk func(*html.Node, bool)
	walk = func(current *html.Node, inEditor bool) {
		if current.Type == html.ElementNode {
			_, isEditor := attribute(current, "data-rich-editor")
			inEditor = inEditor || isEditor
			if inEditor && current.Data == "button" {
				buttonType, ok := attribute(current, "type")
				if !ok || buttonType != "button" {
					t.Errorf("rich-editor button %q has type %q, want button", current.FirstChild.Data, buttonType)
				}
			}
			if inEditor && (current.Data == "input" || current.Data == "select") {
				for _, attribute := range current.Attr {
					if strings.HasPrefix(attribute.Key, "data-editor-") && hasAttribute(current, "required") {
						t.Errorf("rich-editor control %q must not invalidate the outer form", attribute.Key)
					}
				}
			}
		}
		for child := current.FirstChild; child != nil; child = child.NextSibling {
			walk(child, inEditor)
		}
	}
	walk(node, false)
}

func attribute(node *html.Node, key string) (string, bool) {
	for _, attribute := range node.Attr {
		if attribute.Key == key {
			return attribute.Val, true
		}
	}
	return "", false
}

func hasAttribute(node *html.Node, key string) bool {
	_, ok := attribute(node, key)
	return ok
}

func TestNewYearHomepageIncludesBoundedAtmosphere(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "ОТК", Year: 2026,
		Home:                    domain.HomeContent{Page: domain.Page{Lead: "Поездки по Самарской области"}},
		HomeTransportCardVisual: TransportCardVisualView{Card: service.DefaultHomeTransportCard()},
		HolidayTheme: HolidayThemeView{
			Enabled:       true,
			Key:           domain.HolidayThemeNewYear,
			BodyClass:     "holiday-theme-new-year",
			StylesheetURL: "/holiday-theme.css?v=42",
			GreetingTitle: "С Новым годом!",
			HasGreeting:   true,
			Effects: domain.HolidayThemeEffects{
				Enabled: true, Intensity: domain.HolidayThemeIntensityMedium,
			},
			NewYear: &domain.NewYearHolidayThemeOptions{
				SnowDensity: 12, LightTwinkle: true,
			},
		},
	}

	response := httptest.NewRecorder()
	if err := renderer.Render(response, 200, "home", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`href="/holiday-theme.css?v=42"`,
		`class="holiday-theme holiday-theme-new-year" data-holiday-theme="new-year"`,
		`aria-label="Праздничное поздравление"`,
		`<p class="holiday-greeting-title">С Новым годом!</p>`,
		`class="bus-chip new-year-hat-anchor" data-home-card-icon`,
		`href="/static/css/new-year-hat.css?v=1"`,
		`class="new-year-santa-hat"`,
		`class="hero new-year-home"`,
		`href="/static/css/new-year-composition.css?v=7"`,
		`href="/static/css/new-year-garlands.css?v=4"`,
		`class="new-year-header-art" data-holiday-decoration aria-hidden="true"`,
		`class="new-year-footer-art" data-holiday-decoration aria-hidden="true"`,
		`class="new-year-composition" aria-hidden="true" data-holiday-decoration`,
		`<div class="new-year-composition-atmosphere">`,
		`<div class="new-year-snow-field">`,
		`class="new-year-snow-particle new-year-snow-far"`,
		`class="new-year-snow-particle new-year-snow-mid"`,
		`class="new-year-snow-particle new-year-snow-near"`,
		`<div class="new-year-composition-bough">`,
		`class="new-year-gifts"`,
		`/static/img/holiday/new-year/gift-parcel.svg?v=1`,
		`/static/img/holiday/new-year/gift-ivory.svg?v=1`,
		`/static/img/holiday/new-year/winter-crystal.svg?v=1`,
		`class="new-year-evergreen"`,
		`class="new-year-micro-lights new-year-micro-lights-breathing"`,
		`class="new-year-baubles new-year-bauble-primary"`,
		`class="new-year-baubles new-year-bauble-secondary"`,
		`src="/static/img/holiday/new-year/evergreen-bough.svg?v=1" width="180" height="100" alt="" draggable="false"`,
		`data-home-card-icon-fallback`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("New Year shell does not contain %q", expected)
		}
	}
	for _, obsolete := range []string{
		`/static/css/new-year.css`, `data-home-card-decoration`,
		`/static/img/holiday/new-year/evergreen-tip.svg`,
		`bus-chip-with-new-year-hat`, `new-year-city-`, `new-year-corner-hat`,
		`class="new-year-garland"`, `new-year-ornament`,
	} {
		if strings.Contains(body, obsolete) {
			t.Errorf("obsolete New Year visual %q remains in rendered markup", obsolete)
		}
	}
	if count := strings.Count(body, `data-new-year-snow-particle=`); count != 12 {
		t.Errorf("medium snow particle count = %d, want 12", count)
	}
	if count := strings.Count(body, `class="new-year-micro-light"`); count != 3 {
		t.Errorf("hero micro-light count = %d, want 3", count)
	}
}

func TestNewYearSnowParticlesAreCappedAndDepthBalanced(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		effects   domain.HolidayThemeEffects
		options   *domain.NewYearHolidayThemeOptions
		wantCount int
		wantDepth map[string]int
	}{
		{name: "effects off", options: &domain.NewYearHolidayThemeOptions{SnowDensity: 24}},
		{name: "missing options", effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium}},
		{name: "zero density", effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium}, options: &domain.NewYearHolidayThemeOptions{}},
		{name: "configured upper bound", effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium}, options: &domain.NewYearHolidayThemeOptions{SnowDensity: 4}, wantCount: 4, wantDepth: map[string]int{"far": 3, "mid": 1}},
		{name: "low cap", effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityLow}, options: &domain.NewYearHolidayThemeOptions{SnowDensity: 24}, wantCount: 6, wantDepth: map[string]int{"far": 4, "mid": 1, "near": 1}},
		{name: "medium cap", effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium}, options: &domain.NewYearHolidayThemeOptions{SnowDensity: 24}, wantCount: 12, wantDepth: map[string]int{"far": 8, "mid": 3, "near": 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			particles := newYearSnowParticles(test.effects, test.options)
			if len(particles) != test.wantCount {
				t.Fatalf("particle count = %d, want %d", len(particles), test.wantCount)
			}
			depths := map[string]int{}
			for index, particle := range particles {
				if particle.Index != index+1 {
					t.Errorf("particle index = %d, want %d", particle.Index, index+1)
				}
				depths[particle.Depth]++
			}
			for depth, want := range test.wantDepth {
				if depths[depth] != want {
					t.Errorf("%s depth count = %d, want %d", depth, depths[depth], want)
				}
			}
		})
	}
}

func TestNewYearEffectsAndTwinkleFlagsKeepStaticArtwork(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, intensity  string
		effects, twinkle bool
		wantSnow         int
		wantBreathing    bool
	}{
		{name: "effects off", intensity: "medium"},
		{name: "twinkle off", intensity: "medium", effects: true, wantSnow: 12},
		{name: "low", intensity: "low", effects: true, twinkle: true, wantSnow: 6, wantBreathing: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := ViewData{
				HomeTransportCardVisual: TransportCardVisualView{Card: service.DefaultHomeTransportCard()},
				HolidayTheme: HolidayThemeView{
					Enabled: true, Key: domain.HolidayThemeNewYear,
					Effects: domain.HolidayThemeEffects{Enabled: test.effects, Intensity: domain.HolidayThemeIntensity(test.intensity)},
					NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 24, LightTwinkle: test.twinkle},
				},
			}
			response := httptest.NewRecorder()
			if err := renderer.Render(response, http.StatusOK, "home", data); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			if count := strings.Count(body, `data-new-year-snow-particle=`); count != test.wantSnow {
				t.Errorf("snow count = %d, want %d", count, test.wantSnow)
			}
			if got := strings.Contains(body, "new-year-micro-lights-breathing"); got != test.wantBreathing {
				t.Errorf("breathing class present = %v, want %v", got, test.wantBreathing)
			}
			for _, staticMarker := range []string{"new-year-evergreen", "new-year-bauble-primary", "new-year-micro-lights", "new-year-gifts", "new-year-connecting-lights", "new-year-winter-crystal"} {
				if !strings.Contains(body, staticMarker) {
					t.Errorf("static artwork %q is missing", staticMarker)
				}
			}
		})
	}
}

// The renderer is shared by public requests and the development harness. Exercise
// the ownership boundary here so callers cannot accidentally decorate a preview.
func TestNewYearHatStaysAttachedWithoutReplacingConfiguredIcon(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, page, active                 string
		enabled, preview, effects, wantHat bool
		key                                domain.HolidayThemeKey
	}{
		{name: "public", page: "home", enabled: true, effects: true, key: domain.HolidayThemeNewYear, wantHat: true},
		{name: "effects off", page: "home", enabled: true, key: domain.HolidayThemeNewYear, wantHat: true},
		{name: "disabled", page: "home", key: domain.HolidayThemeNewYear},
		{name: "other theme", page: "home", enabled: true, key: domain.HolidayThemeSpring},
		{name: "interior", page: "content", enabled: true, key: domain.HolidayThemeNewYear},
		{name: "card preview", page: "home", enabled: true, preview: true, key: domain.HolidayThemeNewYear},
		{name: "admin", page: "home", active: "admin", enabled: true, key: domain.HolidayThemeNewYear},
	} {
		t.Run(test.name, func(t *testing.T) {
			for _, iconURL := range []string{"", "/uploads/custom-icon.png"} {
				card := service.DefaultHomeTransportCard()
				card.IconURL = iconURL
				data := ViewData{
					Active:                  test.active,
					HomeTransportCardVisual: TransportCardVisualView{Card: card, Preview: test.preview, NewYearHat: true},
					HolidayTheme: HolidayThemeView{Enabled: test.enabled, Key: test.key,
						Effects: domain.HolidayThemeEffects{Enabled: test.effects}},
				}
				response := httptest.NewRecorder()
				if err := renderer.Render(response, http.StatusOK, test.page, data); err != nil {
					t.Fatal(err)
				}
				body := response.Body.String()
				wantGarlands := test.enabled && test.key == domain.HolidayThemeNewYear && test.active != "admin" && !test.preview
				for _, marker := range []string{"new-year-header-art", "header-corner-compact.svg", "/static/img/holiday/new-year/header-garland.svg", "new-year-footer-art", "/static/css/new-year-garlands.css"} {
					if got := strings.Contains(body, marker); got != wantGarlands {
						t.Errorf("global artwork %q present = %v, want %v", marker, got, wantGarlands)
					}
				}
				for _, marker := range []string{"new-year-santa-hat", "new-year-hat-anchor", "new-year-icon-clip", "/static/css/new-year-hat.css", "new-year-composition", "new-year-home", "new-year-evergreen", "evergreen-bough.svg", "new-year-baubles", "new-year-micro-lights", "new-year-section-frost"} {
					if strings.Contains(body, marker) != test.wantHat {
						t.Errorf("%s presence = %v, want %v", marker, strings.Contains(body, marker), test.wantHat)
					}
				}
				if !test.wantHat {
					continue
				}
				document, err := html.Parse(strings.NewReader(body))
				if err != nil {
					t.Fatal(err)
				}
				var square, hat, icon *html.Node
				var visit func(*html.Node)
				visit = func(node *html.Node) {
					if hasAttribute(node, "data-home-card-icon") {
						square = node
					}
					if class, _ := attribute(node, "class"); class == "new-year-santa-hat" {
						hat = node
					}
					if hasAttribute(node, "data-home-card-icon-image") || hasAttribute(node, "data-home-card-icon-fallback") {
						icon = node
					}
					for child := node.FirstChild; child != nil; child = child.NextSibling {
						visit(child)
					}
				}
				visit(document)
				if square == nil || hat == nil || icon == nil {
					t.Fatal("missing square, hat or configured/fallback icon")
				}
				if hat.Parent != square || icon.Parent.Parent != square || hat.Parent == icon.Parent {
					t.Fatal("hat must be square-local and independent of the clipped icon")
				}
				if class, _ := attribute(icon.Parent, "class"); class != "new-year-icon-clip" {
					t.Fatal("icon lost its independent clip")
				}
				if src, _ := attribute(icon, "src"); src != iconURL {
					t.Errorf("configured icon = %q, want %q", src, iconURL)
				}
				if hidden, _ := attribute(hat, "aria-hidden"); hidden != "true" || !hasAttribute(hat, "data-holiday-decoration") {
					t.Fatal("hat lost decorative accessibility guards")
				}
				if alt, ok := attribute(hat, "alt"); !ok || alt != "" {
					t.Fatal("hat must have empty alt text")
				}
				if strings.Count(body, "new-year-santa-hat") != 1 {
					t.Fatal("hat must render exactly once")
				}
			}
		})
	}
}

func TestNewYearGlobalDecorationsStayOutOfOtherThemeAndPageContent(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	newYear := HolidayThemeView{
		Enabled: true, Key: domain.HolidayThemeNewYear, BodyClass: "holiday-theme-new-year",
		Effects: domain.HolidayThemeEffects{Intensity: domain.HolidayThemeIntensityLow},
		NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 4},
	}
	data := ViewData{Title: "ОТК", Year: 2026, Status: 404, Message: "Не найдено", HolidayTheme: newYear}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, 404, "error", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if strings.Count(body, `data-holiday-decoration`) != 2 ||
		!strings.Contains(body, `class="new-year-header-art"`) ||
		!strings.Contains(body, `class="new-year-footer-art new-year-footer-art-quiet"`) ||
		!strings.Contains(body, `src="/static/img/holiday/new-year/footer-bough-compact.svg?v=2"`) ||
		!strings.Contains(body, `/static/css/new-year-garlands.css?v=4`) {
		t.Error("interior page must retain only the header and quieter static footer")
	}
	for _, marker := range []string{"new-year-home", "new-year-santa-hat", "new-year-composition", "new-year-baubles", "new-year-snow-", "new-year-micro-light", "footer-bough.svg"} {
		if strings.Contains(body, marker) {
			t.Errorf("homepage artwork %q leaked into interior page", marker)
		}
	}

	data.HolidayTheme = HolidayThemeView{
		Enabled: true, Key: domain.HolidayThemeSpring, BodyClass: "holiday-theme-spring",
		Spring: &domain.SpringHolidayThemeOptions{},
	}
	response = httptest.NewRecorder()
	if err := renderer.Render(response, 404, "error", data); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(response.Body.String(), "new-year-") {
		t.Error("New Year visual markup leaked into the Spring theme")
	}
}

// Exercise every interior template with busy settings and a stale homepage flag.
// The renderer owns scene isolation.
func TestNewYearInteriorTemplatesStayQuiet(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"news-list", "cards", "tariffs", "faq", "contacts", "content"} {
		t.Run(page, func(t *testing.T) {
			data := ViewData{
				Title: "Пассажирам", Page: domain.Page{Title: "Пассажирам", BodyHTML: "<p>Информация о поездках.</p>"},
				Form: map[string]string{}, Errors: map[string]string{},
				HomeTransportCardVisual: TransportCardVisualView{NewYearHat: true},
				HolidayTheme: HolidayThemeView{Enabled: true, Key: domain.HolidayThemeNewYear,
					BodyClass: "holiday-theme-new-year", HasGreeting: true, GreetingTitle: "С Новым годом!",
					Effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium},
					NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 24, LightTwinkle: true}},
			}
			response := httptest.NewRecorder()
			if err := renderer.Render(response, http.StatusOK, page, data); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			for _, marker := range []string{"new-year-home", "new-year-santa-hat", "new-year-composition", "new-year-snow-", "new-year-micro-light", "footer-bough.svg"} {
				if strings.Contains(body, marker) {
					t.Errorf("homepage artwork %q leaked into %s", marker, page)
				}
			}
			if strings.Count(body, "data-holiday-decoration") != 2 || !strings.Contains(body, "new-year-footer-art-quiet") || !strings.Contains(body, "С Новым годом!") {
				t.Error("interior must keep the greeting and quiet static edge artwork")
			}
		})
	}
}

func TestNewYearThemePreservesNavigationMarkup(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "ОТК", Year: 2026, Branding: service.DefaultSiteBranding(),
		Footer:                  service.DefaultSiteFooter(),
		Home:                    domain.HomeContent{Page: domain.Page{Lead: "Главная"}},
		HomeTransportCardVisual: TransportCardVisualView{Card: service.DefaultHomeTransportCard()},
		Menu: []MenuItem{{
			Item: domain.NavigationItem{ID: "passengers", Label: "Пассажирам", TargetType: domain.NavigationTargetNone},
			Children: []MenuItem{{
				Item: domain.NavigationItem{ID: "cards", Label: "Виды карт", TargetType: domain.NavigationTargetPage, PageSlug: "cards"},
				URL:  "/cards",
			}},
		}},
	}
	plain := httptest.NewRecorder()
	if err := renderer.Render(plain, http.StatusOK, "home", data); err != nil {
		t.Fatal(err)
	}

	data.HolidayTheme = HolidayThemeView{
		Enabled: true, Key: domain.HolidayThemeNewYear, BodyClass: "holiday-theme-new-year",
		Effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityLow},
		NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 4, LightTwinkle: true},
	}
	themed := httptest.NewRecorder()
	if err := renderer.Render(themed, http.StatusOK, "home", data); err != nil {
		t.Fatal(err)
	}

	if got, want := headerNavigation(themed.Body.String()), headerNavigation(plain.Body.String()); got != want {
		t.Errorf("New Year theme changed navigation markup\ngot:  %s\nwant: %s", got, want)
	}
	plainFooter := plain.Body.String()[strings.Index(plain.Body.String(), `<footer class="site-footer">`):]
	themedFooter := themed.Body.String()[strings.Index(themed.Body.String(), `<footer class="site-footer">`):]
	for _, href := range []string{"/", "/cards", "/tariffs", "/payment-methods", "/fiscalization", "/about", "/news", "/documents", "/contacts", "/privacy"} {
		link := `href="` + href + `"`
		if strings.Count(themedFooter, link) != strings.Count(plainFooter, link) {
			t.Errorf("New Year footer changed link target %q", href)
		}
	}
}

func TestNewYearLegacyVisualFilesAndSelectorsAreRemoved(t *testing.T) {
	t.Parallel()
	sharedContents, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	sharedStylesheet := string(sharedContents)
	if !strings.Contains(sharedStylesheet, "[data-holiday-decoration] * {\n  pointer-events: none;") {
		t.Error("shared decoration shell no longer makes holiday artwork non-interactive")
	}
	if !strings.Contains(sharedStylesheet, ".bus-chip {\n  position: absolute;") {
		t.Error("fixed outer square lost its shared positioning")
	}
	for _, path := range []string{"static/css/new-year.css", "templates/holiday/new-year.gohtml"} {
		if _, readErr := assets.ReadFile(path); readErr == nil {
			t.Errorf("obsolete New Year visual file %q remains embedded", path)
		}
	}
	if plugin := holidayThemeFrontendPlugins[domain.HolidayThemeNewYear]; plugin.bodyClass != "holiday-theme-new-year" || len(plugin.templateFiles) != 2 || plugin.templateFiles[0] != "templates/holiday/new-year-composition.gohtml" || plugin.templateFiles[1] != "templates/holiday/new-year-garlands.gohtml" {
		t.Errorf("New Year frontend registry = %#v, want active identity with no legacy template", plugin)
	}
	if strings.Contains(sharedStylesheet, "holiday-theme-new-year") || strings.Contains(sharedStylesheet, "new-year-") {
		t.Error("obsolete New Year implementation remains hidden in the shared stylesheet")
	}
}

func TestNewYearMotionStylesAreBoundedAndReducedMotionSafe(t *testing.T) {
	t.Parallel()
	contents, err := assets.ReadFile("static/css/new-year-composition.css")
	if err != nil {
		t.Fatal(err)
	}
	stylesheet := string(contents)
	for _, expected := range []string{
		"@keyframes new-year-snow-fall",
		"transform: translate3d(var(--ny-snow-drift), 410px, 0);",
		"@keyframes new-year-light-breathe",
		"animation: new-year-light-breathe 12.4s ease-in-out -3.7s infinite;",
		"animation: new-year-light-breathe 13.7s ease-in-out -9.2s infinite;",
		".new-year-home .new-year-snow-particle:nth-child(n + 7)",
		".new-year-home .new-year-snow-particle:nth-child(n + 5)",
		"@media (prefers-reduced-motion: reduce)",
		".new-year-home .new-year-snow-field {\n    display: none;",
		".new-year-home .new-year-micro-light {\n    animation: none;\n    opacity: .94;",
	} {
		if !strings.Contains(stylesheet, expected) {
			t.Errorf("New Year motion stylesheet does not contain %q", expected)
		}
	}
	if strings.Count(stylesheet, ".new-year-home .new-year-snow-particle:nth-child(") != 14 {
		t.Error("snow placement must remain a fixed 12-slot field plus two responsive caps")
	}
	reducedStart := strings.Index(stylesheet, "@media (prefers-reduced-motion: reduce)")
	forcedColorsStart := strings.Index(stylesheet, "@media (forced-colors: active)")
	if reducedStart < 0 || forcedColorsStart <= reducedStart {
		t.Fatal("could not isolate New Year reduced-motion rules")
	}
	reduced := stylesheet[reducedStart:forcedColorsStart]
	if strings.Contains(reduced, "transform: none") {
		t.Error("reduced motion must not reset accepted artwork placement transforms")
	}
	if strings.Contains(stylesheet, "will-change") {
		t.Error("tiny continuous effects must not reserve long-lived compositor layers")
	}
}

func TestSpringVisualThemeComposition(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := ViewData{
		Title: "ОТК", Year: 2026,
		Home: domain.HomeContent{Page: domain.Page{Lead: "Поездки по Самарской области"}},
		HolidayTheme: HolidayThemeView{
			Enabled:       true,
			Key:           domain.HolidayThemeSpring,
			BodyClass:     "holiday-theme-spring",
			GreetingTitle: "С весной!",
			GreetingText:  "Пусть каждая поездка будет лёгкой.",
			HasGreeting:   true,
			Effects: domain.HolidayThemeEffects{
				Enabled: true, Intensity: domain.HolidayThemeIntensityMedium,
			},
			Spring: &domain.SpringHolidayThemeOptions{
				PetalCount: 6, PetalDrift: true, BotanicalGrowth: true,
			},
		},
	}

	response := httptest.NewRecorder()
	if err := renderer.Render(response, 200, "home", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`class="spring-header-sprig spring-botanical-growth" aria-hidden="true" data-holiday-decoration`,
		`class="spring-footer-botanical spring-botanical-growth" aria-hidden="true" data-holiday-decoration`,
		`spring-hero-botanical-medium spring-botanical-growth`,
		`class="spring-route-vine"`,
		`class="spring-card-posy"`,
		`С весной!`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("Spring home output does not contain %q", expected)
		}
	}
	if count := strings.Count(body, `class="spring-loose-petal"`); count != 6 {
		t.Errorf("loose petal count = %d, want configured count 6", count)
	}
	if count := strings.Count(body, `data-holiday-decoration`); count != 3 {
		t.Errorf("decoration root count = %d, want header, home, and footer roots", count)
	}
	if strings.Contains(body, "new-year-") {
		t.Error("New Year visual markup leaked into the Spring theme")
	}

	data.HolidayTheme.Effects.Enabled = false
	response = httptest.NewRecorder()
	if err := renderer.Render(response, 200, "home", data); err != nil {
		t.Fatal(err)
	}
	body = response.Body.String()
	if strings.Contains(body, "spring-loose-petal") || strings.Contains(body, "spring-botanical-growth") {
		t.Error("disabled effects rendered Spring drift or growth motion hooks")
	}
	for _, expected := range []string{
		"spring-header-sprig", "spring-footer-botanical", "spring-route-vine", "spring-card-posy",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("disabled effects removed static composition %q", expected)
		}
	}
}

func TestSpringGlobalDecorationsStayOutOfOtherThemeAndPageContent(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	spring := HolidayThemeView{
		Enabled: true, Key: domain.HolidayThemeSpring, BodyClass: "holiday-theme-spring",
		Effects: domain.HolidayThemeEffects{Intensity: domain.HolidayThemeIntensityLow},
		Spring:  &domain.SpringHolidayThemeOptions{PetalCount: 3},
	}
	data := ViewData{Title: "ОТК", Year: 2026, Status: 404, Message: "Не найдено", HolidayTheme: spring}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, 404, "error", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if !strings.Contains(body, "spring-header-sprig") || !strings.Contains(body, "spring-footer-botanical") {
		t.Error("Spring global decoration is missing from a non-home page")
	}
	if strings.Contains(body, "spring-route-vine") || strings.Contains(body, "spring-card-posy") {
		t.Error("Spring homepage botanical decoration leaked into a non-home page")
	}

	data.HolidayTheme = HolidayThemeView{
		Enabled: true, Key: domain.HolidayThemeNewYear, BodyClass: "holiday-theme-new-year",
		NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 4},
	}
	response = httptest.NewRecorder()
	if err := renderer.Render(response, 404, "error", data); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(response.Body.String(), "spring-") {
		t.Error("Spring visual markup leaked into the New Year theme")
	}
}

func TestSpringStylesHaveMotionAndInteractionGuards(t *testing.T) {
	t.Parallel()
	contents, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	stylesheet := string(contents)
	for _, expected := range []string{
		"@keyframes spring-stem-grow",
		"@keyframes spring-bloom-open",
		"@keyframes spring-petal-float",
		"[data-holiday-decoration] * {\n  pointer-events: none;",
		"@media (prefers-reduced-motion: reduce)",
		".holiday-theme-spring .spring-loose-petal {\n    animation: none !important;",
		".holiday-theme-spring [data-holiday-decoration]",
	} {
		if !strings.Contains(stylesheet, expected) {
			t.Errorf("Spring stylesheet does not contain guard %q", expected)
		}
	}
	reducedStart := strings.Index(stylesheet, "@media (prefers-reduced-motion: reduce)")
	forcedColorsStart := strings.Index(stylesheet, "@media (forced-colors: active)")
	if reducedStart < 0 || forcedColorsStart <= reducedStart {
		t.Fatal("could not isolate reduced-motion stylesheet")
	}
	if strings.Contains(stylesheet[reducedStart:forcedColorsStart], "transform: none !important") {
		t.Error("reduced-motion rules override code-owned SVG placement transforms")
	}
}

func TestHolidayThemesPreserveHomepageConfiguration(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		key                 domain.HolidayThemeKey
		bodyClass           string
		markers             []string
		wantDecorationRoots int
	}{
		{domain.HolidayThemeNewYear, "holiday-theme-new-year", []string{"new-year-santa-hat", "new-year-composition", "new-year-evergreen", "new-year-bauble-primary", "new-year-bauble-secondary", "new-year-micro-lights", "new-year-snow-field", "new-year-header-art", "new-year-footer-art", "new-year-section-frost"}, 5},
		{domain.HolidayThemeDefendersDay, "holiday-theme-defenders-day", []string{"defenders-header-band", "defenders-hero-decoration", "defenders-footer-line"}, 3},
		{domain.HolidayThemeWomensDay, "holiday-theme-womens-day", []string{"womens-day-header-flowers", "womens-day-hero-decoration", "womens-day-hero-botanical", "womens-day-footer-flowers"}, 3},
		{domain.HolidayThemeVictoryDay, "holiday-theme-victory-day", []string{"victory-day-header-ribbon", "victory-day-hero-decoration", "victory-day-carnation-cluster", "victory-day-footer-memorial"}, 3},
		{domain.HolidayThemeRussiaDay, "holiday-theme-russia-day", []string{"russia-day-header-waves", "russia-day-hero-decoration", "russia-day-footer-waves"}, 3},
		{domain.HolidayThemeKnowledgeDay, "holiday-theme-knowledge-day", []string{"knowledge-day-header-study", "knowledge-day-hero-decoration", "knowledge-day-footer-book"}, 3},
	}

	card := service.DefaultHomeTransportCard()
	card.BackgroundImageURL = "/uploads/holiday-safe-card.png"
	card.BackgroundImageMode = "contain"
	card.IconURL = "/uploads/holiday-safe-icon.png"
	card.Brand.Text = "Настроенный бренд"
	card.Title.Text = "Настроенный заголовок"
	card.Number.Text = "НАСТРОЕННЫЙ НОМЕР"
	menu := []MenuItem{{Item: domain.NavigationItem{Label: "Карты", TargetType: "custom", CustomURL: "/cards"}, URL: "/cards"}}

	for _, test := range tests {
		t.Run(string(test.key), func(t *testing.T) {
			active := domain.ActiveHolidayTheme{
				Key: test.key, GreetingTitle: "Праздничное поздравление",
				Effects:   domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium},
				UpdatedAt: time.Date(2026, time.September, 10, 12, 0, 0, 0, time.UTC),
			}
			if test.key == domain.HolidayThemeNewYear {
				active.NewYear = &domain.NewYearHolidayThemeOptions{SnowDensity: 12, LightTwinkle: true}
			}
			theme := newHolidayThemeView(active)
			data := ViewData{
				Title: "ОТК", Year: 2026, Branding: service.DefaultSiteBranding(),
				Footer: service.DefaultSiteFooter(), Menu: menu,
				Home:                       domain.HomeContent{Page: domain.Page{Lead: "Главная"}},
				HomeTransportCardVisual:    TransportCardVisualView{Card: card},
				TransportCardStylesheetURL: "/home-transport-card.css?v=42",
				HolidayTheme:               theme,
			}
			response := httptest.NewRecorder()
			if err := renderer.Render(response, http.StatusOK, "home", data); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			for _, expected := range append(test.markers, []string{
				`class="holiday-theme ` + test.bodyClass + `" data-holiday-theme="` + string(test.key) + `"`,
				`src="/uploads/holiday-safe-card.png"`,
				`>Настроенный бренд</span>`,
				`>Настроенный заголовок</small>`,
				`>НАСТРОЕННЫЙ НОМЕР</strong>`,
				`class="bus-chip-image" src="/uploads/holiday-safe-icon.png"`,
				`<nav class="main-nav"`,
				`href="/cards"`,
			}...) {
				if !strings.Contains(body, expected) {
					t.Errorf("themed home does not contain %q", expected)
				}
			}
			if count := strings.Count(body, `data-holiday-decoration`); count != test.wantDecorationRoots {
				t.Errorf("decoration root count = %d, want %d", count, test.wantDecorationRoots)
			}
			iconSlot := homeCardIconSlot(t, body)
			if strings.Contains(iconSlot, `data-home-card-icon-fallback`) || strings.Count(iconSlot, `data-home-card-icon-image`) != 1 {
				t.Errorf("theme replaced configured adjacent icon: %s", iconSlot)
			}
			if test.key == domain.HolidayThemeNewYear {
				for _, obsolete := range []string{"/static/css/new-year.css", "new-year-city-", "new-year-corner-hat", "bus-chip-with-new-year-hat"} {
					if strings.Contains(body, obsolete) {
						t.Errorf("New Year clean canvas contains obsolete visual %q", obsolete)
					}
				}
			}
			if holidayCSS, cardCSS := strings.Index(body, `/holiday-theme.css?v=`), strings.Index(body, `/home-transport-card.css?v=42`); holidayCSS < 0 || cardCSS <= holidayCSS {
				t.Errorf("administrator card stylesheet must follow holiday palette stylesheet")
			}
		})
	}
}

func TestHolidayStylesReuseMotionAndSafetyPrimitives(t *testing.T) {
	t.Parallel()
	contents, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	stylesheet := string(contents)
	if strings.Contains(stylesheet, "holiday-theme-national-unity-day") || strings.Contains(stylesheet, "unity-day-") {
		t.Fatal("stylesheet still contains the retired National Unity Day implementation")
	}
	for _, expected := range []string{
		"@keyframes holiday-ornament-drift",
		"@keyframes holiday-layer-fall",
		"@keyframes holiday-accent-breathe",
		".holiday-theme-womens-day .holiday-falling-piece,",
		".holiday-theme-knowledge-day .holiday-drifter {",
	} {
		if !strings.Contains(stylesheet, expected) {
			t.Errorf("additional holiday stylesheet does not contain %q", expected)
		}
	}
	for _, bodyClass := range []string{
		"holiday-theme-new-year", "holiday-theme-defenders-day", "holiday-theme-womens-day", "holiday-theme-victory-day",
		"holiday-theme-russia-day", "holiday-theme-knowledge-day",
	} {
		for _, protected := range []string{".transport-card", ".bus-chip", ".bus-chip-image"} {
			if strings.Contains(stylesheet, "."+bodyClass+" "+protected) {
				t.Errorf("%s overrides administrator-owned homepage selector %s", bodyClass, protected)
			}
		}
	}
}

func TestFormatMoney(t *testing.T) {
	t.Parallel()
	tests := map[int64]string{
		0:       "0 ₽",
		4000:    "40 ₽",
		123456:  "1 234,56 ₽",
		-999900: "−9 999 ₽",
	}
	for value, expected := range tests {
		if actual := formatMoney(value); actual != expected {
			t.Errorf("formatMoney(%d) = %q, want %q", value, actual, expected)
		}
	}
}
