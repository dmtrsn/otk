package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

func TestPageCanExistWithoutNavigationItem(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{}}
	navigation := &navigationRepositoryFake{}
	content := NewContent(pages, navigation, navigationAuditFake{}, navigationHTMLFake{}, navigationClockFake{})

	saved, err := content.SavePage(context.Background(), navigationAdmin(), domain.Page{
		Slug: "standalone", Title: "Самостоятельная страница", Published: true,
	}, "192.0.2.1")
	if err != nil {
		t.Fatalf("SavePage() error = %v", err)
	}
	if saved.ID == "" || len(navigation.items) != 0 || navigation.saveCalls != 0 {
		t.Fatalf("page save unexpectedly changed navigation: page=%#v navigation=%#v", saved, navigation.items)
	}
	if saved.InMenu || saved.ParentSlug != "" || saved.MenuOrder != 0 {
		t.Fatalf("new page received legacy menu state: %#v", saved)
	}
}

func TestNavigationRequiresAdministrator(t *testing.T) {
	repository := &navigationRepositoryFake{items: []domain.NavigationItem{{
		ID: "item", Label: "Пункт", TargetType: domain.NavigationTargetNone,
	}}}
	navigation := NewNavigation(repository, &navigationContentFake{}, nil, nil)
	editor := domain.User{ID: "editor", Role: domain.RoleEditor}

	if _, err := navigation.AdminItems(context.Background(), editor); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("AdminItems() error = %v, want forbidden", err)
	}
	if _, err := navigation.Save(context.Background(), editor, repository.items[0], ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Save() error = %v, want forbidden", err)
	}
	if err := navigation.Delete(context.Background(), editor, "item", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Delete() error = %v, want forbidden", err)
	}
	if err := navigation.Move(context.Background(), editor, "item", "up", ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Move() error = %v, want forbidden", err)
	}
	if repository.saveCalls != 0 || repository.deleteCalls != 0 || len(repository.reorderedIDs) != 0 {
		t.Fatal("forbidden navigation operation reached persistence")
	}
}

func TestPublicNavigationFiltersUnavailableItems(t *testing.T) {
	repository := &navigationRepositoryFake{items: []domain.NavigationItem{
		{ID: "root-first", Label: "Сначала", TargetType: domain.NavigationTargetNone, SortOrder: 10, Enabled: true},
		{ID: "root-later", Label: "Позже", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/later", SortOrder: 20, Enabled: true},
		{ID: "disabled", Label: "Скрыт", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/disabled", SortOrder: 5, Enabled: false},
		{ID: "draft", Label: "Черновик", TargetType: domain.NavigationTargetPage, PageSlug: "draft", PagePublished: false, SortOrder: 5, Enabled: true},
		{ID: "unsafe", Label: "Опасный", TargetType: domain.NavigationTargetCustomURL, CustomURL: "javascript:alert(1)", SortOrder: 5, Enabled: true},
		{ID: "child-first", Label: "Ребёнок 1", TargetType: domain.NavigationTargetPage, PageSlug: "child", PagePublished: true, ParentID: "root-first", SortOrder: 10, Enabled: true},
		{ID: "child-later", Label: "Ребёнок 2", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/child-2", ParentID: "root-first", SortOrder: 20, Enabled: true},
	}}

	items, err := NewNavigation(repository, nil, nil, nil).PublicItems(context.Background())
	if err != nil {
		t.Fatalf("PublicItems() error = %v", err)
	}
	got := make([]string, len(items))
	for index := range items {
		got[index] = items[index].ID
	}
	want := []string{"root-first", "root-later", "child-first", "child-later"}
	if len(got) != len(want) {
		t.Fatalf("public item IDs = %#v, want %#v", got, want)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("public item IDs = %#v, want %#v", got, want)
		}
	}
}

func TestPageContentEditPreservesLegacyNavigationFields(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{
		"page-1": {
			ID: "page-1", Slug: "page", Title: "Старый заголовок",
			ParentSlug: "legacy-parent", InMenu: true, MenuOrder: 42,
		},
	}}
	content := NewContent(pages, &navigationRepositoryFake{}, navigationAuditFake{}, navigationHTMLFake{}, navigationClockFake{})
	saved, err := content.SavePage(context.Background(), navigationAdmin(), domain.Page{
		ID: "page-1", Slug: "page", Title: "Новый заголовок", Published: true,
	}, "")
	if err != nil {
		t.Fatalf("SavePage() error = %v", err)
	}
	if saved.ParentSlug != "legacy-parent" || !saved.InMenu || saved.MenuOrder != 42 {
		t.Fatalf("legacy navigation fields changed during Page edit: %#v", saved)
	}
}

func TestNavigationPageTargetAndLabelAreIndependent(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{
		"page-1": {ID: "page-1", Slug: "bank-cards", Title: "Банковские карты", Published: true},
	}}
	repository := &navigationRepositoryFake{}
	navigation := NewNavigation(repository, pages, nil, nil)

	saved, err := navigation.Save(context.Background(), navigationAdmin(), domain.NavigationItem{
		Label: "Оплата банковской картой", TargetType: domain.NavigationTargetPage,
		PageID: "page-1", CustomURL: "https://must-be-cleared.example", Enabled: true,
	}, "")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if saved.Label != "Оплата банковской картой" || saved.PageID != "page-1" || saved.CustomURL != "" {
		t.Fatalf("saved item = %#v", saved)
	}
	if pages.pages["page-1"].Title != "Банковские карты" || pages.saveCalls != 0 {
		t.Fatalf("navigation changed Page content: %#v", pages.pages["page-1"])
	}
}

