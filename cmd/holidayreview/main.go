package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/core/service"
	"github.com/sotk/site/internal/delivery/web"
)

func main() {
	renderer, err := web.NewRenderer()
	if err != nil {
		log.Fatal(err)
	}
	static, err := web.StaticFS()
	if err != nil {
		log.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	mux.HandleFunc("GET /holiday-theme-new-year.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = fmt.Fprint(w, web.HolidayThemeStylesheet(newYearPalette(), domain.HolidayThemeNewYear))
	})
	mux.HandleFunc("GET /review-transport-card.css", func(w http.ResponseWriter, r *http.Request) {
		data := reviewData("new-year")
		r.SetPathValue("theme", "new-year")
		reviewPage(r, &data)
		w.Header().Set("Content-Type", "text/css")
		_, _ = fmt.Fprint(w, web.HomeTransportCardStylesheet(data.HomeTransportCardVisual.Card))
	})
	mux.HandleFunc("GET /holiday-theme-spring.css", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		_, _ = fmt.Fprint(w, paletteCSS(springPalette()))
	})
	for slug, theme := range additionalReviewThemes {
		path := "/holiday-theme-" + slug + ".css"
		palette := theme.palette
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/css")
			_, _ = fmt.Fprint(w, paletteCSS(palette))
		})
	}
	mux.HandleFunc("GET /{theme}", func(w http.ResponseWriter, r *http.Request) {
		data := reviewData(r.PathValue("theme"))
		templateName := reviewPage(r, &data)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := renderer.Render(w, http.StatusOK, templateName, data); err != nil {
			log.Printf("render review: %v", err)
		}
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:18086", mux))
}

func reviewData(theme string) web.ViewData {
	data := web.ViewData{
		Title: "ОТК", Description: "Проверка праздничной темы",
		Canonical: "http://127.0.0.1:18086/" + theme, Year: 2026,
		Branding: service.DefaultSiteBranding(),
		Contacts: service.DefaultSiteContacts(),
		Footer:   service.DefaultSiteFooter(),
		Home: domain.HomeContent{Page: domain.Page{
			Lead: "Транспортная карта для удобных поездок по Самарской области",
		}},
		HomeTransportCardVisual: web.TransportCardVisualView{Card: service.DefaultHomeTransportCard()},
		Menu: []web.MenuItem{
			{Item: domain.NavigationItem{ID: "cards", Label: "Карты", TargetType: domain.NavigationTargetCustomURL}, URL: "/cards"},
			{Item: domain.NavigationItem{ID: "tariffs", Label: "Тарифы", TargetType: domain.NavigationTargetCustomURL}, URL: "/tariffs"},
			{
				Item: domain.NavigationItem{ID: "passengers", Label: "Пассажирам", TargetType: domain.NavigationTargetNone},
				Children: []web.MenuItem{{
					Item: domain.NavigationItem{ID: "documents", Label: "Документы", TargetType: domain.NavigationTargetCustomURL}, URL: "/documents",
				}},
			},
			{Item: domain.NavigationItem{ID: "help", Label: "Помощь", TargetType: domain.NavigationTargetCustomURL}, URL: "/faq"},
		},
		Form: map[string]string{}, Errors: map[string]string{},
	}
	switch theme {
	case "new-year":
		theme := newYearDefaults()
		data.HolidayTheme = web.HolidayThemeView{
			Enabled: true, Key: theme.Key,
			BodyClass: "holiday-theme-new-year", StylesheetURL: "/holiday-theme-new-year.css",
			GreetingTitle: "С Новым годом и добрыми зимними праздниками!",
			GreetingText:  "Желаем спокойных дорог, тёплых встреч и приятных поездок по всей Самарской области.\nПусть каждый маршрут приводит к хорошим событиям.",
			HasGreeting:   true, Palette: theme.Palette, Effects: theme.Effects, NewYear: theme.NewYear,
		}
	case "spring":
		data.HolidayTheme = web.HolidayThemeView{
			Enabled: true, Key: domain.HolidayThemeSpring,
			BodyClass: "holiday-theme-spring", StylesheetURL: "/holiday-theme-spring.css",
			GreetingTitle: "С весной и началом нового тёплого сезона!",
			GreetingText:  "Желаем лёгких поездок, солнечного настроения и красивых маршрутов по всей Самарской области.\nПусть дорога каждый день радует новыми встречами.",
			HasGreeting:   true, Palette: springPalette(),
			Effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium},
			Spring:  &domain.SpringHolidayThemeOptions{PetalCount: 12, PetalDrift: true, BotanicalGrowth: true},
		}
	}
	if theme, ok := additionalReviewThemes[theme]; ok {
		data.HolidayTheme = web.HolidayThemeView{
			Enabled: true, Key: theme.key,
			BodyClass: theme.bodyClass, StylesheetURL: "/holiday-theme-" + string(theme.key) + ".css",
			GreetingTitle: theme.greeting,
			GreetingText:  "Желаем добрых событий, спокойных дорог и приятных поездок по Самарской области.",
			HasGreeting:   true, Palette: theme.palette,
			Effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium},
		}
	}
	return data
}

