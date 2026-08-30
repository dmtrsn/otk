package web

import (
	"errors"
	"net/http"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/service"
)

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) != nil {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return
	}
	s.renderAuth(w, r, http.StatusOK, "login", nil, nil)
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	input := service.LoginInput{
		Login: r.FormValue("login"), Password: r.FormValue("password"),
		IP: clientIP(r), UserAgent: r.UserAgent(),
	}
	result, err := s.auth.Login(r.Context(), input)
	if err != nil {
		fields := validationFields(err)
		if errors.Is(err, domain.ErrUnauthorized) {
			fields["_form"] = "Неверный логин или пароль"
		}
		s.renderAuth(w, r, http.StatusUnprocessableEntity, "login",
			map[string]string{"login": input.Login}, fields)
		return
	}
	s.setSessionCookie(w, result)
	target := "/account"
	if result.User.Role.CanEdit() {
		target = "/admin"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	if userFromContext(r.Context()) != nil {
		http.Redirect(w, r, "/account", http.StatusSeeOther)
		return
	}
	s.renderAuth(w, r, http.StatusOK, "register", nil, nil)
}

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	input := service.RegisterInput{
		Login: r.FormValue("login"), Email: r.FormValue("email"),
		Password: r.FormValue("password"),
	}
	if r.FormValue("consent") != "yes" {
		s.renderAuth(w, r, http.StatusUnprocessableEntity, "register",
			map[string]string{"login": input.Login, "email": input.Email},
			map[string]string{"consent": "Необходимо согласие на обработку данных"})
		return
	}
	result, err := s.auth.Register(r.Context(), input, clientIP(r), r.UserAgent())
	if err != nil {
		s.renderAuth(w, r, http.StatusUnprocessableEntity, "register",
			map[string]string{"login": input.Login, "email": input.Email},
			validationFields(err))
		return
	}
	s.setSessionCookie(w, result)
	http.Redirect(w, r, "/account?status=registered", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	cookie, _ := r.Cookie(s.config.CookieName)
	token := ""
	if cookie != nil {
		token = cookie.Value
	}
	if err := s.auth.Logout(r.Context(), token, user.ID, clientIP(r)); err != nil {
		s.renderError(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.config.CookieName, Value: "", Path: "/", HttpOnly: true,
		Secure: s.config.CookieSecure, SameSite: http.SameSiteLaxMode,
		MaxAge: -1, Expires: time.Unix(1, 0),
	})
	http.Redirect(w, r, "/?status=logged-out", http.StatusSeeOther)
}

func (s *Server) renderAuth(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	mode string,
	form, fields map[string]string,
) {
	title := "Вход в личный кабинет"
	description := "Войдите, чтобы управлять транспортными картами."
	if mode == "register" {
		title = "Регистрация"
		description = "Создайте учётную запись для доступа к личному кабинету."
	}
	data := s.baseData(r, title+" — ОТК", description, "")
	data.AuthMode = mode
	if form != nil {
		data.Form = form
	}
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "auth", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) setSessionCookie(w http.ResponseWriter, result service.SessionResult) {
	maxAge := int(time.Until(result.ExpiresAt).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{
		Name: s.config.CookieName, Value: result.Token, Path: "/",
		HttpOnly: true, Secure: s.config.CookieSecure,
		SameSite: http.SameSiteLaxMode, Expires: result.ExpiresAt, MaxAge: maxAge,
	})
}
