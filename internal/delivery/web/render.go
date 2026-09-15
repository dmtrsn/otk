package web

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

type MenuItem struct {
	Item          domain.NavigationItem
	URL           string
	Active        bool
	SectionActive bool
	Children      []MenuItem
}

type NavigationAdminItem struct {
	Item        domain.NavigationItem
	Children    []NavigationAdminItem
	CanMoveUp   bool
	CanMoveDown bool
	Child       bool
	CSRF        string
}

type richTextEditor struct {
	ID    string
	Name  string
	Label string
	Value string
}

type OfficeView struct {
	domain.Office
	PhoneDial  string
	Coordinate string
	SelectURL  string
	MapURL     string
	EmbedURL   string
	Selected   bool
}

type TransportCardVisualView struct {
	Card       domain.HomeTransportCardSettings
	Preview    bool
	NewYearHat bool
}

type TransportCardLabelField struct {
	Key          string
	Heading      string
	EnabledField string
	TextField    string
	ColorField   string
	TextLimit    int
	Value        domain.HomeTransportCardLabel
	Default      domain.HomeTransportCardLabel
}

type ViewData struct {
	Title                             string
	Description                       string
	Canonical                         string
	Active                            string
	Year                              int
	RequestID                         string
	CSRF                              string
	Notice                            string
	User                              *domain.User
	Menu                              []MenuItem
	Form                              map[string]string
	Errors                            map[string]string
	Branding                          domain.SiteBranding
	Contacts                          domain.SiteContacts
	Footer                            domain.SiteFooter
	HomeTransportCardVisual           TransportCardVisualView
	TransportCardStylesheetURL        string
	TransportCardPreviewStylesheetURL string

	Page                   domain.Page
	Home                   domain.HomeContent
	NewsPage               domain.NewsPage
	NewsItem               domain.NewsItem
	Categories             []domain.NewsCategory
	FAQs                   []domain.FAQ
	Documents              []domain.Document
	Offices                []OfficeView
	SelectedOffice         OfficeView
	HasSelectedOffice      bool
	Products               []domain.CardProduct
	Tariffs                []domain.Tariff
	Cities                 []domain.City
	TariffPeriods          []domain.TariffPeriod
	Receipt                *domain.Receipt
	Account                domain.AccountOverview
	Admin                  domain.AdminOverview
	AdminSection           string
	AdminUser              domain.AdminUserDetail
	HolidayThemes          domain.HolidayThemeSettings
	EditHolidayTheme       domain.HolidayThemeConfiguration
	HolidayThemeActiveName string
	HolidayTheme           HolidayThemeView
	EditPage               domain.Page
	NavigationItems        []NavigationAdminItem
	NavigationParents      []domain.NavigationItem
	NavigationPages        []domain.Page
	EditNavigation         domain.NavigationItem
	NavigationHasChildren  bool
	EditNews               domain.NewsItem
	EditFAQ                domain.FAQ
	EditDocument           domain.Document
	EditOffice             domain.Office
	OfficeLatitude         string
	OfficeLongitude        string
	EditProduct            domain.CardProduct
	EditTariff             domain.Tariff
	EditCity               domain.City
	EditTariffPeriod       domain.TariffPeriod
	EditSiteSettings       domain.SiteSettings
	EditHomeCardLabels     []TransportCardLabelField
	Payment                *domain.Payment

	AuthMode      string
	CatalogMode   string
	ReferenceKind string
	IsNew         bool
	Status        int
	Message       string
}

type Renderer struct {
	templates        map[string]*template.Template
	holidayTemplates map[domain.HolidayThemeKey]map[string]*template.Template
}

