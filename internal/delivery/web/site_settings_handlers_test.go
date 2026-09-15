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

func TestSiteSettingsAdminRendersCurrentLogoAndNavigation(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	repository.settings = domain.SiteSettings{LogoURL: "/uploads/brand.svg"}
	request := siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, siteSettingsWebAdmin())
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Настройки сайта", `name="logo_url" value="/uploads/brand.svg"`,
		`src="/uploads/brand.svg"`, `data-logo-preview`, `href="/admin/files"`,
		`name="support_phone" value="8 929 707-61-38"`,
		`name="support_email" value="info@s-otk.ru"`, `Ежедневно 08:00–20:00`,
		`name="brand_short_name" value="ОТК"`,
		`name="brand_full_name" value="Объединенная транспортная карта"`,
		`name="footer_company_name" value="ООО «Объединённая транспортная карта»"`,
		`Единый оператор бесконтактной оплаты проезда в Самаре и Самарской области.`,
		`Самара, ул. Крупской, д. 1`,
		`Главная`, `Транспортная карта`, `name="home_card_background_color" value="#0B73B6"`,
		`name="home_card_brand_enabled" checked`, `name="home_card_number_text" value="•••• •••• 4382"`,
		`data-home-card-preview-card`, `data-home-card-icon-url`, `Иконка в квадрате`,
		`Изменяется только изображение внутри блока. Форма и фон блока сохраняются.`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("GET body does not contain %q", expected)
		}
	}
	if strings.Contains(body, "autofocus") {
		t.Fatal("Site Settings must not autofocus a form control")
	}
}

