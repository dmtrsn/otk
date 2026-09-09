package web

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	content, err := s.content.Home(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderHome(w, r, content)
}

func (s *Server) renderHome(w http.ResponseWriter, r *http.Request, content domain.HomeContent) {
	data := s.baseData(r, content.Page.MetaTitle, content.Page.MetaDesc, "home")
	data.Home = content
	if err := s.render.Render(w, http.StatusOK, "home", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) staticPage(w http.ResponseWriter, r *http.Request) {
	slug := r.PathValue("slug")
	page, err := s.content.Page(r.Context(), slug, false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderStaticPage(w, r, page)
}

func (s *Server) renderStaticPage(w http.ResponseWriter, r *http.Request, page domain.Page) {
	data := s.baseData(r, firstNonEmpty(page.MetaTitle, page.Title+" — ОТК"), page.MetaDesc, page.Slug)
	data.Page = page
	if err := s.render.Render(w, http.StatusOK, "content", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) newsList(w http.ResponseWriter, r *http.Request) {
	pageNumber, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if pageNumber < 1 {
		pageNumber = 1
	}
	category := strings.TrimSpace(r.URL.Query().Get("category"))
	result, err := s.content.NewsPage(r.Context(), pageNumber, category)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	categories, err := s.content.NewsCategories(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Новости — ОТК", "Новости транспортной системы и компании ОТК.", "news")
	data.NewsPage, data.Categories = result, categories
	if err := s.render.Render(w, http.StatusOK, "news-list", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) newsDetail(w http.ResponseWriter, r *http.Request) {
	item, err := s.content.NewsItem(r.Context(), r.PathValue("slug"), false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderNewsDetail(w, r, item)
}

func (s *Server) renderNewsDetail(w http.ResponseWriter, r *http.Request, item domain.NewsItem) {
	data := s.baseData(r, item.Title+" — ОТК", item.Excerpt, "news")
	data.NewsItem = item
	if err := s.render.Render(w, http.StatusOK, "news-detail", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) cards(w http.ResponseWriter, r *http.Request) {
	page, err := s.content.Page(r.Context(), "cards", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderCards(w, r, page)
}

func (s *Server) renderCards(w http.ResponseWriter, r *http.Request, page domain.Page) {
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	cities, err := s.references.ActiveCities(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	products, err := s.content.CardProducts(r.Context(), city)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Виды транспортных карт — ОТК", page.Lead, "cards")
	data.Page, data.Products, data.Cities = page, products, cities
	data.Form["city"] = city
	if err := s.render.Render(w, http.StatusOK, "cards", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) tariffs(w http.ResponseWriter, r *http.Request) {
	page, err := s.content.Page(r.Context(), "tariffs", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderTariffs(w, r, page)
}

func (s *Server) renderTariffs(w http.ResponseWriter, r *http.Request, page domain.Page) {
	city := strings.TrimSpace(r.URL.Query().Get("city"))
	cities, err := s.references.ActiveCities(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	if city == "" && len(cities) > 0 {
		city = cities[0].Name
	}
	tariffs, err := s.content.Tariffs(r.Context(), city)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Тарифы — ОТК", page.Lead, "tariffs")
	data.Page, data.Tariffs, data.Cities = page, tariffs, cities
	data.Form["city"] = city
	if err := s.render.Render(w, http.StatusOK, "tariffs", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) faq(w http.ResponseWriter, r *http.Request) {
	page, err := s.content.Page(r.Context(), "faq", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderFAQ(w, r, page)
}

func (s *Server) renderFAQ(w http.ResponseWriter, r *http.Request, page domain.Page) {
	items, err := s.content.FAQs(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Частые вопросы — ОТК", page.Lead, "faq")
	data.Page, data.FAQs = page, items
	if err := s.render.Render(w, http.StatusOK, "faq", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) documents(w http.ResponseWriter, r *http.Request) {
	page, err := s.content.Page(r.Context(), "documents", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderDocuments(w, r, page)
}

func (s *Server) renderDocuments(w http.ResponseWriter, r *http.Request, page domain.Page) {
	items, err := s.content.Documents(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Документы — ОТК", page.Lead, "documents")
	data.Page, data.Documents = page, items
	if err := s.render.Render(w, http.StatusOK, "documents", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) contacts(w http.ResponseWriter, r *http.Request) {
	s.renderContacts(w, r, http.StatusOK, nil, nil)
}

func (s *Server) sendFeedback(w http.ResponseWriter, r *http.Request) {
	input := service.FeedbackInput{
		Name: r.FormValue("name"), Email: r.FormValue("email"),
		Phone: r.FormValue("phone"), Topic: r.FormValue("topic"),
		Message: r.FormValue("message"),
	}
	if r.FormValue("consent") != "yes" {
		s.renderContacts(w, r, http.StatusUnprocessableEntity, inputMap(input),
			map[string]string{"consent": "Необходимо согласие на обработку данных"})
		return
	}
	_, err := s.support.SendFeedback(r.Context(), input, clientIP(r))
	if err != nil {
		s.renderContacts(w, r, http.StatusUnprocessableEntity, inputMap(input), validationFields(err))
		return
	}
	http.Redirect(w, r, "/contacts?status=feedback-sent", http.StatusSeeOther)
}

func (s *Server) renderContacts(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form map[string]string,
	fields map[string]string,
) {
	page, err := s.content.Page(r.Context(), "contacts", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderContactsWithPage(w, r, status, form, fields, page)
}

func (s *Server) renderContactsWithPage(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form map[string]string,
	fields map[string]string,
	page domain.Page,
) {
	offices, err := s.content.Offices(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Контакты — ОТК", page.Lead, "contacts")
	data.Page = page
	data.Offices, data.SelectedOffice, data.HasSelectedOffice = officeViews(
		offices, r.URL.Query().Get("office"),
	)
	if form != nil {
		data.Form = form
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "contacts", data); err != nil {
		s.renderError(w, r, err)
	}
}

func officeViews(offices []domain.Office, selectedID string) ([]OfficeView, OfficeView, bool) {
	views := make([]OfficeView, 0, len(offices))
	selectedIndex := -1
	for _, office := range offices {
		view := OfficeView{Office: office}
		if dial, ok := service.PhoneDial(office.Phone); ok {
			view.PhoneDial = dial
		}
		if validOfficeCoordinates(office) {
			point := fmt.Sprintf("%.6f,%.6f", office.Longitude, office.Latitude)
			view.Coordinate = fmt.Sprintf("%.6f, %.6f", office.Latitude, office.Longitude)
			view.SelectURL = "/contacts?" + url.Values{"office": {office.ID}}.Encode() + "#offices-map"
			parameters := url.Values{
				"ll":               {point},
				"mode":             {"whatshere"},
				"whatshere[point]": {point},
				"whatshere[zoom]":  {"16"},
				"z":                {"16"},
			}
			view.MapURL = "https://yandex.ru/maps/?" + parameters.Encode()
			view.EmbedURL = "https://yandex.ru/map-widget/v1/?" + parameters.Encode()
			if selectedIndex < 0 || office.ID == selectedID {
				selectedIndex = len(views)
			}
		}
		views = append(views, view)
	}
	if selectedIndex < 0 {
		return views, OfficeView{}, false
	}
	views[selectedIndex].Selected = true
	return views, views[selectedIndex], true
}

func validOfficeCoordinates(office domain.Office) bool {
	return !math.IsNaN(office.Latitude) && !math.IsInf(office.Latitude, 0) &&
		!math.IsNaN(office.Longitude) && !math.IsInf(office.Longitude, 0) &&
		office.Latitude >= -90 && office.Latitude <= 90 &&
		office.Longitude >= -180 && office.Longitude <= 180 &&
		(office.Latitude != 0 || office.Longitude != 0)
}

func (s *Server) fiscalization(w http.ResponseWriter, r *http.Request) {
	s.renderFiscal(w, r, http.StatusOK, nil, nil, nil)
}

func (s *Server) findReceipt(w http.ResponseWriter, r *http.Request) {
	ticket := r.FormValue("ticket_number")
	paymentID := r.FormValue("payment_id")
	receipt, err := s.support.FindReceipt(r.Context(), ticket, paymentID)
	form := map[string]string{"ticket_number": ticket, "payment_id": paymentID}
	if err != nil {
		fields := validationFields(err)
		if errors.Is(err, domain.ErrNotFound) {
			fields["ticket_number"] = "Чек не найден. Проверьте идентификатор."
		}
		s.renderFiscal(w, r, http.StatusUnprocessableEntity, form, fields, nil)
		return
	}
	s.renderFiscal(w, r, http.StatusOK, form, nil, &receipt)
}

func (s *Server) renderFiscal(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form, fields map[string]string,
	receipt *domain.Receipt,
) {
	page, err := s.content.Page(r.Context(), "fiscalization", false)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderFiscalWithPage(w, r, status, form, fields, receipt, page)
}

func (s *Server) renderFiscalWithPage(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form, fields map[string]string,
	receipt *domain.Receipt,
	page domain.Page,
) {
	data := s.baseData(r, "Получить чек — ОТК", page.Lead, "fiscalization")
	data.Page, data.Receipt = page, receipt
	if form != nil {
		data.Form = form
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "fiscal", data); err != nil {
		s.renderError(w, r, err)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func validationFields(err error) map[string]string {
	result := map[string]string{}
	var validation domain.ValidationErrors
	if errors.As(err, &validation) {
		return validation.ByField()
	}
	result["_form"] = "Не удалось выполнить запрос. Проверьте данные."
	return result
}

func inputMap(input service.FeedbackInput) map[string]string {
	return map[string]string{
		"name": input.Name, "email": input.Email, "phone": input.Phone,
		"topic": input.Topic, "message": input.Message,
	}
}