func NewRenderer() (*Renderer, error) {
	functions := template.FuncMap{
		"money":                 formatMoney,
		"rublesInput":           formatRublesInput,
		"date":                  formatDate,
		"datetime":              formatDateTime,
		"safeHTML":              func(value string) template.HTML { return template.HTML(value) }, // #nosec G203 -- HTML is sanitized in the application layer.
		"pageURL":               pageURL,
		"navigationTargetLabel": navigationTargetLabel,
		"navigationDestination": navigationDestination,
		"seq":                   sequence,
		"statusLabel":           paymentStatusLabel,
		"statusClass":           paymentStatusClass,
		"roleLabel":             roleLabel,
		"auditActionLabel":      auditActionLabel,
		"auditEntityLabel":      auditEntityLabel,
		"auditMeta":             auditMeta,
		"feedbackStatus":        feedbackStatusLabel,
		"feedbackClass":         feedbackStatusClass,
		"initials":              initials,
		"query":                 queryURL,
		"fileSize":              formatFileSize,
		"isImage":               isImagePath,
		"richEditor": func(id, name, label, value string) richTextEditor {
			return richTextEditor{ID: id, Name: name, Label: label, Value: value}
		},
	}
	pages := []string{
		"home", "content", "news-list", "news-detail", "cards", "tariffs",
		"faq", "documents", "contacts", "fiscal", "auth", "account",
		"admin-dashboard", "admin-page-form", "admin-news-form",
		"admin-catalog-form", "admin-user-detail", "admin-holiday-themes", "error",
		"admin-site-settings", "admin-navigation", "admin-navigation-form",
		"admin-references",
	}
	result := &Renderer{
		templates:        make(map[string]*template.Template, len(pages)),
		holidayTemplates: make(map[domain.HolidayThemeKey]map[string]*template.Template),
	}
	for _, page := range pages {
		parsed, err := template.New("layout").Funcs(functions).ParseFS(
			assets,
			"templates/layout.gohtml",
			"templates/partials.gohtml",
			"templates/transport-card-visual.gohtml",
			"templates/holiday/hooks.gohtml",
			"templates/"+page+".gohtml",
		)
		if err != nil {
			return nil, fmt.Errorf("шаблон %s: %w", page, err)
		}
		result.templates[page] = parsed
		for key, plugin := range holidayThemeFrontendPlugins {
			if len(plugin.templateFiles) == 0 {
				continue
			}
			variant, cloneErr := parsed.Clone()
			if cloneErr != nil {
				return nil, fmt.Errorf("копирование шаблона %s для темы %s: %w", page, key, cloneErr)
			}
			if _, parseErr := variant.ParseFS(assets, plugin.templateFiles...); parseErr != nil {
				return nil, fmt.Errorf("шаблон %s для темы %s: %w", page, key, parseErr)
			}
			if result.holidayTemplates[key] == nil {
				result.holidayTemplates[key] = make(map[string]*template.Template, len(pages))
			}
			result.holidayTemplates[key][page] = variant
		}
	}
	return result, nil
}

