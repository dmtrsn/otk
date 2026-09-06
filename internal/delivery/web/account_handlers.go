package web

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) accountPage(w http.ResponseWriter, r *http.Request) {
	s.renderAccount(w, r, http.StatusOK, nil, nil)
}

func (s *Server) addCard(w http.ResponseWriter, r *http.Request) {
	user := *userFromContext(r.Context())
	input := service.AddCardInput{
		Number: r.FormValue("number"), Name: r.FormValue("name"),
		City: r.FormValue("city"),
	}
	_, err := s.account.AddCard(r.Context(), user, input, clientIP(r))
	if err != nil {
		form := map[string]string{"number": input.Number, "name": input.Name, "city": input.City}
		s.renderAccount(w, r, http.StatusUnprocessableEntity, form, validationFields(err))
		return
	}
	http.Redirect(w, r, "/account?status=card-added", http.StatusSeeOther)
}

func (s *Server) deleteCard(w http.ResponseWriter, r *http.Request) {
	user := *userFromContext(r.Context())
	if err := s.account.DeleteCard(r.Context(), user, r.PathValue("id"), clientIP(r)); err != nil {
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/account?status=card-deleted", http.StatusSeeOther)
}

func (s *Server) startTopUp(w http.ResponseWriter, r *http.Request) {
	user := *userFromContext(r.Context())
	amount, err := service.PaymentAmount(r.FormValue("amount"))
	if err != nil {
		s.renderAccount(w, r, http.StatusUnprocessableEntity,
			map[string]string{"amount": r.FormValue("amount")},
			map[string]string{"amount": err.Error()})
		return
	}
	payment, err := s.account.StartTopUp(
		r.Context(), user, r.PathValue("id"), amount, clientIP(r),
	)
	if err != nil {
		if errors.Is(err, domain.ErrValidation) {
			s.renderAccount(w, r, http.StatusUnprocessableEntity,
				map[string]string{"amount": r.FormValue("amount")}, validationFields(err))
			return
		}
		s.renderError(w, r, err)
		return
	}
	if !safeRedirect(payment.PaymentURL, s.config.PublicURL) {
		s.renderError(w, r, domain.ErrExternalService)
		return
	}
	http.Redirect(w, r, payment.PaymentURL, http.StatusSeeOther)
}

func (s *Server) paymentReturn(w http.ResponseWriter, r *http.Request) {
	user := *userFromContext(r.Context())
	payment, err := s.account.ConfirmPayment(
		r.Context(), user, r.PathValue("id"), clientIP(r),
	)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	status := "payment-pending"
	if payment.Status == domain.PaymentPaid {
		status = "payment-paid"
	}
	http.Redirect(w, r, "/account?status="+status, http.StatusSeeOther)
}

func (s *Server) renderAccount(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	form, fields map[string]string,
) {
	user := *userFromContext(r.Context())
	overview, err := s.account.Overview(r.Context(), user)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	cities, err := s.references.ActiveCities(r.Context())
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Личный кабинет — ОТК", "Карты, поездки и пополнение баланса.", "account")
	data.Account, data.Cities = overview, cities
	if form != nil {
		data.Form = form
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "account", data); err != nil {
		s.renderError(w, r, err)
	}
}

func safeRedirect(target, publicURL string) bool {
	parsed, err := url.Parse(target)
	if err != nil {
		return false
	}
	if !parsed.IsAbs() {
		return parsed.Host == "" && strings.HasPrefix(parsed.Path, "/") &&
			!strings.HasPrefix(parsed.Path, "//")
	}
	base, err := url.Parse(publicURL)
	if err == nil && parsed.User == nil && parsed.Scheme == base.Scheme && parsed.Host == base.Host {
		return true
	}
	host := strings.ToLower(parsed.Hostname())
	return parsed.User == nil && parsed.Scheme == "https" &&
		(host == "sberbank.ru" || strings.HasSuffix(host, ".sberbank.ru"))
}