func TestHomepageTransportCardLabelResetControlsUseCanonicalDefaults(t *testing.T) {
	server, _ := newSiteSettingsWebServer(t)
	request := siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}

	defaults := service.DefaultHomeTransportCard()
	body := response.Body.String()
	for _, expected := range []string{
		`data-home-card-label-reset-all`,
		`data-home-card-label-reset-all-confirm="Сбросить все подписи к значениям по умолчанию?"`,
		`data-home-card-label-default-enabled="true" data-home-card-label-default-text="` + defaults.Brand.Text + `" data-home-card-label-default-color="` + defaults.Brand.Color + `"`,
		`data-home-card-label-default-enabled="true" data-home-card-label-default-text="` + defaults.Title.Text + `" data-home-card-label-default-color="` + defaults.Title.Color + `"`,
		`data-home-card-label-default-enabled="true" data-home-card-label-default-text="` + defaults.Number.Text + `" data-home-card-label-default-color="` + defaults.Number.Color + `"`,
		`data-home-card-label-default-enabled="true" data-home-card-label-default-text="` + defaults.Region.Text + `" data-home-card-label-default-color="` + defaults.Region.Color + `"`,
		`data-home-card-label-default-enabled="true" data-home-card-label-default-text="` + defaults.Ticket.Text + `" data-home-card-label-default-color="` + defaults.Ticket.Color + `"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("reset form does not contain canonical default %q", expected)
		}
	}
	if count := strings.Count(body, `data-home-card-label-reset`); count != 7 {
		t.Fatalf("label reset control markers = %d, want reset-all plus five individual buttons", count)
	}

	script, err := assets.ReadFile("static/js/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		"const resetLabel = (field) => {",
		`enabled.checked = field.dataset.homeCardLabelDefaultEnabled === "true";`,
		"textInput.value = field.dataset.homeCardLabelDefaultText || \"\";",
		"colorInput.value = field.dataset.homeCardLabelDefaultColor || \"\";",
		"syncLabels();\n        syncStylesheet();",
		"window.confirm(button.dataset.homeCardLabelResetAllConfirm)",
	} {
		if !strings.Contains(string(script), expected) {
			t.Errorf("label reset script does not contain %q", expected)
		}
	}
}

func TestHomepageTransportCardIndividualLabelDefaultSubmissionPreservesOtherVisualSettings(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	card := service.DefaultHomeTransportCard()
	card.BackgroundColor = "#123456"
	card.BackgroundStyle = "solid"
	card.BackgroundImageURL = "/uploads/custom-background.png"
	card.BackgroundImageMode = "contain"
	card.IconURL = "/uploads/custom-icon.png"
	card.Brand = domain.HomeTransportCardLabel{Enabled: false, Text: "Другой бренд", Color: "#111111"}
	card.Title = domain.HomeTransportCardLabel{Enabled: false, Text: "Другая подпись", Color: "#222222"}
	card.Number = domain.HomeTransportCardLabel{Enabled: false, Text: "ДРУГОЙ НОМЕР", Color: "#333333"}

	// A label reset changes only that label's three submitted controls; Save
	// continues to persist the completed form, just like the background reset.
	defaults := service.DefaultHomeTransportCard()
	card.Title = defaults.Title
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", homeCardForm(card), siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("POST status = %d, saves = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	saved := repository.settings.HomeTransportCard
	if saved.Title != defaults.Title {
		t.Fatalf("reset title = %#v, want canonical default %#v", saved.Title, defaults.Title)
	}
	if saved.Brand != card.Brand || saved.Number != card.Number {
		t.Fatalf("individual reset changed adjacent labels: %#v", saved)
	}
	if saved.BackgroundColor != card.BackgroundColor || saved.BackgroundStyle != card.BackgroundStyle ||
		saved.BackgroundImageURL != card.BackgroundImageURL || saved.BackgroundImageMode != card.BackgroundImageMode ||
		saved.IconURL != card.IconURL {
		t.Fatalf("individual reset changed background or adjacent icon: %#v", saved)
	}

	_, _, _, publicCard, err := server.settings.Public(context.Background())
	if err != nil || publicCard.Title != defaults.Title || publicCard.Brand != card.Brand || publicCard.IconURL != card.IconURL {
		t.Fatalf("public card after individual reset = %#v, %v", publicCard, err)
	}
}

func TestHomepageTransportCardAllLabelDefaultSubmissionPreservesBackgroundAndIcon(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	card := service.DefaultHomeTransportCard()
	card.BackgroundColor = "#654321"
	card.BackgroundStyle = "solid"
	card.BackgroundImageURL = "/uploads/custom-background.png"
	card.IconURL = "/uploads/custom-icon.png"
	card.Brand = domain.HomeTransportCardLabel{Enabled: false, Text: "Бренд", Color: "#111111"}
	card.Title = domain.HomeTransportCardLabel{Enabled: false, Text: "Заголовок", Color: "#222222"}
	card.Number = domain.HomeTransportCardLabel{Enabled: false, Text: "Номер", Color: "#333333"}
	card.Region = domain.HomeTransportCardLabel{Enabled: false, Text: "Регион", Color: "#444444"}
	card.Ticket = domain.HomeTransportCardLabel{Enabled: false, Text: "Билет", Color: "#555555"}

	defaults := service.DefaultHomeTransportCard()
	card.Brand, card.Title, card.Number, card.Region, card.Ticket =
		defaults.Brand, defaults.Title, defaults.Number, defaults.Region, defaults.Ticket
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", homeCardForm(card), siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("POST status = %d, saves = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	saved := repository.settings.HomeTransportCard
	if saved.Brand != defaults.Brand || saved.Title != defaults.Title || saved.Number != defaults.Number ||
		saved.Region != defaults.Region || saved.Ticket != defaults.Ticket {
		t.Fatalf("reset labels = %#v, want canonical defaults %#v", saved, defaults)
	}
	if saved.BackgroundColor != card.BackgroundColor || saved.BackgroundStyle != card.BackgroundStyle ||
		saved.BackgroundImageURL != card.BackgroundImageURL || saved.IconURL != card.IconURL {
		t.Fatalf("reset-all changed background or adjacent icon: %#v", saved)
	}

	cssRequest := httptest.NewRequest(http.MethodGet, "/home-transport-card.css", nil)
	cssResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(cssResponse, cssRequest)
	for _, expected := range []string{
		`.transport-card-brand { color: ` + defaults.Brand.Color + `; }`,
		`.transport-card-title { color: ` + defaults.Title.Color + `; }`,
		`.transport-card-number { color: ` + defaults.Number.Color + `; }`,
		`.transport-card-region { color: ` + defaults.Region.Color + `; }`,
		`.transport-card-ticket { color: ` + defaults.Ticket.Color + `; }`,
	} {
		if !strings.Contains(cssResponse.Body.String(), expected) {
			t.Errorf("saved public stylesheet does not contain %q", expected)
		}
	}
}

func TestSiteSettingsAdminSavesAndPublicHomepageRendersTransportCardConfiguration(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	card := service.DefaultHomeTransportCard()
	card.BackgroundColor = "#123456"
	card.BackgroundStyle = "solid"
	card.BackgroundImageURL = "/uploads/card-background.png"
	card.BackgroundImageMode = "contain"
	card.IconURL = "/uploads/transparent-icon.png"
	card.Brand.Text, card.Brand.Color = "ГородКарта", "#ABCDEF"
	card.Title.Enabled = false
	card.Title.Text = "Скрытый заголовок"
	card.Number.Text, card.Number.Color = "ДЕМО 2026", "#FEDCBA"
	card.Region.Text = "Тестовый регион"
	card.Ticket.Text = "Тестовый билет"

	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", homeCardForm(card), siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	if repository.settings.HomeTransportCard.BackgroundColor != "#123456" ||
		repository.settings.HomeTransportCard.BackgroundStyle != "solid" ||
		repository.settings.HomeTransportCard.BackgroundImageURL != "/uploads/card-background.png" ||
		repository.settings.HomeTransportCard.IconURL != "/uploads/transparent-icon.png" ||
		repository.settings.HomeTransportCard.Title.Enabled {
		t.Fatalf("saved home card = %#v", repository.settings.HomeTransportCard)
	}

	publicRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	data := server.baseData(publicRequest, "ОТК", "Описание", "home")
	data.Home.Page = domain.Page{Lead: "Главная"}
	response = httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "home", data); err != nil {
		t.Fatalf("render home: %v", err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`src="/uploads/card-background.png"`, `transport-card-background-contain`,
		`>ГородКарта</span>`, `>ДЕМО 2026</strong>`, `>Тестовый регион</span>`,
		`>Тестовый билет</span>`, `class="bus-chip" data-home-card-icon`,
		`class="bus-chip-image" src="/uploads/transparent-icon.png"`,
		`/home-transport-card.css?v=`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("public home does not contain %q", expected)
		}
	}
	if strings.Contains(body, "Скрытый заголовок") {
		t.Fatal("independently disabled title rendered on the public card")
	}
	iconSlot := homeCardIconSlot(t, body)
	if strings.Contains(iconSlot, `data-home-card-icon-fallback`) ||
		strings.Count(iconSlot, `data-home-card-icon-image`) != 1 {
		t.Fatalf("configured icon must be the only icon in the fixed square: %s", iconSlot)
	}

	cssRequest := httptest.NewRequest(http.MethodGet, "/home-transport-card.css", nil)
	cssResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(cssResponse, cssRequest)
	if cssResponse.Code != http.StatusOK || !strings.Contains(cssResponse.Body.String(), "#123456") ||
		!strings.Contains(cssResponse.Body.String(), "background: #123456;") ||
		!strings.Contains(cssResponse.Body.String(), ".transport-card-number { color: #FEDCBA; }") {
		t.Fatalf("public card stylesheet status = %d, body = %s", cssResponse.Code, cssResponse.Body.String())
	}
}

func TestHomepageIconPreviewAndPublicRenderingShareFixedContainer(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	card := service.DefaultHomeTransportCard()
	card.IconURL = "/uploads/landscape-icon.png"
	repository.settings.HomeTransportCard = card

	adminRequest := siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, siteSettingsWebAdmin())
	adminResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(adminResponse, adminRequest)
	if adminResponse.Code != http.StatusOK {
		t.Fatalf("admin preview status = %d; body = %s", adminResponse.Code, adminResponse.Body.String())
	}

	publicData := server.baseData(httptest.NewRequest(http.MethodGet, "/", nil), "ОТК", "", "home")
	publicData.Home.Page = domain.Page{Lead: "Главная"}
	publicResponse := httptest.NewRecorder()
	if err := server.render.Render(publicResponse, http.StatusOK, "home", publicData); err != nil {
		t.Fatal(err)
	}

	for _, expected := range []string{
		`class="bus-chip" data-home-card-icon`,
		`class="bus-chip-image" src="/uploads/landscape-icon.png"`,
	} {
		if !strings.Contains(adminResponse.Body.String(), expected) {
			t.Errorf("admin preview does not contain shared icon structure %q", expected)
		}
		if !strings.Contains(publicResponse.Body.String(), expected) {
			t.Errorf("public homepage does not contain shared icon structure %q", expected)
		}
	}
	for name, body := range map[string]string{
		"admin preview":   adminResponse.Body.String(),
		"public homepage": publicResponse.Body.String(),
	} {
		iconSlot := homeCardIconSlot(t, body)
		if strings.Contains(iconSlot, `data-home-card-icon-fallback`) ||
			strings.Count(iconSlot, `data-home-card-icon-image`) != 1 {
			t.Errorf("%s does not render exactly one custom icon: %s", name, iconSlot)
		}
	}
}

func TestHomepageTransportCardDefaultStylesheetPreservesEstablishedGradient(t *testing.T) {
	css := HomeTransportCardStylesheet(service.DefaultHomeTransportCard())
	for _, expected := range []string{
		"linear-gradient(120deg, rgba(255, 255, 255, .16), transparent 50%)",
		"linear-gradient(135deg, #0B73B6, #084975)",
		".transport-card-brand { color: #FFFFFF; }",
		".transport-card-title { color: #BDD5E5; }",
	} {
		if !strings.Contains(css, expected) {
			t.Errorf("default stylesheet does not contain %q: %s", expected, css)
		}
	}
}

func TestHomepageTransportCardPreviewStylesheetRejectsUnsafeColor(t *testing.T) {
	server, _ := newSiteSettingsWebServer(t)
	query := url.Values{
		"background": {"#123456"}, "fill": {"solid"}, "brand": {"#FFFFFF"},
		"title": {"#FFFFFF"}, "number": {"red;background:url(javascript:1)"},
		"region": {"#FFFFFF"}, "ticket": {"#FFFFFF"},
	}
	request := siteSettingsAdminRequest(http.MethodGet, "/admin/home-transport-card-preview.css?"+query.Encode(), nil, siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || response.Body.Len() != 0 {
		t.Fatalf("unsafe preview status = %d, body = %q", response.Code, response.Body.String())
	}
}

func TestHomepageTransportCardImageAndIconClearingUseBuiltInFallbacks(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	card := service.DefaultHomeTransportCard()
	card.BackgroundImageURL = ""
	card.IconURL = ""
	repository.settings.HomeTransportCard = card

	data := server.baseData(httptest.NewRequest(http.MethodGet, "/", nil), "ОТК", "", "home")
	data.Home.Page = domain.Page{Lead: "Главная"}
	response := httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "home", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if strings.Contains(body, `data-home-card-background-image`) || strings.Contains(body, `data-home-card-icon-image`) {
		t.Fatalf("cleared images still rendered configured image elements: %s", body)
	}
	iconSlot := homeCardIconSlot(t, body)
	if !strings.Contains(iconSlot, `<svg aria-hidden="true" data-home-card-icon-fallback><use href="/static/img/icons.svg#bus"></use></svg>`) ||
		strings.Count(iconSlot, `data-home-card-icon-fallback`) != 1 {
		t.Fatal("cleared adjacent icon did not use the built-in bus fallback")
	}
	adminRequest := siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, siteSettingsWebAdmin())
	adminResponse := httptest.NewRecorder()
	server.Handler().ServeHTTP(adminResponse, adminRequest)
	previewSlot := homeCardIconSlot(t, adminResponse.Body.String())
	if strings.Contains(previewSlot, `data-home-card-icon-image`) ||
		strings.Count(previewSlot, `data-home-card-icon-fallback`) != 1 {
		t.Fatalf("default admin preview did not render only the built-in bus: %s", previewSlot)
	}
	script, err := assets.ReadFile("static/js/app.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{
		`container.querySelectorAll("[data-home-card-icon-image], [data-home-card-icon-fallback]").forEach((node) => node.remove());`,
		`container.prepend(createHomeCardIconFallback());`,
		`container.prepend(image);`,
		`showHomeCardCustomIcon(icon, value);`,
		`showHomeCardIconFallback(icon);`,
		`iconURL.value = "";`,
	} {
		if !strings.Contains(string(script), expected) {
			t.Errorf("icon reset script does not restore only the inner default icon: missing %q", expected)
		}
	}
	if strings.Contains(string(script), "container.replaceChildren(") || strings.Contains(string(script), "container?.replaceChildren(") {
		t.Error("icon fallback still replaces the complete fixed square and could remove attached decoration")
	}
}

func TestHomepageTransportCardIconResetRestoresOnlyBuiltInBus(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	custom := service.DefaultHomeTransportCard()
	custom.IconURL = "/uploads/custom-icon.png"
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", homeCardForm(custom), siteSettingsWebAdmin())
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.settings.HomeTransportCard.IconURL != custom.IconURL {
		t.Fatalf("custom icon save status = %d, settings = %#v", response.Code, repository.settings.HomeTransportCard)
	}

	reset := custom
	reset.IconURL = ""
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", homeCardForm(reset), siteSettingsWebAdmin())
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.settings.HomeTransportCard.IconURL != "" {
		t.Fatalf("icon reset status = %d, settings = %#v", response.Code, repository.settings.HomeTransportCard)
	}

	data := server.baseData(httptest.NewRequest(http.MethodGet, "/", nil), "ОТК", "", "home")
	data.Home.Page = domain.Page{Lead: "Главная"}
	response = httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "home", data); err != nil {
		t.Fatal(err)
	}
	iconSlot := homeCardIconSlot(t, response.Body.String())
	if strings.Contains(iconSlot, `data-home-card-icon-image`) ||
		strings.Count(iconSlot, `data-home-card-icon-fallback`) != 1 {
		t.Fatalf("icon reset did not restore only the built-in bus: %s", iconSlot)
	}
}

func TestHomepageTransportCardImagesStayWithinRoundedBoundsAndRecoverAlreadyFailedAssets(t *testing.T) {
	stylesheet, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(stylesheet)
	for _, expected := range []string{
		".transport-card-background {\n  position: absolute;",
		"inset: 0;\n  display: block;\n  width: 100%;\n  height: 100%;\n  border-radius: inherit;",
		"width: min(410px, calc(100% - 70px));",
		".transport-card-background-cover {\n  object-fit: cover;",
		".transport-card-background-contain {\n  object-fit: contain;",
	} {
		if !strings.Contains(css, expected) {
			t.Errorf("homepage card CSS does not contain %q", expected)
		}
	}

	script, err := assets.ReadFile("static/js/app.js")
	if err != nil {
		t.Fatal(err)
	}
	js := string(script)
	if count := strings.Count(js, `image.getAttribute("src") && image.complete && image.naturalWidth === 0`); count != 2 {
		t.Fatalf("already-failed homepage image fallback checks = %d, want background and icon", count)
	}
	for _, expected := range []string{"useHomeCardBackgroundFallback(backgroundImage)", "showHomeCardCustomIcon(icon, value)", "showHomeCardIconFallback(icon)"} {
		if !strings.Contains(js, expected) {
			t.Errorf("live homepage preview does not reuse %q", expected)
		}
	}
}

func TestHomepageVisualSettingsDoNotReplaceAuthenticatedCardData(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	user := domain.User{ID: "user-1", Login: "passenger", Role: domain.RoleUser, Active: true}
	card := service.DefaultHomeTransportCard()
	card.Number.Text = "CMS DECORATIVE NUMBER"
	data := ViewData{
		Title: "Кабинет", User: &user, CSRF: "token", Form: map[string]string{}, Errors: map[string]string{},
		Branding: service.DefaultSiteBranding(), Footer: service.DefaultSiteFooter(),
		HomeTransportCardVisual: TransportCardVisualView{Card: card},
		Account: domain.AccountOverview{Cards: []domain.TransportCard{{
			ID: "card-1", UserID: user.ID, MaskedNumber: "•••• 9876", Name: "Рабочая карта", City: "Самара",
		}}},
	}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "account", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	if !strings.Contains(body, "•••• 9876") || strings.Contains(body, "CMS DECORATIVE NUMBER") {
		t.Fatalf("authenticated card data was not kept independent: %s", body)
	}
}

func TestHomepageIconUsesFixedSquareAndContainedInnerImage(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	card := service.DefaultHomeTransportCard()
	card.IconURL = "/uploads/transparent-icon.png"
	data := ViewData{
		Title: "ОТК", Branding: service.DefaultSiteBranding(), Footer: service.DefaultSiteFooter(),
		Form: map[string]string{}, Errors: map[string]string{}, Home: domain.HomeContent{Page: domain.Page{Lead: "Главная"}},
		HomeTransportCardVisual: TransportCardVisualView{Card: card},
	}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "home", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		`class="bus-chip" data-home-card-icon`,
		`class="bus-chip-image" src="/uploads/transparent-icon.png"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("configured icon markup does not contain %q", expected)
		}
	}
	iconSlot := homeCardIconSlot(t, body)
	if strings.Contains(iconSlot, `data-home-card-icon-fallback`) ||
		strings.Count(iconSlot, `data-home-card-icon-image`) != 1 {
		t.Fatalf("configured icon did not replace the fallback in the square: %s", iconSlot)
	}
	stylesheet, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(stylesheet)
	for _, expected := range []string{
		".bus-chip {\n  position: absolute;",
		"width: 72px;\n  height: 72px;",
		"background: #fff;\n  border-radius: 20px;\n  box-shadow: var(--shadow-md);",
		".bus-chip-image {\n  position: absolute;\n  top: 21%;\n  left: 21%;",
		"width: 58%;\n  height: 58%;\n  max-width: 58%;\n  max-height: 58%;\n  object-fit: contain;",
	} {
		if !strings.Contains(css, expected) {
			t.Errorf("fixed icon-square CSS does not contain %q", expected)
		}
	}
	for _, unexpected := range []string{
		".bus-chip.has-custom-image", ".bus-chip-image {\n  background:",
		".bus-chip::before", ".bus-chip::after", ".bus-chip {\n  background-image:",
		".bus-chip {\n  mask:", ".bus-chip {\n  -webkit-mask:",
	} {
		if strings.Contains(css, unexpected) {
			t.Fatalf("fixed square has a second CSS icon source %q", unexpected)
		}
	}
	if strings.Contains(css, ".bus-chip svg[hidden]") {
		t.Fatal("configured icon CSS changes the square surface instead of only its inner image")
	}
}