type additionalReviewTheme struct {
	key       domain.HolidayThemeKey
	bodyClass string
	greeting  string
	palette   domain.HolidayThemePalette
}

var additionalReviewThemes = map[string]additionalReviewTheme{
	"defenders-day": {
		key: domain.HolidayThemeDefendersDay, bodyClass: "holiday-theme-defenders-day",
		greeting: "С Днём защитника Отечества!",
		palette: domain.HolidayThemePalette{
			Primary: "#28517A", PrimaryDark: "#142F4C", Accent: "#9A7432", AccentSoft: "#DCE8F2",
			HeroBackground: "#EEF3F8", FooterBackground: "#142F4C", Surface: "#FFFFFF", Text: "#17283A",
		},
	},
	"womens-day": {
		key: domain.HolidayThemeWomensDay, bodyClass: "holiday-theme-womens-day",
		greeting: "С Международным женским днём!",
		palette: domain.HolidayThemePalette{
			Primary: "#466653", PrimaryDark: "#263E31", Accent: "#9C4F70", AccentSoft: "#F2E3ED",
			HeroBackground: "#FBF8F1", FooterBackground: "#263E31", Surface: "#FFFFFF", Text: "#26302A",
		},
	},
	"victory-day": {
		key: domain.HolidayThemeVictoryDay, bodyClass: "holiday-theme-victory-day",
		greeting: "С Днём Победы!",
		palette: domain.HolidayThemePalette{
			Primary: "#7B292D", PrimaryDark: "#3B1D1F", Accent: "#A77A35", AccentSoft: "#EFE3CF",
			HeroBackground: "#F7F2E8", FooterBackground: "#3B2523", Surface: "#FFFFFF", Text: "#292523",
		},
	},
	"russia-day": {
		key: domain.HolidayThemeRussiaDay, bodyClass: "holiday-theme-russia-day",
		greeting: "С Днём России!",
		palette: domain.HolidayThemePalette{
			Primary: "#2457A5", PrimaryDark: "#173B73", Accent: "#B72F3D", AccentSoft: "#DFE8F5",
			HeroBackground: "#F7F9FC", FooterBackground: "#173B73", Surface: "#FFFFFF", Text: "#17263B",
		},
	},
	"knowledge-day": {
		key: domain.HolidayThemeKnowledgeDay, bodyClass: "holiday-theme-knowledge-day",
		greeting: "С Днём знаний!",
		palette: domain.HolidayThemePalette{
			Primary: "#754512", PrimaryDark: "#45290E", Accent: "#B85B20", AccentSoft: "#F7E3B4",
			HeroBackground: "#FFF8E8", FooterBackground: "#45290E", Surface: "#FFFFFF", Text: "#302516",
		},
	},
}

// Resolve registry defaults through the production service; this read-only
// fixture has no database and never changes saved administrator settings.
type reviewThemeRepository struct{ ports.HolidayThemeRepository }

func (reviewThemeRepository) HolidayThemeState(context.Context) (domain.HolidayThemeState, error) {
	return domain.HolidayThemeState{Enabled: true, ActiveThemeKey: domain.HolidayThemeNewYear}, nil
}
func (reviewThemeRepository) HolidayThemeConfig(context.Context, domain.HolidayThemeKey) (domain.HolidayThemeConfig, error) {
	return domain.HolidayThemeConfig{}, domain.ErrNotFound
}
func newYearDefaults() domain.ActiveHolidayTheme {
	theme, err := service.NewHolidayThemes(reviewThemeRepository{}, nil, nil).Active(context.Background())
	if err != nil {
		panic(err)
	}
	return theme
}
func newYearPalette() domain.HolidayThemePalette { return newYearDefaults().Palette }