func TestPageMayBeReferencedByMultipleNavigationItems(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{
		"page-1": {ID: "page-1", Slug: "cards", Title: "Виды карт"},
	}}
	repository := &navigationRepositoryFake{}
	navigation := NewNavigation(repository, pages, nil, nil)
	for _, label := range []string{"Виды карт", "Карты для пассажиров"} {
		if _, err := navigation.Save(context.Background(), navigationAdmin(), domain.NavigationItem{
			Label: label, TargetType: domain.NavigationTargetPage, PageID: "page-1",
		}, ""); err != nil {
			t.Fatalf("Save(%q) error = %v", label, err)
		}
	}
	if len(repository.items) != 2 || repository.items[0].PageID != repository.items[1].PageID {
		t.Fatalf("multiple Page references were not retained: %#v", repository.items)
	}
}

func TestNavigationAcceptsSupportedTargets(t *testing.T) {
	tests := []struct {
		name string
		item domain.NavigationItem
	}{
		{
			name: "page",
			item: domain.NavigationItem{Label: "Страница", TargetType: domain.NavigationTargetPage, PageID: "page-1"},
		},
		{
			name: "internal custom URL",
			item: domain.NavigationItem{Label: "Контакты", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/contacts?from=menu"},
		},
		{
			name: "HTTPS custom URL",
			item: domain.NavigationItem{Label: "Партнёр", TargetType: domain.NavigationTargetCustomURL, CustomURL: "https://example.test/path", OpenNewTab: true},
		},
		{
			name: "group without link",
			item: domain.NavigationItem{Label: "Пассажирам", TargetType: domain.NavigationTargetNone, OpenNewTab: true},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pages := &navigationContentFake{pages: map[string]domain.Page{
				"page-1": {ID: "page-1", Slug: "page", Title: "Страница"},
			}}
			repository := &navigationRepositoryFake{}
			saved, err := NewNavigation(repository, pages, nil, nil).Save(
				context.Background(), navigationAdmin(), test.item, "",
			)
			if err != nil {
				t.Fatalf("Save() error = %v", err)
			}
			if saved.TargetType == domain.NavigationTargetNone && saved.OpenNewTab {
				t.Error("linkless group retained open-in-new-tab state")
			}
		})
	}
}

