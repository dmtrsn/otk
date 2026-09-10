package web

import (
	"context"
	"net/http"

	"github.com/sotk/site/internal/core/domain"
)

// adminPagePreview renders the saved Page through the same public template and
// supporting data that its canonical route uses. It is deliberately an
// authenticated admin route so an unpublished Page never becomes available at
// a public, guessable URL.
func (s *Server) adminPagePreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := r.PathValue("id")
	if !validPreviewTargetID(id) {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	actor := *userFromContext(r.Context())
	page, err := s.content.PreviewPage(r.Context(), actor, id)
	if err != nil {
		s.renderError(w, r, err)
		return
	}

	if page.Slug == "news" {
		s.renderPreviewUnavailable(w, r,
			"Запись «Новости» используется для навигации. Публичная лента не выводит её содержимое, поэтому предпросмотр для этой записи недоступен.")
		return
	}
	r = previewRequest(r, pagePath(page.Slug))

	switch page.Slug {
	case "home":
		content, err := s.content.HomeWithPage(r.Context(), page)
		if err != nil {
			s.renderError(w, r, err)
			return
		}
		s.renderHome(w, r, content)
	case "cards":
		s.renderCards(w, r, page)
	case "tariffs":
		s.renderTariffs(w, r, page)
	case "faq":
		s.renderFAQ(w, r, page)
	case "documents":
		s.renderDocuments(w, r, page)
	case "contacts":
		s.renderContactsWithPage(w, r, http.StatusOK, nil, nil, page)
	case "fiscalization":
		s.renderFiscalWithPage(w, r, http.StatusOK, nil, nil, nil, page)
	default:
		s.renderStaticPage(w, r, page)
	}
}

// adminNewsPreview has the same saved-content semantics as Page preview. The
// canonical public route still excludes unpublished NewsItem records.
func (s *Server) adminNewsPreview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	id := r.PathValue("id")
	if !validPreviewTargetID(id) {
		s.renderError(w, r, domain.ErrNotFound)
		return
	}
	actor := *userFromContext(r.Context())
	item, err := s.content.PreviewNewsItem(r.Context(), actor, id)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	r = previewRequest(r, "/news/"+item.Slug)
	s.renderNewsDetail(w, r, item)
}

// PostgreSQL content identifiers are UUIDs. Rejecting malformed path values at
// the HTTP boundary keeps a bad Preview URL on the normal 404 path instead of
// allowing the database UUID cast to turn it into an internal error.
func validPreviewTargetID(value string) bool {
	if len(value) != 36 {
		return false
	}
	for index, character := range value {
		if index == 8 || index == 13 || index == 18 || index == 23 {
			if character != '-' {
				return false
			}
			continue
		}
		if !((character >= '0' && character <= '9') ||
			(character >= 'a' && character <= 'f') ||
			(character >= 'A' && character <= 'F')) {
			return false
		}
	}
	return true
}

func previewRequest(r *http.Request, canonicalPath string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), previewCanonicalKey, canonicalPath))
}

func (s *Server) renderPreviewUnavailable(w http.ResponseWriter, r *http.Request, message string) {
	data := s.baseData(r, "Предпросмотр недоступен", message, "admin")
	data.Status, data.Message = http.StatusUnprocessableEntity, message
	if err := s.render.Render(w, http.StatusUnprocessableEntity, "error", data); err != nil {
		s.renderError(w, r, err)
	}
}