func (r *Renderer) Render(w http.ResponseWriter, status int, name string, data ViewData) error {
	view, ok := r.templates[name]
	if !ok {
		return fmt.Errorf("неизвестный шаблон %q", name)
	}
	// Keep the square's seasonal overlay exclusive to the public homepage,
	// including development renders, and out of administrator card previews.
	data.HomeTransportCardVisual.NewYearHat = name == "home" && data.Active != "admin" &&
		!data.HomeTransportCardVisual.Preview && data.HolidayTheme.Enabled && data.HolidayTheme.Key == domain.HolidayThemeNewYear
	if data.HomeTransportCardVisual.NewYearHat {
		data.HolidayTheme.NewYearSnow = newYearSnowParticles(data.HolidayTheme.Effects, data.HolidayTheme.NewYear)
	} else {
		data.HolidayTheme.NewYearSnow = nil
	}
	if data.HolidayTheme.Enabled {
		if themedPages := r.holidayTemplates[data.HolidayTheme.Key]; themedPages != nil {
			if themedView := themedPages[name]; themedView != nil {
				view = themedView
			}
		}
	}
	var output bytes.Buffer
	if err := view.ExecuteTemplate(&output, "layout", data); err != nil {
		return fmt.Errorf("рендеринг %s: %w", name, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err := output.WriteTo(w)
	return err
}

func StaticFS() (fs.FS, error) {
	return fs.Sub(assets, "static")
}

func formatMoney(kopeks int64) string {
	sign := ""
	if kopeks < 0 {
		sign = "−"
		kopeks = -kopeks
	}
	rubles := strconv.FormatInt(kopeks/100, 10)
	for index := len(rubles) - 3; index > 0; index -= 3 {
		rubles = rubles[:index] + " " + rubles[index:]
	}
	if kopeks%100 == 0 {
		return sign + rubles + " ₽"
	}
	return fmt.Sprintf("%s%s,%02d ₽", sign, rubles, kopeks%100)
}

func formatRublesInput(kopeks int64) string {
	if kopeks%100 == 0 {
		return strconv.FormatInt(kopeks/100, 10)
	}
	return fmt.Sprintf("%d.%02d", kopeks/100, kopeks%100)
}

var russianMonths = [...]string{
	"", "января", "февраля", "марта", "апреля", "мая", "июня",
	"июля", "августа", "сентября", "октября", "ноября", "декабря",
}

func formatDate(value time.Time) string {
	if value.IsZero() {
		return "—"
	}
	return fmt.Sprintf("%d %s %d", value.Day(), russianMonths[value.Month()], value.Year())
}

func formatDateTime(value time.Time) string {
	if value.IsZero() || value.Year() <= 1970 {
		return "ещё не обновлялось"
	}
	return fmt.Sprintf("%d %s %d, %02d:%02d",
		value.Day(), russianMonths[value.Month()], value.Year(), value.Hour(), value.Minute())
}

func pageURL(page domain.Page) string {
	return pagePath(page.Slug)
}

func pagePath(slug string) string {
	if slug == "home" {
		return "/"
	}
	return "/" + slug
}

func navigationTargetLabel(target domain.NavigationTargetType) string {
	switch target {
	case domain.NavigationTargetPage:
		return "Страница сайта"
	case domain.NavigationTargetCustomURL:
		return "Своя ссылка"
	case domain.NavigationTargetNone:
		return "Без ссылки"
	default:
		return "Неизвестно"
	}
}

func navigationDestination(item domain.NavigationItem) string {
	switch item.TargetType {
	case domain.NavigationTargetPage:
		if item.PageSlug != "" {
			return pagePath(item.PageSlug)
		}
		return "Страница недоступна"
	case domain.NavigationTargetCustomURL:
		return item.CustomURL
	case domain.NavigationTargetNone:
		return "Группа без ссылки"
	default:
		return "—"
	}
}

func sequence(from, to int) []int {
	if from < 1 {
		from = 1
	}
	if to < from || to-from > 100 {
		return nil
	}
	result := make([]int, 0, to-from+1)
	for value := from; value <= to; value++ {
		result = append(result, value)
	}
	return result
}

func paymentStatusLabel(status domain.PaymentStatus) string {
	switch status {
	case domain.PaymentPaid:
		return "Оплачен"
	case domain.PaymentFailed:
		return "Ошибка"
	case domain.PaymentCancelled:
		return "Отменён"
	default:
		return "Ожидает оплаты"
	}
}

func paymentStatusClass(status domain.PaymentStatus) string {
	switch status {
	case domain.PaymentPaid:
		return "status-success"
	case domain.PaymentFailed, domain.PaymentCancelled:
		return "status-danger"
	default:
		return "status-pending"
	}
}

func roleLabel(role domain.Role) string {
	switch role {
	case domain.RoleAdmin:
		return "Администратор"
	case domain.RoleEditor:
		return "Редактор"
	default:
		return "Пользователь"
	}
}

func feedbackStatusLabel(status domain.FeedbackStatus) string {
	switch status {
	case domain.FeedbackInProgress:
		return "В работе"
	case domain.FeedbackClosed:
		return "Закрыто"
	default:
		return "Новое"
	}
}

func feedbackStatusClass(status domain.FeedbackStatus) string {
	switch status {
	case domain.FeedbackInProgress:
		return "status-pending"
	case domain.FeedbackClosed:
		return "status-success"
	default:
		return "status-new"
	}
}

func auditActionLabel(action string) string {
	switch action {
	case "register":
		return "Регистрация"
	case "login":
		return "Вход"
	case "logout":
		return "Выход"
	case "create":
		return "Создание"
	case "update":
		return "Изменение"
	case "delete":
		return "Удаление"
	case "reorder":
		return "Изменение порядка"
	case "set_active":
		return "Смена доступа"
	case "upload":
		return "Загрузка"
	case "paid":
		return "Оплата"
	default:
		return action
	}
}

func auditEntityLabel(entity string) string {
	switch entity {
	case "user":
		return "пользователь"
	case "session":
		return "сессия"
	case "transport_card":
		return "транспортная карта"
	case "payment":
		return "платёж"
	case "page":
		return "страница"
	case "news":
		return "новость"
	case "faq":
		return "FAQ"
	case "document":
		return "документ"
	case "office":
		return "офис"
	case "card_product":
		return "вид карты"
	case "tariff":
		return "тариф"
	case "city":
		return "город"
	case "tariff_period":
		return "период тарифа"
	case "file":
		return "файл"
	case "feedback":
		return "обращение"
	case "site_settings":
		return "настройки сайта"
	case "navigation_item":
		return "пункт навигации"
	default:
		return entity
	}
}

func auditMeta(metadata map[string]string) string {
	if len(metadata) == 0 {
		return ""
	}
	keys := make([]string, 0, len(metadata))
	for key := range metadata {
		if strings.TrimSpace(metadata[key]) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+metadata[key])
	}
	return strings.Join(parts, " · ")
}

func initials(value string) string {
	runes := []rune(strings.TrimSpace(value))
	if len(runes) == 0 {
		return "ОТ"
	}
	return strings.ToUpper(string(runes[0]))
}

func queryURL(base string, values ...any) string {
	query := url.Values{}
	for index := 0; index+1 < len(values); index += 2 {
		key := fmt.Sprint(values[index])
		value := fmt.Sprint(values[index+1])
		if strings.TrimSpace(value) == "" {
			continue
		}
		query.Set(key, value)
	}
	if encoded := query.Encode(); encoded != "" {
		return base + "?" + encoded
	}
	return base
}

func formatFileSize(size int64) string {
	switch {
	case size <= 0:
		return ""
	case size < 1024:
		return fmt.Sprintf("%d Б", size)
	case size < 1<<20:
		return fmt.Sprintf("%.1f КБ", float64(size)/1024)
	default:
		return fmt.Sprintf("%.1f МБ", float64(size)/(1<<20))
	}
}

func isImagePath(value string) bool {
	switch strings.ToLower(filepath.Ext(value)) {
	case ".jpg", ".jpeg", ".png", ".webp", ".gif":
		return true
	default:
		return false
	}
}
