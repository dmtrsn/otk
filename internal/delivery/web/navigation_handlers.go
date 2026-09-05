package web

import (
	"errors"
	"net/http"
	"sort"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Server) adminNavigationList(w http.ResponseWriter, r *http.Request) {
	s.renderAdminNavigationList(w, r, http.StatusOK, nil)
}

func (s *Server) adminNavigationNew(w http.ResponseWriter, r *http.Request) {
	s.renderAdminNavigationForm(w, r, http.StatusOK, domain.NavigationItem{
		TargetType: domain.NavigationTargetPage,
		Enabled:    true,
	}, nil)
}

func (s *Server) adminNavigationEdit(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	item, err := s.navigation.AdminItem(r.Context(), actor, r.PathValue("id"))
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	s.renderAdminNavigationForm(w, r, http.StatusOK, item, nil)
}

func (s *Server) adminNavigationSave(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	item := domain.NavigationItem{
		ID:         r.FormValue("id"),
		Label:      r.FormValue("label"),
		TargetType: domain.NavigationTargetType(r.FormValue("target_type")),
		PageID:     r.FormValue("page_id"),
		CustomURL:  r.FormValue("custom_url"),
		ParentID:   r.FormValue("parent_id"),
		Enabled:    r.FormValue("enabled") == "on",
		OpenNewTab: r.FormValue("open_new_tab") == "on",
	}
	submitted, err := s.navigation.Save(r.Context(), actor, item, clientIP(r))
	if err != nil {
		s.renderAdminNavigationForm(w, r, http.StatusUnprocessableEntity, submitted, validationFields(err))
		return
	}
	http.Redirect(w, r, "/admin/navigation?status=navigation-saved", http.StatusSeeOther)
}

func (s *Server) adminNavigationDelete(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if err := s.navigation.Delete(r.Context(), actor, r.PathValue("id"), clientIP(r)); err != nil {
		if errors.Is(err, domain.ErrValidation) {
			s.renderAdminNavigationList(w, r, http.StatusUnprocessableEntity, validationFields(err))
			return
		}
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/navigation?status=navigation-deleted", http.StatusSeeOther)
}

func (s *Server) adminNavigationMove(w http.ResponseWriter, r *http.Request) {
	actor := *userFromContext(r.Context())
	if err := s.navigation.Move(
		r.Context(), actor, r.PathValue("id"), r.FormValue("direction"), clientIP(r),
	); err != nil {
		if errors.Is(err, domain.ErrValidation) {
			s.renderAdminNavigationList(w, r, http.StatusUnprocessableEntity, validationFields(err))
			return
		}
		s.renderError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/navigation?status=navigation-moved", http.StatusSeeOther)
}

func (s *Server) renderAdminNavigationList(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	items, err := s.navigation.AdminItems(r.Context(), actor)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	data := s.baseData(r, "Навигация — ОТК", "Управление ссылками в шапке сайта.", "admin")
	data.AdminSection = "navigation"
	data.NavigationItems = buildAdminNavigation(items, data.CSRF)
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-navigation", data); err != nil {
		s.renderError(w, r, err)
	}
}

func (s *Server) renderAdminNavigationForm(
	w http.ResponseWriter,
	r *http.Request,
	status int,
	item domain.NavigationItem,
	fields map[string]string,
) {
	actor := *userFromContext(r.Context())
	items, err := s.navigation.AdminItems(r.Context(), actor)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	pages, err := s.navigation.AdminPages(r.Context(), actor)
	if err != nil {
		s.renderError(w, r, err)
		return
	}
	sort.SliceStable(pages, func(i, j int) bool { return pages[i].Title < pages[j].Title })

	parents := make([]domain.NavigationItem, 0)
	hasChildren := false
	for _, candidate := range items {
		if candidate.ParentID == item.ID && item.ID != "" {
			hasChildren = true
		}
		if candidate.ParentID == "" && candidate.ID != item.ID {
			parents = append(parents, candidate)
		}
	}
	title := "Редактирование пункта навигации"
	if item.ID == "" {
		title = "Новый пункт навигации"
	}
	data := s.baseData(r, title+" — ОТК", "", "admin")
	data.AdminSection = "navigation"
	data.EditNavigation = item
	data.NavigationParents = parents
	data.NavigationPages = pages
	data.NavigationHasChildren = hasChildren
	data.IsNew = item.ID == ""
	if fields != nil {
		data.Errors = fields
	}
	if err := s.render.Render(w, status, "admin-navigation-form", data); err != nil {
		s.renderError(w, r, err)
	}
}

func buildAdminNavigation(items []domain.NavigationItem, csrf string) []NavigationAdminItem {
	roots := make([]domain.NavigationItem, 0)
	children := make(map[string][]domain.NavigationItem)
	for _, item := range items {
		if item.ParentID == "" {
			roots = append(roots, item)
		} else {
			children[item.ParentID] = append(children[item.ParentID], item)
		}
	}
	sortNavigationAdminItems(roots)
	result := make([]NavigationAdminItem, 0, len(roots))
	for rootIndex, root := range roots {
		rootView := NavigationAdminItem{
			Item: root, CanMoveUp: rootIndex > 0, CanMoveDown: rootIndex < len(roots)-1, CSRF: csrf,
		}
		nested := children[root.ID]
		sortNavigationAdminItems(nested)
		for childIndex, child := range nested {
			rootView.Children = append(rootView.Children, NavigationAdminItem{
				Item: child, CanMoveUp: childIndex > 0, CanMoveDown: childIndex < len(nested)-1,
				Child: true, CSRF: csrf,
			})
		}
		result = append(result, rootView)
	}
	return result
}

func sortNavigationAdminItems(items []domain.NavigationItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SortOrder == items[j].SortOrder {
			return items[i].ID < items[j].ID
		}
		return items[i].SortOrder < items[j].SortOrder
	})
}
