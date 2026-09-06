package web

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Server) adminReferences(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	kind := r.PathValue("kind")
	editID := r.URL.Query().Get("edit")

	var city domain.City
	var period domain.TariffPeriod
	var err error
	if editID != "" {
		switch kind {
		case "cities":
			city, err = s.references.AdminCity(r.Context(), actor, editID)
		case "tariff-periods":
			period, err = s.references.AdminTariffPeriod(r.Context(), actor, editID)
		default:
			err = domain.ErrNotFound
		}
	} else {
		city = domain.City{Enabled: true, SortOrder: 100}
		period = domain.TariffPeriod{Enabled: true, SortOrder: 100}
	}
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderReferencePage(w, r, http.StatusOK, kind, city, period, nil)
}

func (s *Server) adminReferenceSave(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	kind := r.PathValue("kind")
	order, orderErr := strconv.Atoi(r.FormValue("sort_order"))
	fields := map[string]string(nil)
	if orderErr != nil {
		fields = map[string]string{"sort_order": "Введите порядок числом"}
	}

	city := domain.City{
		ID: r.FormValue("id"), Name: r.FormValue("name"),
		Enabled: r.FormValue("enabled") == "on", SortOrder: order,
	}
	period := domain.TariffPeriod{
		ID: r.FormValue("id"), Name: r.FormValue("name"),
		Enabled: r.FormValue("enabled") == "on", SortOrder: order,
	}
	if fields == nil {
		var err error
		switch kind {
		case "cities":
			city, err = s.references.SaveCity(r.Context(), actor, city, clientIP(r))
		case "tariff-periods":
			period, err = s.references.SaveTariffPeriod(r.Context(), actor, period, clientIP(r))
		default:
			err = domain.ErrNotFound
		}
		if err == nil {
			http.Redirect(w, r, "/admin/references/"+kind+"?status=saved", http.StatusSeeOther)
			return
		}
		if !errors.Is(err, domain.ErrValidation) {
			s.renderError(w, r, err)
			return
		}
		fields = validationFields(err)
	}
	s.renderReferencePage(w, r, http.StatusUnprocessableEntity, kind, city, period, fields)
}

func (s *Server) adminReferenceDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	kind, id := r.PathValue("kind"), r.PathValue("id")
	var err error
	switch kind {
	case "cities":
		err = s.references.DeleteCity(r.Context(), actor, id, clientIP(r))
	case "tariff-periods":
		err = s.references.DeleteTariffPeriod(r.Context(), actor, id, clientIP(r))
	default:
		err = domain.ErrNotFound
	}
	if err != nil {
		if errors.Is(err, domain.ErrValidation) {
			s.renderReferencePage(
				w, r, http.StatusUnprocessableEntity, kind,
				domain.City{Enabled: true, SortOrder: 100},
				domain.TariffPeriod{Enabled: true, SortOrder: 100},
				validationFields(err),
			)
			return
		}
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/references/"+kind+"?status=deleted", http.StatusSeeOther)
}

func (s *Server) renderReferencePage(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	kind string,
	city domain.City,
	period domain.TariffPeriod,
	fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	data := s.baseData(r, "Справочники — ОТК", "", "admin")
	data.AdminSection, data.ReferenceKind = "references", kind
	data.EditCity, data.EditTariffPeriod = city, period
	data.IsNew = city.ID == "" && period.ID == ""

	var err error
	switch kind {
	case "cities":
		data.Cities, err = s.references.AdminCities(r.Context(), actor)
	case "tariff-periods":
		data.TariffPeriods, err = s.references.AdminTariffPeriods(r.Context(), actor)
	default:
		err = domain.ErrNotFound
	}
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-references", data); err != nil {
		s.renderError(w, r, err)
	}
}