// Every review uses the real templates/assets. Query variants are fixture data,
// not an unsaved CMS preview. Production's “Open site” shows saved active settings.
func reviewPage(r *http.Request, data *web.ViewData) string {
	if r.PathValue("theme") != "new-year" {
		return "home"
	}
	q := r.URL.Query()
	data.TransportCardStylesheetURL = "/review-transport-card.css?" + q.Encode()
	if q.Get("user") == "admin" {
		data.User = &domain.User{Login: "admin", Role: domain.RoleAdmin}
	}
	if q.Get("branding") == "long" {
		data.Branding.ShortName = "ОТК Самарской области"
		data.Branding.FullName = "Объединённая транспортная карта Самары и Самарской области"
		data.Branding.LogoURL = "/static/img/logo.svg"
		data.Branding.LogoConfigured = true
	}
	if q.Get("menu") == "full" {
		for _, label := range []string{"Новости", "О компании", "Контакты"} {
			data.Menu = append(data.Menu, web.MenuItem{Item: domain.NavigationItem{Label: label, TargetType: domain.NavigationTargetCustomURL}, URL: "/contacts"})
		}
	}
	if q.Get("intensity") == "medium" {
		data.HolidayTheme.Effects.Intensity = domain.HolidayThemeIntensityMedium
	}
	if q.Get("effects") == "off" {
		data.HolidayTheme.Effects.Enabled = false
	}
	if q.Get("twinkle") == "off" {
		data.HolidayTheme.NewYear.LightTwinkle = false
	}
	if q.Get("greeting") == "off" {
		data.HolidayTheme.HasGreeting = false
	}
	if q.Get("card") == "custom" {
		card := &data.HomeTransportCardVisual.Card
		card.IconURL = "/static/img/logo.svg"
		card.BackgroundStyle = "solid"
		card.BackgroundColor = "#35594C"
		card.Brand.Text = "МОЯ КАРТА"
		card.Brand.Color = "#FFF9ED"
		card.Title.Enabled = false
		if q.Get("image") == "on" {
			card.BackgroundImageURL = "/static/img/logo.svg"
			card.BackgroundImageMode = "contain"
		}
	}
	page := q.Get("page")
	titles := map[string]string{"news-list": "Новости", "cards": "Карты", "tariffs": "Тарифы", "faq": "Вопросы и ответы", "contacts": "Контакты", "content": "Пассажирам"}
	title, ok := titles[page]
	if !ok {
		return "home"
	}
	data.Title = title
	data.Page = domain.Page{Title: title, Lead: "Информация о транспортных картах и поездках по Самарской области.", BodyHTML: "<h2>Как пользоваться картой</h2><p>Приложите карту к терминалу при посадке. Сохраняйте её до конца поездки.</p>"}
	data.Cities = []domain.City{{Name: "Самара"}}
	data.Products = []domain.CardProduct{{Name: "Единая транспортная карта", City: "Самара", Audience: "Для всех пассажиров", Description: "<p>Удобная оплата поездок в городском транспорте.</p>"}}
	data.Tariffs = []domain.Tariff{{Name: "Городской проездной", City: "Самара", Description: "<p>Поездки по городским маршрутам.</p>", PriceKopeks: 150000, Period: "месяц"}}
	data.FAQs = []domain.FAQ{{Question: "Как пополнить транспортную карту?", Answer: "<p>Воспользуйтесь личным кабинетом или обратитесь в пункт обслуживания.</p>"}}
	data.NewsPage = domain.NewsPage{Items: []domain.NewsItem{{Slug: "review", Title: "Работа транспорта в праздничные дни", Excerpt: "Проверяйте расписание перед поездкой.", PublishedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}}}
	return page
}

func springPalette() domain.HolidayThemePalette {
	return domain.HolidayThemePalette{
		Primary: "#2F6B46", PrimaryDark: "#1E4930", Accent: "#B64874",
		AccentSoft: "#F6D9E4", HeroBackground: "#F7F5EA",
		FooterBackground: "#1E4930", Surface: "#FFFFFF", Text: "#1D2A22",
	}
}

func paletteCSS(p domain.HolidayThemePalette) string {
	return fmt.Sprintf(`:root {
  --blue-900: %s; --blue-800: %s; --blue-700: %s; --blue-600: %s;
  --blue-100: %s; --blue-50: %s; --ink: %s; --muted: %s; --surface: %s;
  --theme-accent: %s; --theme-accent-soft: %s;
  --theme-hero-background-start: %s; --theme-hero-background-end: %s;
  --theme-footer-background: %s;
}`,
		p.PrimaryDark, p.PrimaryDark, p.Primary, p.Primary, p.AccentSoft,
		p.HeroBackground, p.Text, p.Text, p.Surface, p.Accent, p.AccentSoft,
		p.HeroBackground, p.HeroBackground, p.FooterBackground)
}
