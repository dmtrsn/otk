package web

import (
	"errors"
	"net/http"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) adminSiteSettings(w http.ResponseWriter, r *http.Request) {
	s.renderAdminSiteSettings(w, r, http.StatusOK, domain.SiteSettings{}, nil, false)
}

func (s *Server) adminSiteSettingsSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.renderAdminSiteSettings(w, r, http.StatusUnprocessableEntity, domain.SiteSettings{}, map[string]string{
			"_form": "Не удалось прочитать отправленные данные. Повторите попытку.",
		}, true)
		return
	}
	actor := *userFromContext(r.Context())
	submitted, err := s.settings.Save(r.Context(), actor, domain.SiteSettings{
		LogoURL: r.FormValue("logo_url"), BrandShortName: r.FormValue("brand_short_name"),
		BrandFullName: r.FormValue("brand_full_name"), SupportPhone: r.FormValue("support_phone"),
		SupportEmail: r.FormValue("support_email"), SupportText: r.FormValue("support_text"),
		FooterCompanyName: r.FormValue("footer_company_name"),
		FooterDescription: r.FormValue("footer_description"),
		FooterAddress:     r.FormValue("footer_address"),
		HomeTransportCard: domain.HomeTransportCardSettings{
			Configured:          r.FormValue("home_card_configuration_present") == "1",
			BackgroundColor:     r.FormValue("home_card_background_color"),
			BackgroundStyle:     r.FormValue("home_card_background_style"),
			BackgroundImageURL:  r.FormValue("home_card_background_image_url"),
			BackgroundImageMode: r.FormValue("home_card_background_image_mode"),
			IconURL:             r.FormValue("home_card_icon_url"),
			Brand:               submittedHomeCardLabel(r, "home_card_brand"),
			Title:               submittedHomeCardLabel(r, "home_card_title"),
			Number:              submittedHomeCardLabel(r, "home_card_number"),
			Region:              submittedHomeCardLabel(r, "home_card_region"),
			Ticket:              submittedHomeCardLabel(r, "home_card_ticket"),
		},
	}, clientIP(r))
	if err != nil {
		var validation domain.ValidationErrors
		if errors.As(err, &validation) {
			s.renderAdminSiteSettings(w, r, http.StatusUnprocessableEntity, submitted, validation.ByField(), true)
			return
		}
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/site-settings?status=site-settings-saved", http.StatusSeeOther)
}

func (s *Server) renderAdminSiteSettings(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	settings domain.SiteSettings,
	fields map[string]string,
	submitted bool,
) {
	if !submitted {
		actor := *userFromContext(r.Context())
		loaded, err := s.settings.Settings(r.Context(), actor)
		if err != nil {
			s.renderError(w, r, err)
			return
		}
		settings = loaded
	}
	if !settings.HomeTransportCard.Configured {
		settings.HomeTransportCard = service.DefaultHomeTransportCard()
	}
	data := s.baseData(r, "Настройки сайта — ОТК", "Глобальные настройки и фирменный стиль сайта.", "admin")
	data.AdminSection = "site-settings"
	data.EditSiteSettings = settings
	data.HomeTransportCardVisual = TransportCardVisualView{Card: settings.HomeTransportCard, Preview: true}
	data.TransportCardPreviewStylesheetURL = homeTransportCardPreviewStylesheetURL(settings.HomeTransportCard)
	data.EditHomeCardLabels = homeTransportCardLabelFields(settings.HomeTransportCard)
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-site-settings", data); err != nil {
		s.renderError(w, r, err)
	}
}

func submittedHomeCardLabel(r *http.Request, prefix string) domain.HomeTransportCardLabel {
	return domain.HomeTransportCardLabel{
		Enabled: r.Form.Has(prefix + "_enabled"),
		Text:    r.FormValue(prefix + "_text"),
		Color:   r.FormValue(prefix + "_color"),
	}
}

func homeTransportCardLabelFields(card domain.HomeTransportCardSettings) []TransportCardLabelField {
	defaults := service.DefaultHomeTransportCard()
	return []TransportCardLabelField{
		newHomeCardLabelField("brand", "ОТК", 60, card.Brand, defaults.Brand),
		newHomeCardLabelField("title", "Транспортная карта", 80, card.Title, defaults.Title),
		newHomeCardLabelField("number", "Демонстрационный номер карты", 60, card.Number, defaults.Number),
		newHomeCardLabelField("region", "Самарская область", 80, card.Region, defaults.Region),
		newHomeCardLabelField("ticket", "Единый билет", 80, card.Ticket, defaults.Ticket),
	}
}

func newHomeCardLabelField(key, heading string, textLimit int, value, defaultValue domain.HomeTransportCardLabel) TransportCardLabelField {
	prefix := "home_card_" + key
	return TransportCardLabelField{
		Key: key, Heading: heading, TextLimit: textLimit, Value: value, Default: defaultValue,
		EnabledField: prefix + "_enabled", TextField: prefix + "_text", ColorField: prefix + "_color",
	}
}