func homeCardIconSlot(t *testing.T, body string) string {
	t.Helper()
	marker := ` data-home-card-icon>`
	markerStart := strings.Index(body, marker)
	if markerStart < 0 {
		t.Fatalf("fixed homepage icon square is missing: %s", body)
	}
	start := strings.LastIndex(body[:markerStart], "<div")
	if start < 0 {
		t.Fatalf("fixed homepage icon square opening tag is missing: %s", body)
	}
	slot := body[start:]
	end := strings.Index(slot, "</div>")
	if end < 0 {
		t.Fatalf("fixed homepage icon square is not closed: %s", slot)
	}
	return slot[:end]
}

func TestConfiguredPNGLogoRendersWithoutForcedPreviewBackground(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	repository.settings = domain.SiteSettings{LogoURL: "/uploads/site-logo.png"}
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	data := server.baseData(request, "ОТК", "Описание", "")
	response := httptest.NewRecorder()
	if err := server.render.Render(response, http.StatusOK, "error", data); err != nil {
		t.Fatalf("render public page: %v", err)
	}
	body := response.Body.String()
	logo := `class="brand-mark brand-mark-configured" src="/uploads/site-logo.png"`
	if count := strings.Count(body, logo); count != 2 {
		t.Fatalf("configured PNG logo occurrences = %d, want header and footer; body = %s", count, body)
	}
	if !strings.Contains(body, `<link rel="icon" href="/uploads/site-logo.png" type="image/png">`) {
		t.Fatal("configured PNG favicon is not rendered with its PNG MIME type")
	}

	stylesheet, err := assets.ReadFile("static/css/app.css")
	if err != nil {
		t.Fatal(err)
	}
	css := string(stylesheet)
	start := strings.Index(css, ".site-logo-surface {")
	if start < 0 {
		t.Fatal("site-logo preview surface CSS is missing")
	}
	end := strings.Index(css[start:], "}")
	if end < 0 {
		t.Fatal("site-logo preview surface CSS rule is unterminated")
	}
	if strings.Contains(css[start:start+end], "background") {
		t.Fatal("site-logo preview surface must not force a background behind transparent logos")
	}
}

