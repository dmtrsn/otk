package service

import (
	"context"
	"errors"
	"net/url"
	"sort"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Navigation struct {
	repository ports.NavigationRepository
	pages      ports.ContentRepository
	audit      ports.AuditRepository
	clock      ports.Clock
}

func NewNavigation(
	repository ports.NavigationRepository,
	pages ports.ContentRepository,
	audit ports.AuditRepository,
	clock ports.Clock,
) *Navigation {
	return &Navigation{repository: repository, pages: pages, audit: audit, clock: clock}
}

// PublicItems returns the enabled, renderable Navigation Items. Page-backed
// items follow the Page publication state, while invalid out-of-band custom
// URLs fail closed instead of reaching the public header.
func (n *Navigation) PublicItems(ctx context.Context) ([]domain.NavigationItem, error) {
	items, err := n.repository.ListNavigationItems(ctx)
	if err != nil {
		return nil, err
	}
	public := make([]domain.NavigationItem, 0, len(items))
	for _, item := range items {
		if !item.Enabled {
			continue
		}
		switch item.TargetType {
		case domain.NavigationTargetPage:
			if item.PageSlug == "" || !item.PagePublished {
				continue
			}
		case domain.NavigationTargetCustomURL:
			if !safeNavigationURL(item.CustomURL) {
				continue
			}
		case domain.NavigationTargetNone:
		default:
			continue
		}
		public = append(public, item)
	}
	return public, nil
}

func (n *Navigation) AdminItems(ctx context.Context, actor domain.User) ([]domain.NavigationItem, error) {
	if !actor.Role.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return n.repository.ListNavigationItems(ctx)
}

func (n *Navigation) AdminItem(ctx context.Context, actor domain.User, id string) (domain.NavigationItem, error) {
	if !actor.Role.IsAdmin() {
		return domain.NavigationItem{}, domain.ErrForbidden
	}
	return n.repository.NavigationItemByID(ctx, id)
}

func (n *Navigation) AdminPages(ctx context.Context, actor domain.User) ([]domain.Page, error) {
	if !actor.Role.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return n.pages.ListPages(ctx)
}

func (n *Navigation) Save(
	ctx context.Context,
	actor domain.User,
	item domain.NavigationItem,
	ip string,
) (domain.NavigationItem, error) {
	if !actor.Role.IsAdmin() {
		return item, domain.ErrForbidden
	}
	item.Label = strings.TrimSpace(item.Label)
	item.PageID = strings.TrimSpace(item.PageID)
	item.CustomURL = strings.TrimSpace(item.CustomURL)
	item.ParentID = strings.TrimSpace(item.ParentID)
	switch item.TargetType {
	case domain.NavigationTargetPage:
		item.CustomURL = ""
	case domain.NavigationTargetCustomURL:
		item.PageID = ""
	case domain.NavigationTargetNone:
		item.PageID = ""
		item.CustomURL = ""
		item.OpenNewTab = false
	}

	validation := validateNavigationTarget(item)
	if item.TargetType == domain.NavigationTargetPage && item.PageID != "" {
		if _, err := n.pages.PageByID(ctx, item.PageID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				validation = append(validation, domain.FieldError{
					Field: "page_id", Message: "Выберите существующую страницу сайта",
				})
			} else {
				return item, err
			}
		}
	}

	items, err := n.repository.ListNavigationItems(ctx)
	if err != nil {
		return item, err
	}
	byID := make(map[string]domain.NavigationItem, len(items))
	for _, existing := range items {
		byID[existing.ID] = existing
	}

	var existing domain.NavigationItem
	if item.ID != "" {
		var ok bool
		existing, ok = byID[item.ID]
		if !ok {
			return item, domain.ErrNotFound
		}
	}
	validation = append(validation, validateNavigationParent(item, items, byID)...)
	if len(validation) > 0 {
		return item, validation
	}

	if item.ID == "" || existing.ParentID != item.ParentID {
		item.SortOrder = nextNavigationSortOrder(items, item.ParentID, item.ID)
	} else {
		item.SortOrder = existing.SortOrder
	}

	action := "create"
	if item.ID != "" {
		action = "update"
	}
	saved, err := n.repository.SaveNavigationItem(ctx, item)
	if errors.Is(err, domain.ErrValidation) {
		return item, domain.ValidationErrors{{Field: "_form", Message: "Проверьте выбранную страницу и родительский пункт"}}
	}
	if err != nil {
		return item, err
	}
	n.writeAudit(ctx, actor.ID, action, saved.ID, ip)
	return saved, nil
}

func (n *Navigation) Delete(ctx context.Context, actor domain.User, id, ip string) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	if _, err := n.repository.NavigationItemByID(ctx, id); err != nil {
		return err
	}
	items, err := n.repository.ListNavigationItems(ctx)
	if err != nil {
		return err
	}
	for _, item := range items {
		if item.ParentID == id {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Сначала переместите или удалите дочерние пункты этого раздела.",
			}}
		}
	}
	if err := n.repository.DeleteNavigationItem(ctx, id); err != nil {
		return err
	}
	n.writeAudit(ctx, actor.ID, "delete", id, ip)
	return nil
}

