package main

import (
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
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
	mux.HandleFunc("GET /{theme}", func(w http.ResponseWriter, r *http.Request) {
		data := reviewData(r.PathValue("theme"))
		response := httptest.NewRecorder()
		if err := renderer.Render(response, http.StatusOK, "home", data); err != nil {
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
		Home: domain.HomeContent{Page: domain.Page{
			Lead: "Транспортная карта для удобных поездок по Самарской области",
		}},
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
	return data
}

func newYearPalette() domain.HolidayThemePalette {
	return domain.HolidayThemePalette{
		Primary: "#0B3B60", PrimaryDark: "#06243C", Accent: "#C79A2B",
		AccentSoft: "#F4E4B5", HeroBackground: "#EAF3F8",
		FooterBackground: "#06243C", Surface: "#FFFFFF", Text: "#132235",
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
    visibleControls: visibleControls.length, blockedControls: blocked.length
  });
});
</script>`

var _ = time.Now
