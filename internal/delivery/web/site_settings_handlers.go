package web

import (
	"errors"
	"net/http"

	"github.com/sotk/site/internal/core/domain"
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
	data := s.baseData(r, "Настройки сайта — ОТК", "Глобальные настройки и фирменный стиль сайта.", "admin")
	data.AdminSection = "site-settings"
	data.EditSiteSettings = settings
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-site-settings", data); err != nil {
		s.renderError(w, r, err)
	}
}