func (n *Navigation) Move(
	ctx context.Context,
	actor domain.User,
	id, direction, ip string,
) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	items, err := n.repository.ListNavigationItems(ctx)
	if err != nil {
		return err
	}
	itemIndex := -1
	var moving domain.NavigationItem
	for _, item := range items {
		if item.ID == id {
			moving = item
			break
		}
	}
	if moving.ID == "" {
		return domain.ErrNotFound
	}
	siblings := make([]domain.NavigationItem, 0)
	for _, item := range items {
		if item.ParentID == moving.ParentID {
			siblings = append(siblings, item)
		}
	}
	sortNavigationSiblings(siblings)
	for index := range siblings {
		if siblings[index].ID == id {
			itemIndex = index
			break
		}
	}
	target := itemIndex
	switch direction {
	case "up":
		target--
	case "down":
		target++
	default:
		return domain.ValidationErrors{{Field: "_form", Message: "Неизвестное направление перемещения"}}
	}
	if target < 0 || target >= len(siblings) {
		return nil
	}
	siblings[itemIndex], siblings[target] = siblings[target], siblings[itemIndex]
	orderedIDs := make([]string, len(siblings))
	for index := range siblings {
		orderedIDs[index] = siblings[index].ID
	}
	if err := n.repository.ReorderNavigationItems(ctx, moving.ParentID, orderedIDs); err != nil {
		return err
	}
	n.writeAudit(ctx, actor.ID, "reorder", id, ip)
	return nil
}

func validateNavigationTarget(item domain.NavigationItem) domain.ValidationErrors {
	var validation domain.ValidationErrors
	if item.Label == "" || len([]rune(item.Label)) > 160 {
		validation = append(validation, domain.FieldError{
			Field: "label", Message: "Введите название пункта до 160 символов",
		})
	}
	switch item.TargetType {
	case domain.NavigationTargetPage:
		if item.PageID == "" {
			validation = append(validation, domain.FieldError{Field: "page_id", Message: "Выберите страницу сайта"})
		}
	case domain.NavigationTargetCustomURL:
		if item.CustomURL == "" || len(item.CustomURL) > 2000 || !safeNavigationURL(item.CustomURL) {
			validation = append(validation, domain.FieldError{
				Field: "custom_url", Message: "Укажите внутренний адрес от / или безопасную HTTPS-ссылку",
			})
		}
	case domain.NavigationTargetNone:
		// No target is valid for a grouping-only item.
	default:
		validation = append(validation, domain.FieldError{Field: "target_type", Message: "Выберите тип назначения"})
	}
	return validation
}

func validateNavigationParent(
	item domain.NavigationItem,
	items []domain.NavigationItem,
	byID map[string]domain.NavigationItem,
) domain.ValidationErrors {
	if item.ParentID == "" {
		return nil
	}
	if item.ParentID == item.ID {
		return domain.ValidationErrors{{Field: "parent_id", Message: "Пункт не может быть родителем самому себе"}}
	}
	parent, ok := byID[item.ParentID]
	if !ok {
		return domain.ValidationErrors{{Field: "parent_id", Message: "Выберите существующий пункт верхнего уровня"}}
	}
	if parent.ParentID != "" {
		return domain.ValidationErrors{{Field: "parent_id", Message: "Допускается только один уровень вложенности"}}
	}
	for _, existing := range items {
		if existing.ParentID == item.ID {
			return domain.ValidationErrors{{Field: "parent_id", Message: "Пункт с дочерними элементами нельзя сделать вложенным"}}
		}
	}
	return nil
}

func nextNavigationSortOrder(items []domain.NavigationItem, parentID, excludeID string) int {
	maximum := 0
	for _, item := range items {
		if item.ID != excludeID && item.ParentID == parentID && item.SortOrder > maximum {
			maximum = item.SortOrder
		}
	}
	return maximum + 10
}

func sortNavigationSiblings(items []domain.NavigationItem) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SortOrder == items[j].SortOrder {
			return items[i].ID < items[j].ID
		}
		return items[i].SortOrder < items[j].SortOrder
	})
}

func safeNavigationURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if !parsed.IsAbs() {
		return parsed.Host == "" && strings.HasPrefix(parsed.Path, "/") &&
			!strings.HasPrefix(parsed.Path, "//") && !strings.Contains(parsed.Path, `\`)
	}
	return parsed.User == nil && parsed.Host != "" && parsed.Scheme == "https"
}

func (n *Navigation) writeAudit(ctx context.Context, actorID, action, itemID, ip string) {
	if n.audit == nil || n.clock == nil {
		return
	}
	_ = n.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: "navigation_item", EntityID: itemID,
		IP: ip, CreatedAt: n.clock.Now(),
	})
}
