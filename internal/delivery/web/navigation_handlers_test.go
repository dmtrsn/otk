package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sotk/site/internal/core/domain"
)

func TestAdminNavigationRendersNestedItemsAndOrderingControls(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	items := []domain.NavigationItem{
		{ID: "root-b", Label: "Новости", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/news", SortOrder: 20, Enabled: false},
		{ID: "child", Label: "Банковские карты", TargetType: domain.NavigationTargetPage, PageSlug: "bank-cards", PagePublished: true, ParentID: "root-a", SortOrder: 10, Enabled: true},
		{ID: "root-a", Label: "Пассажирам", TargetType: domain.NavigationTargetNone, SortOrder: 10, Enabled: true},
	}
	admin := domain.User{Login: "admin", Role: domain.RoleAdmin}
	data := ViewData{
		Title: "Навигация", User: &admin, AdminSection: "navigation", CSRF: "csrf-token",
		NavigationItems: buildAdminNavigation(items, "csrf-token"),
		Branding:        domain.SiteBranding{LogoURL: "/static/img/logo.svg", ShortName: "ОТК", FullName: "ОТК"},
	}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "admin-navigation", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		"<h2>Навигация</h2>", "Пассажирам", "↳ Банковские карты", "Группа без ссылки",
		"/bank-cards", "Показывается", "Скрыт", "/admin/navigation/child/move",
		`name="_csrf" value="csrf-token"`, "/admin/navigation/new",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("navigation page does not contain %q", expected)
		}
	}
	tableStart := strings.Index(body, `<table class="navigation-table">`)
	tableEnd := strings.Index(body[tableStart:], "</table>")
	table := body[tableStart : tableStart+tableEnd]
	if strings.Index(table, "Пассажирам") > strings.Index(table, "Новости") {
		t.Error("top-level items were not rendered in configured order")
	}
}

func TestAdminNavigationFormUsesSeparateRussianDestinationControls(t *testing.T) {
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	admin := domain.User{Login: "admin", Role: domain.RoleAdmin}
	data := ViewData{
		Title: "Новый пункт", User: &admin, AdminSection: "navigation", CSRF: "csrf-token", IsNew: true,
		EditNavigation:    domain.NavigationItem{TargetType: domain.NavigationTargetPage, Enabled: true},
		NavigationPages:   []domain.Page{{ID: "page-1", Slug: "bank-cards", Title: "Банковские карты", Published: true}},
		NavigationParents: []domain.NavigationItem{{ID: "parent-1", Label: "Пассажирам"}},
		Branding:          domain.SiteBranding{LogoURL: "/static/img/logo.svg", ShortName: "ОТК", FullName: "ОТК"},
	}
	response := httptest.NewRecorder()
	if err := renderer.Render(response, http.StatusOK, "admin-navigation-form", data); err != nil {
		t.Fatal(err)
	}
	body := response.Body.String()
	for _, expected := range []string{
		"Страница сайта", "Своя ссылка", "Без ссылки", `name="page_id"`, `name="custom_url"`,
		`name="parent_id"`, "Банковские карты — /bank-cards", "Пассажирам",
		"Название не меняет заголовок связанной страницы", "data-navigation-target",
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("navigation form does not contain %q", expected)
		}
	}
}

func TestBuildAdminNavigationOrdersEachSiblingGroupIndependently(t *testing.T) {
	view := buildAdminNavigation([]domain.NavigationItem{
		{ID: "root-b", ParentID: "", SortOrder: 20},
		{ID: "child-b", ParentID: "root-a", SortOrder: 20},
		{ID: "root-a", ParentID: "", SortOrder: 10},
		{ID: "child-a", ParentID: "root-a", SortOrder: 10},
	}, "csrf")
	if len(view) != 2 || view[0].Item.ID != "root-a" || view[1].Item.ID != "root-b" {
		t.Fatalf("root order = %#v", view)
	}
	if len(view[0].Children) != 2 || view[0].Children[0].Item.ID != "child-a" ||
		view[0].Children[1].Item.ID != "child-b" {
		t.Fatalf("child order = %#v", view[0].Children)
	}
	if view[0].CanMoveUp || !view[0].CanMoveDown || view[0].Children[0].CanMoveUp ||
		!view[0].Children[0].CanMoveDown {
		t.Fatalf("move boundaries are wrong: %#v", view)
	}
}
