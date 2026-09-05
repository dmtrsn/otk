package web

import (
	"net/http"
	"strconv"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) adminCatalogNew(w http.ResponseWriter, r *http.Request) {
	mode := r.PathValue("kind")
	data := s.catalogData(mode)
	if data == nil {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	data.IsNew = true
	s.renderCatalogForm(w, r, http.StatusOK, *data, nil)
}

func (s *Server) adminCatalogEdit(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	mode, id := r.PathValue("kind"), r.PathValue("id")
	data := s.catalogData(mode)
	if data == nil {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	var err error
	switch mode {
	case "faqs":
		data.EditFAQ, err = s.catalog.FAQ(r.Context(), actor, id)
	case "documents":
		data.EditDocument, err = s.catalog.Document(r.Context(), actor, id)
	case "offices":
		data.EditOffice, err = s.catalog.Office(r.Context(), actor, id)
		if err == nil {
			data.OfficeLatitude = strconv.FormatFloat(data.EditOffice.Latitude, 'f', -1, 64)
			data.OfficeLongitude = strconv.FormatFloat(data.EditOffice.Longitude, 'f', -1, 64)
		}
	case "cards":
		data.EditProduct, err = s.catalog.CardProduct(r.Context(), actor, id)
	case "tariffs":
		data.EditTariff, err = s.catalog.Tariff(r.Context(), actor, id)
	}
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderCatalogForm(w, r, http.StatusOK, *data, nil)
}

func (s *Server) adminCatalogSave(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	mode := r.PathValue("kind")
	data := s.catalogData(mode)
	if data == nil {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	id := r.FormValue("id")
	data.IsNew = id == ""
	order, _ := strconv.Atoi(r.FormValue("sort_order"))
	published := r.FormValue("published") == "on"
	var err error
	switch mode {
	case "faqs":
		data.EditFAQ = domain.FAQ{
			ID: id, Question: r.FormValue("question"), Answer: r.FormValue("answer"),
			SortOrder: order, Published: published,
		}
		_, err = s.catalog.SaveFAQ(r.Context(), actor, data.EditFAQ, clientIP(r))
	case "documents":
		size, _ := strconv.ParseInt(r.FormValue("file_size"), 10, 64)
		data.EditDocument = domain.Document{
			ID: id, Title: r.FormValue("title"), Description: r.FormValue("description"),
			FileURL: r.FormValue("file_url"), FileType: r.FormValue("file_type"),
			FileSize: size, SortOrder: order, Published: published, UpdatedAt: time.Now(),
		}
		_, err = s.catalog.SaveDocument(r.Context(), actor, data.EditDocument, clientIP(r))
	case "offices":
		data.OfficeLatitude = r.FormValue("latitude")
		data.OfficeLongitude = r.FormValue("longitude")
		latitude, latErr := strconv.ParseFloat(data.OfficeLatitude, 64)
		longitude, lonErr := strconv.ParseFloat(data.OfficeLongitude, 64)
		data.EditOffice = domain.Office{
			ID: id, City: r.FormValue("city"), Name: r.FormValue("name"),
			Address: r.FormValue("address"), Phone: r.FormValue("phone"),
			Email: r.FormValue("email"), WorkingTime: r.FormValue("working_time"),
			Latitude: latitude, Longitude: longitude, SortOrder: order,
		}
		if latErr != nil || lonErr != nil {
			fields := map[string]string{}
			if latErr != nil {
				fields["latitude"] = "Введите координату числом"
			}
			if lonErr != nil {
				fields["longitude"] = "Введите координату числом"
			}
			s.renderCatalogForm(w, r, http.StatusUnprocessableEntity, *data, fields)
			return
		}
		_, err = s.catalog.SaveOffice(r.Context(), actor, data.EditOffice, clientIP(r))
	case "cards":
		data.EditProduct = domain.CardProduct{
			ID: id, City: r.FormValue("city"), Slug: r.FormValue("slug"),
			Name: r.FormValue("name"), Audience: r.FormValue("audience"),
			Description: r.FormValue("description"), Accent: r.FormValue("accent"),
			ImageURL:  r.FormValue("image_url"),
			SortOrder: order, Published: published,
		}
		_, err = s.catalog.SaveCardProduct(r.Context(), actor, data.EditProduct, clientIP(r))
	case "tariffs":
		price, priceErr := service.PaymentAmount(r.FormValue("price"))
		data.EditTariff = domain.Tariff{
			ID: id, City: r.FormValue("city"), Name: r.FormValue("name"),
			Description: r.FormValue("description"), PriceKopeks: price,
			Period: r.FormValue("period"), SortOrder: order, Published: published,
		}
		if priceErr != nil {
			s.renderCatalogForm(w, r, http.StatusUnprocessableEntity, *data,
				map[string]string{"price": "Введите стоимость в рублях"})
			return
		}
		_, err = s.catalog.SaveTariff(r.Context(), actor, data.EditTariff, clientIP(r))
	}
	if err != nil {
		s.renderCatalogForm(w, r, http.StatusUnprocessableEntity, *data, validationFields(err))
		return
	}
	http.Redirect(w, r, "/admin/catalog/"+mode+"?status=saved", http.StatusSeeOther)
}

func (s *Server) adminCatalogDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	mode, id := r.PathValue("kind"), r.PathValue("id")
	var err error
	switch mode {
	case "faqs":
		err = s.catalog.DeleteFAQ(r.Context(), actor, id, clientIP(r))
	case "documents":
		err = s.catalog.DeleteDocument(r.Context(), actor, id, clientIP(r))
	case "offices":
		err = s.catalog.DeleteOffice(r.Context(), actor, id, clientIP(r))
	case "cards":
		err = s.catalog.DeleteCardProduct(r.Context(), actor, id, clientIP(r))
	case "tariffs":
		err = s.catalog.DeleteTariff(r.Context(), actor, id, clientIP(r))
	default:
		err = domain.ErrNotFound
	}
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/catalog/"+mode+"?status=deleted", http.StatusSeeOther)
}

func (s *Server) catalogData(mode string) *ViewData {
	data := &ViewData{CatalogMode: mode}
	switch mode {
	case "faqs":
		data.EditFAQ = domain.FAQ{Published: true, SortOrder: 100}
	case "documents":
		data.EditDocument = domain.Document{Published: true, SortOrder: 100}
	case "offices":
		data.EditOffice = domain.Office{City: "Самара", SortOrder: 100}
	case "cards":
		data.EditProduct = domain.CardProduct{
			City: "Самара", Accent: "blue", Published: true, SortOrder: 100,
		}
	case "tariffs":
		data.EditTariff = domain.Tariff{City: "Самара", Published: true, SortOrder: 100}
	default:
		return nil
	}
	return data
}

func (s *Server) renderCatalogForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	catalog ViewData,
	fields map[string]string,
) {
	title := catalogTitle(catalog.CatalogMode)
	data := s.baseData(r, title+" — ОТК", "", "admin")
	data.CatalogMode, data.IsNew = catalog.CatalogMode, catalog.IsNew
	data.AdminSection = catalog.CatalogMode
	data.EditFAQ, data.EditDocument, data.EditOffice = catalog.EditFAQ, catalog.EditDocument, catalog.EditOffice
	data.OfficeLatitude, data.OfficeLongitude = catalog.OfficeLatitude, catalog.OfficeLongitude
	data.EditProduct, data.EditTariff = catalog.EditProduct, catalog.EditTariff
	data.Cities = cities
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-catalog-form", data); err != nil {
		s.renderError(w, r, err)
	}
}

func catalogTitle(mode string) string {
	switch mode {
	case "faqs":
		return "Частый вопрос"
	case "documents":
		return "Документ"
	case "offices":
		return "Офис обслуживания"
	case "cards":
		return "Вид транспортной карты"
	case "tariffs":
		return "Тариф"
	default:
		return "Материал"
	}
}