func TestSiteSettingsAdminSavesBrandNamesAndFallsBackWhenCleared(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	admin := siteSettingsWebAdmin()
	invalid := url.Values{
		"_csrf": {"token"}, "brand_short_name": {strings.Repeat("x", 101)},
		"brand_full_name": {strings.Repeat("x", 301)},
	}
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", invalid, admin)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || repository.saveCalls != 0 {
		t.Fatalf("invalid brand POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	for _, expected := range []string{"Введите краткое название до 100 символов", "Введите полное название до 300 символов"} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("invalid brand response does not contain %q", expected)
		}
	}

	valid := url.Values{
		"_csrf": {"token"}, "brand_short_name": {" ГородКарта "},
		"brand_full_name": {" Городская транспортная карта "},
	}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", valid, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("valid brand POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	if repository.settings.BrandShortName != "ГородКарта" || repository.settings.BrandFullName != "Городская транспортная карта" {
		t.Fatalf("saved brand settings = %#v", repository.settings)
	}

	clear := url.Values{"_csrf": {"token"}, "brand_short_name": {""}, "brand_full_name": {""}}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", clear, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.settings.BrandShortName != service.DefaultBrandShortName ||
		repository.settings.BrandFullName != service.DefaultBrandFullName {
		t.Fatalf("cleared brand POST status = %d, settings = %#v", response.Code, repository.settings)
	}
}