func TestNavigationRejectsUnsafeCustomURLs(t *testing.T) {
	for _, unsafe := range []string{
		"javascript:alert(1)", "http://example.test", "//example.test/path", `/\example.test/path`, "contacts", "data:text/html,test",
	} {
		t.Run(unsafe, func(t *testing.T) {
			navigation := NewNavigation(&navigationRepositoryFake{}, &navigationContentFake{}, nil, nil)
			_, err := navigation.Save(context.Background(), navigationAdmin(), domain.NavigationItem{
				Label: "Опасная ссылка", TargetType: domain.NavigationTargetCustomURL, CustomURL: unsafe,
			}, "")
			if !errors.Is(err, domain.ErrValidation) || validationMessage(err, "custom_url") == "" {
				t.Fatalf("Save(%q) error = %v, want custom_url validation", unsafe, err)
			}
		})
	}
}

func TestNavigationAllowsClickableAndLinklessParentsWithChildren(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{
		"page-1": {ID: "page-1", Slug: "passengers", Title: "Пассажирам"},
	}}
	repository := &navigationRepositoryFake{items: []domain.NavigationItem{
		{ID: "parent", Label: "Пассажирам", TargetType: domain.NavigationTargetNone, SortOrder: 10},
		{ID: "child", Label: "Тарифы", TargetType: domain.NavigationTargetCustomURL, CustomURL: "/tariffs", ParentID: "parent", SortOrder: 10},
	}}
	navigation := NewNavigation(repository, pages, nil, nil)

	clickable := repository.items[0]
	clickable.TargetType = domain.NavigationTargetPage
	clickable.PageID = "page-1"
	if _, err := navigation.Save(context.Background(), navigationAdmin(), clickable, ""); err != nil {
		t.Fatalf("make parent clickable: %v", err)
	}
	linkless := repository.items[0]
	linkless.TargetType = domain.NavigationTargetNone
	if _, err := navigation.Save(context.Background(), navigationAdmin(), linkless, ""); err != nil {
		t.Fatalf("make parent linkless: %v", err)
	}
	clickableAgain := repository.items[0]
	clickableAgain.TargetType = domain.NavigationTargetPage
	clickableAgain.PageID = "page-1"
	if _, err := navigation.Save(context.Background(), navigationAdmin(), clickableAgain, ""); err != nil {
		t.Fatalf("make parent clickable again: %v", err)
	}
	if repository.items[1].ParentID != "parent" {
		t.Fatalf("child changed while switching parent target: %#v", repository.items[1])
	}
}

func TestNavigationRejectsInvalidNesting(t *testing.T) {
	tests := []struct {
		name   string
		items  []domain.NavigationItem
		change domain.NavigationItem
	}{
		{
			name:   "self parent",
			items:  []domain.NavigationItem{{ID: "one", Label: "Один", TargetType: domain.NavigationTargetNone}},
			change: domain.NavigationItem{ID: "one", Label: "Один", TargetType: domain.NavigationTargetNone, ParentID: "one"},
		},
		{
			name: "cycle",
			items: []domain.NavigationItem{
				{ID: "parent", Label: "Раздел", TargetType: domain.NavigationTargetNone},
				{ID: "child", Label: "Пункт", TargetType: domain.NavigationTargetNone, ParentID: "parent"},
			},
			change: domain.NavigationItem{ID: "parent", Label: "Раздел", TargetType: domain.NavigationTargetNone, ParentID: "child"},
		},
		{
			name: "third level",
			items: []domain.NavigationItem{
				{ID: "parent", Label: "Раздел", TargetType: domain.NavigationTargetNone},
				{ID: "child", Label: "Пункт", TargetType: domain.NavigationTargetNone, ParentID: "parent"},
			},
			change: domain.NavigationItem{Label: "Внук", TargetType: domain.NavigationTargetNone, ParentID: "child"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			navigation := NewNavigation(&navigationRepositoryFake{items: test.items}, &navigationContentFake{}, nil, nil)
			_, err := navigation.Save(context.Background(), navigationAdmin(), test.change, "")
			if !errors.Is(err, domain.ErrValidation) || validationMessage(err, "parent_id") == "" {
				t.Fatalf("Save() error = %v, want parent_id validation", err)
			}
		})
	}
}

