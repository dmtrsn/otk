package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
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
		_, _ = fmt.Fprint(w, paletteCSS(newYearPalette()))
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
		templateName := "home"
		if r.PathValue("theme") == "new-year" && r.URL.Query().Get("page") == "content" {
			templateName = "content"
			data.Page = domain.Page{
				Title: "Пассажирам",
				Lead:  "Полезная информация о транспортных картах и поездках.",
				BodyHTML: `<h2>Как пользоваться картой</h2><p>Приложите карту к терминалу при посадке. ` +
					`Сохраняйте её до конца поездки и проверяйте актуальные тарифы перед маршрутом.</p>`,
			}
		}
		response := httptest.NewRecorder()
		if err := renderer.Render(response, http.StatusOK, templateName, data); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		body := strings.Replace(response.Body.String(), "</body>", metricsScript+"</body>", 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprint(w, body)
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
		data.HolidayTheme = web.HolidayThemeView{
			Enabled: true, Key: domain.HolidayThemeNewYear,
			BodyClass: "holiday-theme-new-year", StylesheetURL: "/holiday-theme-new-year.css",
			GreetingTitle: "С Новым годом и добрыми зимними праздниками!",
			GreetingText:  "Желаем спокойных дорог, тёплых встреч и приятных поездок по всей Самарской области.\nПусть каждый маршрут приводит к хорошим событиям.",
			HasGreeting:   true, Palette: newYearPalette(),
			Effects: domain.HolidayThemeEffects{Enabled: true, Intensity: domain.HolidayThemeIntensityMedium},
			NewYear: &domain.NewYearHolidayThemeOptions{SnowDensity: 24, LightTwinkle: true},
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
	data.HomeTransportCardVisual.NewYearHat = data.HolidayTheme.Key == domain.HolidayThemeNewYear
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

func newYearPalette() domain.HolidayThemePalette {
	return domain.HolidayThemePalette{
		Primary: "#174F73", PrimaryDark: "#071F35", Accent: "#C99C46",
		AccentSoft: "#EDE4C7", HeroBackground: "#E8F0F4",
		FooterBackground: "#071F35", Surface: "#FFFFFF", Text: "#152536",
	}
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

const metricsScript = `<pre id="review-metrics" hidden>pending</pre><script>
const reviewMenu = new URLSearchParams(location.search).get('menu');
setTimeout(() => {
  if (reviewMenu === 'mobile') {
    const menu = document.querySelector('[data-menu]');
    menu?.classList.add('open');
    if (menu) menu.style.display = 'block';
    document.querySelector('[data-menu-toggle]')?.setAttribute('aria-expanded', 'true');
  }
  if (reviewMenu === 'submenu') {
    const submenuItem = document.querySelector('.has-submenu');
    const submenu = submenuItem?.querySelector('.submenu');
    submenuItem?.classList.add('submenu-open');
    if (submenu) {
      submenu.style.visibility = 'visible';
      submenu.style.opacity = '1';
      submenu.style.transform = 'none';
    }
    document.querySelector('.submenu-toggle')?.setAttribute('aria-expanded', 'true');
  }
  requestAnimationFrame(() => {
  const visibleControls = [...document.querySelectorAll('a,button,input,select,textarea')].filter((node) => {
    const rect = node.getBoundingClientRect();
    const style = getComputedStyle(node);
    return rect.width > 0 && rect.height > 0 && rect.left >= 0 && rect.right <= innerWidth &&
      rect.top >= 0 && rect.bottom <= innerHeight && style.visibility !== 'hidden' && style.display !== 'none';
  });
  const blocked = visibleControls.filter((node) => {
    const rect = node.getBoundingClientRect();
    const hit = document.elementFromPoint(rect.left + rect.width / 2, rect.top + rect.height / 2);
    return hit && hit !== node && !node.contains(hit);
  });
  document.querySelector('#review-metrics').textContent = JSON.stringify({
    innerWidth, innerHeight, documentWidth: document.documentElement.scrollWidth,
    bodyWidth: document.body.scrollWidth,
    horizontalOverflow: document.documentElement.scrollWidth > innerWidth,
    decorations: document.querySelectorAll('[data-holiday-decoration]').length,
    animations: document.getAnimations().filter((item) => item.playState === 'running').length,
    reducedMotion: matchMedia('(prefers-reduced-motion: reduce)').matches,
    visibleControls: visibleControls.length, blockedControls: blocked.length,
    blockedControlLabels: blocked.map((node) => (node.getAttribute('aria-label') || node.textContent || node.tagName).trim().slice(0, 80))
  });
  });
}, 50);
</script>`

var _ = time.Now