func TestSiteSettingsAdminRendersEmptyStateWithBuiltInLogo(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	repository.loadErr = domain.ErrNotFound
	request := siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, siteSettingsWebAdmin())
	response := httptest.NewRecorder()

	server.Handler().ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("GET empty settings status = %d, want %d; body = %s", response.Code, http.StatusOK, response.Body.String())
	}
	for _, expected := range []string{
		`name="logo_url" value=""`,
		`src="/static/img/logo.svg"`,
		"Встроенный логотип",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("empty settings body does not contain %q", expected)
		}
	}
}

func TestSharedPublicAndAdminRenderingSurvivesBrandingLookupFailure(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	repository.loadErr = errors.New("database unavailable")

	publicRequest := httptest.NewRequest(http.MethodGet, "/", nil)
	publicData := server.baseData(publicRequest, "ОТК", "Описание", "")
	publicData.Status = http.StatusOK
	publicData.Message = "Содержимое"
	if publicData.Branding != service.DefaultSiteBranding() {
		t.Fatalf("public branding = %#v, want built-in defaults", publicData.Branding)
	}
	publicResponse := httptest.NewRecorder()
	if err := server.render.Render(publicResponse, http.StatusOK, "error", publicData); err != nil {
		t.Fatalf("render public page: %v", err)
	}

	adminRequest := siteSettingsAdminRequest(http.MethodGet, "/admin", nil, siteSettingsWebAdmin())
	adminData := server.baseData(adminRequest, "CMS", "", "admin")
	if adminData.Branding != service.DefaultSiteBranding() {
		t.Fatalf("admin branding = %#v, want built-in defaults", adminData.Branding)
	}
	adminResponse := httptest.NewRecorder()
	if err := server.render.Render(adminResponse, http.StatusOK, "admin-dashboard", adminData); err != nil {
		t.Fatalf("render admin page: %v", err)
	}

	for name, body := range map[string]string{
		"public": publicResponse.Body.String(), "admin": adminResponse.Body.String(),
	} {
		if !strings.Contains(body, `class="brand-mark" src="/static/img/logo.svg"`) {
			t.Errorf("%s page does not render the built-in logo", name)
		}
	}
}

