package web

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func homeTransportCardStylesheetURL(card domain.HomeTransportCardSettings) string {
	version := "default"
	if !card.UpdatedAt.IsZero() {
		version = strconv.FormatInt(card.UpdatedAt.UnixNano(), 10)
	}
	return "/home-transport-card.css?v=1-" + version
}

func homeTransportCardPreviewStylesheetURL(card domain.HomeTransportCardSettings) string {
	query := url.Values{
		"background": {card.BackgroundColor},
		"fill":       {card.BackgroundStyle},
		"brand":      {card.Brand.Color},
		"title":      {card.Title.Color},
		"number":     {card.Number.Color},
		"region":     {card.Region.Color},
		"ticket":     {card.Ticket.Color},
	}
	return "/admin/home-transport-card-preview.css?" + query.Encode()
}

func (s *Server) homeTransportCardCSS(w http.ResponseWriter, r *http.Request) {
	card := service.DefaultHomeTransportCard()
	if s.settings != nil {
		_, _, _, loaded, err := s.settings.Public(r.Context())
		card = loaded
		if err != nil && s.logger != nil {
			s.logger.Error("generate home transport card stylesheet", "error", err, "request_id", requestID(r))
		}
	}
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	etag := fmt.Sprintf(`"home-transport-card-v1-%d"`, card.UpdatedAt.UnixNano())
	w.Header().Set("ETag", etag)
	if requestETagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = io.WriteString(w, homeTransportCardStylesheet(card))
}

func (s *Server) homeTransportCardPreviewCSS(w http.ResponseWriter, r *http.Request) {
	card := service.DefaultHomeTransportCard()
	card.BackgroundColor = r.URL.Query().Get("background")
	card.BackgroundStyle = r.URL.Query().Get("fill")
	card.Brand.Color = r.URL.Query().Get("brand")
	card.Title.Color = r.URL.Query().Get("title")
	card.Number.Color = r.URL.Query().Get("number")
	card.Region.Color = r.URL.Query().Get("region")
	card.Ticket.Color = r.URL.Query().Get("ticket")
	validated, err := service.ValidateHomeTransportCardPreview(card)
	if err != nil {
		w.WriteHeader(http.StatusUnprocessableEntity)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = io.WriteString(w, homeTransportCardStylesheet(validated))
}

// homeTransportCardStylesheet emits only fixed selectors and properties. All
// substitutions are service-normalized #RRGGBB values.
func homeTransportCardStylesheet(card domain.HomeTransportCardSettings) string {
	background := card.BackgroundColor
	if card.BackgroundStyle == "gradient" {
		background = fmt.Sprintf("linear-gradient(120deg, rgba(255, 255, 255, .16), transparent 50%%), linear-gradient(135deg, %s, %s)",
			card.BackgroundColor, homeTransportCardGradientEnd(card.BackgroundColor))
	}
	return fmt.Sprintf(`.transport-card {
  background: %s;
}
.transport-card-brand { color: %s; }
.transport-card-title { color: %s; }
.transport-card-number { color: %s; }
.transport-card-region { color: %s; }
.transport-card-ticket { color: %s; }
`, background, card.Brand.Color, card.Title.Color, card.Number.Color, card.Region.Color, card.Ticket.Color)
}

func homeTransportCardGradientEnd(color string) string {
	if color == service.DefaultHomeCardBackgroundColor {
		return "#084975"
	}
	value, err := strconv.ParseUint(color[1:], 16, 24)
	if err != nil {
		return color
	}
	red := ((value >> 16) & 0xff) * 64 / 100
	green := ((value >> 8) & 0xff) * 64 / 100
	blue := (value & 0xff) * 64 / 100
	return fmt.Sprintf("#%02X%02X%02X", red, green, blue)
}
