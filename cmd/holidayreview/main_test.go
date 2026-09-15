package main

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/sotk/site/internal/delivery/web"
)

func TestNewYearReviewUsesProductionDefaults(t *testing.T) {
	data := reviewData("new-year")
	theme := newYearDefaults()
	if data.HolidayTheme.Palette != theme.Palette || data.HolidayTheme.Effects != theme.Effects || !reflect.DeepEqual(data.HolidayTheme.NewYear, theme.NewYear) {
		t.Fatal("review drifted from production configuration")
	}
	// Review query options must never contaminate later requests/defaults.
	r := httptest.NewRequest("GET", "/new-year?twinkle=off&effects=off", nil)
	r.SetPathValue("theme", "new-year")
	reviewPage(r, &data)
	fresh := reviewData("new-year")
	if !reflect.DeepEqual(fresh.HolidayTheme.NewYear, theme.NewYear) || fresh.HolidayTheme.Effects != theme.Effects {
		t.Fatal("fixture mutation leaked")
	}
}

func TestNewYearReviewRendersRealPagesAndCMSVariants(t *testing.T) {
	renderer, err := web.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for _, page := range []string{"home", "news-list", "cards", "tariffs", "faq", "contacts", "content"} {
		t.Run(page, func(t *testing.T) {
			data := reviewData("new-year")
			r := httptest.NewRequest("GET", "/new-year?page="+page+"&card=custom&image=on", nil)
			r.SetPathValue("theme", "new-year")
			templateName := reviewPage(r, &data)
			if templateName != page {
				t.Fatalf("got template %s", templateName)
			}
			response := httptest.NewRecorder()
			if err := renderer.Render(response, http.StatusOK, templateName, data); err != nil {
				t.Fatal(err)
			}
			body := response.Body.String()
			if !strings.Contains(body, "/review-transport-card.css?") {
				t.Fatal("CMS fixture stylesheet is missing")
			}
			css := web.HomeTransportCardStylesheet(data.HomeTransportCardVisual.Card)
			if !strings.Contains(css, "background: #35594C") || !strings.Contains(css, ".transport-card-brand { color: #FFF9ED;") {
				t.Fatal("CMS colors lost in production CSS generation")
			}
			if strings.Contains(body, "review-metrics") {
				t.Fatal("review must not inject behavior")
			}
			if page == "home" {
				for _, marker := range []string{"new-year-santa-hat", "new-year-composition", "МОЯ КАРТА", `data-home-card-icon-image`, `data-home-card-background-image`} {
					if !strings.Contains(body, marker) {
						t.Errorf("missing %s", marker)
					}
				}
			} else if strings.Contains(body, "new-year-composition") || !strings.Contains(body, "new-year-footer-art-quiet") {
				t.Fatal("interior review must use the quiet treatment")
			}
		})
	}
}