func TestSiteSettingsAdminSaveValidatesPersistsAndClearsLogo(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	admin := siteSettingsWebAdmin()

	invalid := url.Values{"_csrf": {"token"}, "logo_url": {"javascript:alert(1).svg"}}
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", invalid, admin)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid POST status = %d, want %d; body = %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}
	if repository.saveCalls != 0 || !strings.Contains(response.Body.String(), "javascript:alert(1).svg") ||
		!strings.Contains(response.Body.String(), "Укажите внутренний путь или HTTPS-адрес изображения") {
		t.Fatalf("invalid POST did not preserve a field error: %s", response.Body.String())
	}

	valid := url.Values{"_csrf": {"token"}, "logo_url": {" /uploads/brand.webp "}}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", valid, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/admin/site-settings?status=site-settings-saved" {
		t.Fatalf("valid POST status = %d, location = %q; body = %s", response.Code, response.Header().Get("Location"), response.Body.String())
	}
	if repository.settings.LogoURL != "/uploads/brand.webp" || repository.saveCalls != 1 {
		t.Fatalf("persisted settings = %#v, calls = %d", repository.settings, repository.saveCalls)
	}

	clear := url.Values{"_csrf": {"token"}, "logo_url": {""}}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", clear, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.settings.LogoURL != "" {
		t.Fatalf("clear POST status = %d, settings = %#v", response.Code, repository.settings)
	}
	branding, err := server.settings.Branding(context.Background())
	if err != nil || branding != service.DefaultSiteBranding() {
		t.Fatalf("cleared branding = %#v, %v", branding, err)
	}
}