func TestNavigationDisabledStateAndSiblingOrdering(t *testing.T) {
	pages := &navigationContentFake{}
	repository := &navigationRepositoryFake{items: []domain.NavigationItem{
		{ID: "root-a", Label: "A", TargetType: domain.NavigationTargetNone, SortOrder: 10, Enabled: true},
		{ID: "root-b", Label: "B", TargetType: domain.NavigationTargetNone, SortOrder: 20, Enabled: true},
		{ID: "child-a", Label: "A1", TargetType: domain.NavigationTargetNone, ParentID: "root-a", SortOrder: 10, Enabled: true},
		{ID: "child-b", Label: "A2", TargetType: domain.NavigationTargetNone, ParentID: "root-a", SortOrder: 20, Enabled: true},
	}}
	navigation := NewNavigation(repository, pages, nil, nil)

	disabled := repository.items[1]
	disabled.Enabled = false
	if _, err := navigation.Save(context.Background(), navigationAdmin(), disabled, ""); err != nil {
		t.Fatalf("disable item: %v", err)
	}
	if repository.item("root-b").Enabled {
		t.Error("disabled state was not persisted")
	}
	if err := navigation.Move(context.Background(), navigationAdmin(), "child-b", "up", ""); err != nil {
		t.Fatalf("Move() error = %v", err)
	}
	if repository.reorderedParent != "root-a" || len(repository.reorderedIDs) != 2 ||
		repository.reorderedIDs[0] != "child-b" || repository.reorderedIDs[1] != "child-a" {
		t.Fatalf("child ordering = parent %q ids %#v", repository.reorderedParent, repository.reorderedIDs)
	}
	if pages.saveCalls != 0 {
		t.Fatalf("navigation ordering changed Page data %d times", pages.saveCalls)
	}
}

func TestNavigationDeletionIsSafe(t *testing.T) {
	t.Run("item deletion retains page", func(t *testing.T) {
		pages := &navigationContentFake{pages: map[string]domain.Page{
			"page-1": {ID: "page-1", Slug: "page", Title: "Страница"},
		}}
		repository := &navigationRepositoryFake{items: []domain.NavigationItem{
			{ID: "item", Label: "Ссылка", TargetType: domain.NavigationTargetPage, PageID: "page-1"},
		}}
		if err := NewNavigation(repository, pages, nil, nil).Delete(
			context.Background(), navigationAdmin(), "item", "",
		); err != nil {
			t.Fatalf("Delete() error = %v", err)
		}
		if pages.deleteCalls != 0 || pages.pages["page-1"].ID == "" {
			t.Fatal("deleting Navigation Item deleted its Page")
		}
	})

	t.Run("parent with children is rejected", func(t *testing.T) {
		repository := &navigationRepositoryFake{items: []domain.NavigationItem{
			{ID: "parent", Label: "Раздел", TargetType: domain.NavigationTargetNone},
			{ID: "child", Label: "Ссылка", TargetType: domain.NavigationTargetNone, ParentID: "parent"},
		}}
		err := NewNavigation(repository, &navigationContentFake{}, nil, nil).Delete(
			context.Background(), navigationAdmin(), "parent", "",
		)
		if !errors.Is(err, domain.ErrValidation) || repository.deleteCalls != 0 {
			t.Fatalf("Delete() error = %v, delete calls = %d", err, repository.deleteCalls)
		}
	})
}

func TestReferencedPageCannotBeDeleted(t *testing.T) {
	pages := &navigationContentFake{pages: map[string]domain.Page{
		"page-1": {ID: "page-1", Slug: "page", Title: "Страница"},
	}}
	repository := &navigationRepositoryFake{items: []domain.NavigationItem{
		{ID: "item", Label: "Ссылка", TargetType: domain.NavigationTargetPage, PageID: "page-1"},
	}}
	content := NewContent(pages, repository, navigationAuditFake{}, navigationHTMLFake{}, navigationClockFake{})

	err := content.DeletePage(context.Background(), navigationAdmin(), "page-1", "")
	if !errors.Is(err, domain.ErrValidation) || validationMessage(err, "_form") == "" {
		t.Fatalf("DeletePage() error = %v, want useful validation", err)
	}
	if pages.deleteCalls != 0 {
		t.Fatal("referenced Page reached repository deletion")
	}
}

