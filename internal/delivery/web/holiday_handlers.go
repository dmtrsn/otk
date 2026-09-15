package web

import (
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/sotk/site/internal/core/domain"
)

// HolidayThemeView is the zero-value-safe public presentation model. It
// contains only service-validated values and code-owned rendering metadata.
type HolidayThemeView struct {
	Enabled       bool
	Key           domain.HolidayThemeKey
	BodyClass     string
	StylesheetURL string
	GreetingTitle string
	GreetingText  string
	HasGreeting   bool
	Palette       domain.HolidayThemePalette
	Effects       domain.HolidayThemeEffects
	NewYear       *domain.NewYearHolidayThemeOptions
	NewYearSnow   []NewYearSnowParticleView
	Spring        *domain.SpringHolidayThemeOptions
}

type NewYearSnowParticleView struct {
	Index int
	Depth string
}

var newYearSnowDepths = [...]string{
	"far", "mid", "far", "far", "far", "near",
	"mid", "far", "far", "mid", "far", "far",
}

func newYearSnowParticles(effects domain.HolidayThemeEffects, options *domain.NewYearHolidayThemeOptions) []NewYearSnowParticleView {
	if !effects.Enabled || options == nil || options.SnowDensity <= 0 {
		return nil
	}
	limit := 6
	if effects.Intensity == domain.HolidayThemeIntensityMedium {
		limit = len(newYearSnowDepths)
	}
	count := min(options.SnowDensity, limit)
	particles := make([]NewYearSnowParticleView, 0, count)
	for index := range count {
		particles = append(particles, NewYearSnowParticleView{
			Index: index + 1,
			Depth: newYearSnowDepths[index],
		})
	}
	return particles
}

// holidayThemeFrontendPlugin is the frontend extension boundary. A visual
// implementation attaches a code-owned template file to one theme; NewRenderer
// clones the base page set for that key, so another holiday can replace the
// same header/footer/home hooks with entirely different markup.
type holidayThemeFrontendPlugin struct {
	bodyClass     string
	templateFiles []string
}

var holidayThemeFrontendPlugins = map[domain.HolidayThemeKey]holidayThemeFrontendPlugin{
	domain.HolidayThemeNewYear: {
		bodyClass:     "holiday-theme-new-year",
		templateFiles: []string{"templates/holiday/new-year-composition.gohtml", "templates/holiday/new-year-garlands.gohtml"},
	},
	domain.HolidayThemeSpring: {
		bodyClass:     "holiday-theme-spring",
		templateFiles: []string{"templates/holiday/spring.gohtml"},
	},
	domain.HolidayThemeDefendersDay: {
		bodyClass:     "holiday-theme-defenders-day",
		templateFiles: []string{"templates/holiday/defenders-day.gohtml"},
	},
	domain.HolidayThemeWomensDay: {
		bodyClass:     "holiday-theme-womens-day",
		templateFiles: []string{"templates/holiday/womens-day.gohtml"},
	},
	domain.HolidayThemeVictoryDay: {
		bodyClass:     "holiday-theme-victory-day",
		templateFiles: []string{"templates/holiday/victory-day.gohtml"},
	},
	domain.HolidayThemeRussiaDay: {
		bodyClass:     "holiday-theme-russia-day",
		templateFiles: []string{"templates/holiday/russia-day.gohtml"},
	},
	domain.HolidayThemeKnowledgeDay: {
		bodyClass:     "holiday-theme-knowledge-day",
		templateFiles: []string{"templates/holiday/knowledge-day.gohtml"},
	},
}

func newHolidayThemeView(theme domain.ActiveHolidayTheme) HolidayThemeView {
	plugin, supported := holidayThemeFrontendPlugins[theme.Key]
	if theme.Key == "" || !supported {
		return HolidayThemeView{}
	}
	version := strconv.FormatInt(theme.UpdatedAt.UnixNano(), 10)
	return HolidayThemeView{
		Enabled:       true,
		Key:           theme.Key,
		BodyClass:     plugin.bodyClass,
		StylesheetURL: "/holiday-theme.css?v=" + version,
		GreetingTitle: theme.GreetingTitle,
		GreetingText:  theme.GreetingText,
		HasGreeting:   theme.GreetingTitle != "" || theme.GreetingText != "",
		Palette:       theme.Palette,
		Effects:       theme.Effects,
		NewYear:       theme.NewYear,
		Spring:        theme.Spring,
	}
}

func (s *Server) publicHolidayTheme(r *http.Request) HolidayThemeView {
	if s.holiday == nil || isAdminPath(r.URL.Path) {
		return HolidayThemeView{}
	}
	theme, err := s.holiday.Active(r.Context())
	if err != nil {
		if s.logger != nil {
			s.logger.Error("load active holiday theme", "error", err, "request_id", requestID(r))
		}
		return HolidayThemeView{}
	}
	return newHolidayThemeView(theme)
}

func isAdminPath(path string) bool {
	return path == "/admin" || strings.HasPrefix(path, "/admin/")
}

func (s *Server) holidayThemeCSS(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	if s.holiday == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	theme, err := s.holiday.Active(r.Context())
	if err != nil {
		if s.logger != nil {
			s.logger.Error("generate holiday theme stylesheet", "error", err, "request_id", requestID(r))
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if !newHolidayThemeView(theme).Enabled {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	etag := holidayThemeETag(theme)
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	w.Header().Set("ETag", etag)
	if requestETagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = io.WriteString(w, HolidayThemeStylesheet(theme.Palette))
}

func holidayThemeETag(theme domain.ActiveHolidayTheme) string {
	return fmt.Sprintf(`"holiday-theme-%s-%d"`, theme.Key, theme.UpdatedAt.UnixNano())
}

func requestETagMatches(header, etag string) bool {
	for candidate := range strings.SplitSeq(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == etag || candidate == "W/"+etag {
			return true
		}
	}
	return false
}

// HolidayThemeStylesheet renders the shared public/review palette CSS using a
// fixed declaration allowlist. Palette keys and property names never come from
// persisted data; values must be normalized and validated by the theme service.
func HolidayThemeStylesheet(palette domain.HolidayThemePalette) string {
	return fmt.Sprintf(`:root {
  --blue-900: %s;
  --blue-800: %s;
  --blue-700: %s;
  --blue-600: %s;
  --blue-100: %s;
  --blue-50: %s;
  --ink: %s;
  --muted: %s;
  --surface: %s;
  --theme-accent: %s;
  --theme-accent-soft: %s;
  --theme-hero-background-start: %s;
  --theme-hero-background-end: %s;
  --theme-footer-background: %s;
}
`,
		palette.PrimaryDark,
		palette.PrimaryDark,
		palette.Primary,
		palette.Primary,
		palette.AccentSoft,
		palette.HeroBackground,
		palette.Text,
		palette.Text,
		palette.Surface,
		palette.Accent,
		palette.AccentSoft,
		palette.HeroBackground,
		palette.HeroBackground,
		palette.FooterBackground,
	)
}