func TestSiteSettingsAdminSavesAndRerendersSupportFieldErrors(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	admin := siteSettingsWebAdmin()
	invalid := url.Values{
		"_csrf": {"token"}, "support_phone": {"call-me"},
		"support_email": {"invalid"}, "support_text": {"По будням"},
	}
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", invalid, admin)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || repository.saveCalls != 0 {
		t.Fatalf("invalid support POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	for _, expected := range []string{
		`name="support_phone" value="call-me"`, `name="support_email" value="invalid"`,
		"Укажите телефон из 7–15 цифр", "Проверьте электронную почту",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("invalid support response does not contain %q", expected)
		}
	}

	valid := url.Values{
		"_csrf": {"token"}, "support_phone": {" +7 (846) 111-22-33 "},
		"support_email": {" HELP@EXAMPLE.TEST "}, "support_text": {" Пн–Пт 09:00–18:00 "},
	}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", valid, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("valid support POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	if repository.settings.SupportPhone != "+7 (846) 111-22-33" ||
		repository.settings.SupportEmail != "help@example.test" ||
		repository.settings.SupportText != "Пн–Пт 09:00–18:00" {
		t.Fatalf("saved support settings = %#v", repository.settings)
	}
}

func TestSiteSettingsAdminSavesFooterContentAndRerendersFieldErrors(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	admin := siteSettingsWebAdmin()
	invalid := url.Values{
		"_csrf": {"token"}, "footer_company_name": {strings.Repeat("x", 301)},
		"footer_description": {strings.Repeat("x", 601)}, "footer_address": {strings.Repeat("x", 501)},
	}
	request := siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", invalid, admin)
	response := httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusUnprocessableEntity || repository.saveCalls != 0 {
		t.Fatalf("invalid footer POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	for _, expected := range []string{
		`name="footer_company_name" value="` + strings.Repeat("x", 301) + `"`,
		"Введите юридическое наименование до 300 символов",
		"Введите описание компании до 600 символов", "Введите адрес до 500 символов",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("invalid footer response does not contain %q", expected)
		}
	}

	valid := url.Values{
		"_csrf": {"token"}, "footer_company_name": {" ООО «Тестовый оператор» "},
		"footer_description": {" Оплата проезда для пассажиров "},
		"footer_address":     {" Самара, ул. Тестовая, д. 1 "},
	}
	request = siteSettingsAdminRequest(http.MethodPost, "/admin/site-settings", valid, admin)
	response = httptest.NewRecorder()
	server.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || repository.saveCalls != 1 {
		t.Fatalf("valid footer POST status = %d, calls = %d; body = %s", response.Code, repository.saveCalls, response.Body.String())
	}
	if repository.settings.FooterCompanyName != "ООО «Тестовый оператор»" ||
		repository.settings.FooterDescription != "Оплата проезда для пассажиров" ||
		repository.settings.FooterAddress != "Самара, ул. Тестовая, д. 1" {
		t.Fatalf("saved footer settings = %#v", repository.settings)
	}
}