func navigationAdmin() domain.User {
	return domain.User{ID: "admin", Role: domain.RoleAdmin}
}

func validationMessage(err error, field string) string {
	var validation domain.ValidationErrors
	if errors.As(err, &validation) {
		return validation.ByField()[field]
	}
	return ""
}

type navigationRepositoryFake struct {
	ports.NavigationRepository
	items           []domain.NavigationItem
	saveCalls       int
	deleteCalls     int
	reorderedParent string
	reorderedIDs    []string
	nextID          int
}

func (r *navigationRepositoryFake) ListNavigationItems(context.Context) ([]domain.NavigationItem, error) {
	return append([]domain.NavigationItem(nil), r.items...), nil
}

func (r *navigationRepositoryFake) NavigationItemByID(_ context.Context, id string) (domain.NavigationItem, error) {
	item := r.item(id)
	if item.ID == "" {
		return domain.NavigationItem{}, domain.ErrNotFound
	}
	return item, nil
}

func (r *navigationRepositoryFake) SaveNavigationItem(_ context.Context, item domain.NavigationItem) (domain.NavigationItem, error) {
	r.saveCalls++
	if item.ID == "" {
		r.nextID++
		item.ID = "new-" + string(rune('0'+r.nextID))
		r.items = append(r.items, item)
		return item, nil
	}
	for index := range r.items {
		if r.items[index].ID == item.ID {
			r.items[index] = item
			return item, nil
		}
	}
	return domain.NavigationItem{}, domain.ErrNotFound
}

func (r *navigationRepositoryFake) DeleteNavigationItem(_ context.Context, id string) error {
	r.deleteCalls++
	for index := range r.items {
		if r.items[index].ID == id {
			r.items = append(r.items[:index], r.items[index+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

func (r *navigationRepositoryFake) ReorderNavigationItems(_ context.Context, parentID string, ids []string) error {
	r.reorderedParent = parentID
	r.reorderedIDs = append([]string(nil), ids...)
	for index, id := range ids {
		for itemIndex := range r.items {
			if r.items[itemIndex].ID == id {
				r.items[itemIndex].SortOrder = (index + 1) * 10
			}
		}
	}
	return nil
}

func (r *navigationRepositoryFake) NavigationReferenceCount(_ context.Context, pageID string) (int, error) {
	count := 0
	for _, item := range r.items {
		if item.PageID == pageID {
			count++
		}
	}
	return count, nil
}

func (r *navigationRepositoryFake) item(id string) domain.NavigationItem {
	for _, item := range r.items {
		if item.ID == id {
			return item
		}
	}
	return domain.NavigationItem{}
}

type navigationContentFake struct {
	ports.ContentRepository
	pages       map[string]domain.Page
	saveCalls   int
	deleteCalls int
}

func (r *navigationContentFake) PageByID(_ context.Context, id string) (domain.Page, error) {
	page, ok := r.pages[id]
	if !ok {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, nil
}

func (r *navigationContentFake) ListPages(context.Context) ([]domain.Page, error) {
	result := make([]domain.Page, 0, len(r.pages))
	for _, page := range r.pages {
		result = append(result, page)
	}
	return result, nil
}

func (r *navigationContentFake) SavePage(_ context.Context, page domain.Page) (domain.Page, error) {
	r.saveCalls++
	if r.pages == nil {
		r.pages = make(map[string]domain.Page)
	}
	if page.ID == "" {
		page.ID = "saved-page"
	}
	r.pages[page.ID] = page
	return page, nil
}

func (r *navigationContentFake) DeletePage(_ context.Context, id string) error {
	r.deleteCalls++
	if _, ok := r.pages[id]; !ok {
		return domain.ErrNotFound
	}
	delete(r.pages, id)
	return nil
}

type navigationAuditFake struct{ ports.AuditRepository }

func (navigationAuditFake) AppendAudit(context.Context, domain.AuditEntry) error { return nil }

type navigationHTMLFake struct{}

func (navigationHTMLFake) Sanitize(value string) string { return value }

type navigationClockFake struct{}

func (navigationClockFake) Now() time.Time { return time.Unix(1, 0) }