func TestSiteSettingsAdminRequiresAdministratorAndCSRF(t *testing.T) {
	server, repository := newSiteSettingsWebServer(t)
	handler := server.Handler()

	request := httptest.NewRequest(http.MethodGet, "/admin/site-settings", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login?status=auth-required" {
		t.Fatalf("anonymous GET status = %d, location = %q", response.Code, response.Header().Get("Location"))
	}

	editor := &domain.User{ID: "00000000-0000-0000-0000-000000000002", Login: "editor", Role: domain.RoleEditor, Active: true}
	request = siteSettingsAdminRequest(http.MethodGet, "/admin/site-settings", nil, editor)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("editor GET status = %d, want %d", response.Code, http.StatusForbidden)
	}

	request = httptest.NewRequest(http.MethodGet, "/admin/home-transport-card-preview.css", nil)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusSeeOther || response.Header().Get("Location") != "/login?status=auth-required" {
		t.Fatalf("anonymous preview CSS status = %d, location = %q", response.Code, response.Header().Get("Location"))
	}

	request = siteSettingsAdminRequest(http.MethodGet, "/admin/home-transport-card-preview.css", nil, editor)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("editor preview CSS status = %d, want %d", response.Code, http.StatusForbidden)
	}

	form := url.Values{"logo_url": {"/uploads/logo.png"}}
	request = httptest.NewRequest(http.MethodPost, "/admin/site-settings", strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request = request.WithContext(context.WithValue(request.Context(), userContextKey, siteSettingsWebAdmin()))
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden || repository.saveCalls != 0 {
		t.Fatalf("CSRF POST status = %d, save calls = %d", response.Code, repository.saveCalls)
	}
}

func newSiteSettingsWebServer(t *testing.T) (*Server, *siteSettingsWebRepository) {
	t.Helper()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	repository := &siteSettingsWebRepository{}
	audit := &siteSettingsWebAudit{}
	clock := siteSettingsWebClock{}
	return &Server{
		config: ServerConfig{
			PublicURL: "https://example.test", CookieName: "session",
			MaxBodyBytes: 1 << 20,
		},
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
		render:   renderer,
		auth:     &service.Auth{},
		content:  service.NewContent(siteSettingsWebContentRepository{}, nil, audit, nil, clock),
		settings: service.NewSiteSettings(repository, audit, clock),
		limiter:  newRateLimiter(),
	}, repository
}

func siteSettingsAdminRequest(method, target string, form url.Values, actor *domain.User) *http.Request {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request := httptest.NewRequest(method, target, body)
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.AddCookie(&http.Cookie{Name: "otk_csrf", Value: "token"})
	}
	return request.WithContext(context.WithValue(request.Context(), userContextKey, actor))
}

func homeCardForm(card domain.HomeTransportCardSettings) url.Values {
	form := url.Values{
		"_csrf":                           {"token"},
		"home_card_configuration_present": {"1"},
		"home_card_background_color":      {card.BackgroundColor},
		"home_card_background_style":      {card.BackgroundStyle},
		"home_card_background_image_url":  {card.BackgroundImageURL},
		"home_card_background_image_mode": {card.BackgroundImageMode},
		"home_card_icon_url":              {card.IconURL},
		"home_card_brand_text":            {card.Brand.Text},
		"home_card_brand_color":           {card.Brand.Color},
		"home_card_title_text":            {card.Title.Text},
		"home_card_title_color":           {card.Title.Color},
		"home_card_number_text":           {card.Number.Text},
		"home_card_number_color":          {card.Number.Color},
		"home_card_region_text":           {card.Region.Text},
		"home_card_region_color":          {card.Region.Color},
		"home_card_ticket_text":           {card.Ticket.Text},
		"home_card_ticket_color":          {card.Ticket.Color},
	}
	for name, enabled := range map[string]bool{
		"home_card_brand_enabled":  card.Brand.Enabled,
		"home_card_title_enabled":  card.Title.Enabled,
		"home_card_number_enabled": card.Number.Enabled,
		"home_card_region_enabled": card.Region.Enabled,
		"home_card_ticket_enabled": card.Ticket.Enabled,
	} {
		if enabled {
			form.Set(name, "on")
		}
	}
	return form
}

func siteSettingsWebAdmin() *domain.User {
	return &domain.User{
		ID: "00000000-0000-0000-0000-000000000001", Login: "admin",
		Role: domain.RoleAdmin, Active: true,
	}
}

type siteSettingsWebRepository struct {
	settings  domain.SiteSettings
	loadErr   error
	saveCalls int
}

func (r *siteSettingsWebRepository) SiteSettings(context.Context) (domain.SiteSettings, error) {
	return r.settings, r.loadErr
}

func (r *siteSettingsWebRepository) SaveSiteSettings(_ context.Context, settings domain.SiteSettings) (domain.SiteSettings, error) {
	r.saveCalls++
	settings.UpdatedAt = time.Date(2026, time.September, 4, 12, 1, 0, 0, time.UTC)
	r.settings = settings
	return settings, nil
}

type siteSettingsWebContentRepository struct{ ports.ContentRepository }

type siteSettingsWebAudit struct {
	ports.AuditRepository
	entries []domain.AuditEntry
}

func (a *siteSettingsWebAudit) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

type siteSettingsWebClock struct{}

func (siteSettingsWebClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
