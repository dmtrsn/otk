package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type Content struct {
	repository           ports.ContentRepository
	navigationReferences ports.NavigationPageReferences
	audit                ports.AuditRepository
	sanitizer            ports.HTMLSanitizer
	clock                ports.Clock
}

func NewContent(
	repository ports.ContentRepository,
	navigationReferences ports.NavigationPageReferences,
	audit ports.AuditRepository,
	sanitizer ports.HTMLSanitizer,
	clock ports.Clock,
) *Content {
	return &Content{
		repository: repository, navigationReferences: navigationReferences, audit: audit,
		sanitizer: sanitizer, clock: clock,
	}
}

func (c *Content) Home(ctx context.Context) (domain.HomeContent, error) {
	page, err := c.repository.PageBySlug(ctx, "home", false)
	if err != nil {
		return domain.HomeContent{}, err
	}
	return c.HomeWithPage(ctx, page)
}

// HomeWithPage builds the homepage around a Page that the caller has already
// loaded through the appropriate visibility boundary. Public requests pass the
// published home Page, while the authenticated preview route supplies the
// saved Page being edited. The surrounding homepage content remains the same
// public projection in both cases.
func (c *Content) HomeWithPage(ctx context.Context, page domain.Page) (domain.HomeContent, error) {
	news, _, err := c.repository.ListNews(ctx, 4, 0, "", false)
	if err != nil {
		return domain.HomeContent{}, err
	}
	faqs, err := c.repository.ListFAQs(ctx, false)
	if err != nil {
		return domain.HomeContent{}, err
	}
	if len(faqs) > 5 {
		faqs = faqs[:5]
	}
	products, err := c.repository.ListCardProducts(ctx, "")
	if err != nil {
		return domain.HomeContent{}, err
	}
	c.sanitizeCardProductDescriptions(products)
	if len(products) > 4 {
		products = products[:4]
	}
	return domain.HomeContent{Page: page, News: news, FAQs: faqs, CardProducts: products}, nil
}

func (c *Content) Page(ctx context.Context, slug string, preview bool) (domain.Page, error) {
	return c.repository.PageBySlug(ctx, slug, preview)
}

func (c *Content) NewsPage(ctx context.Context, page int, category string) (domain.NewsPage, error) {
	if page < 1 {
		page = 1
	}
	const pageSize = 10
	items, total, err := c.repository.ListNews(ctx, pageSize, (page-1)*pageSize, category, false)
	if err != nil {
		return domain.NewsPage{}, err
	}
	totalPages := (total + pageSize - 1) / pageSize
	if totalPages == 0 {
		totalPages = 1
	}
	if page > totalPages {
		return domain.NewsPage{}, domain.ErrNotFound
	}
	return domain.NewsPage{
		Items: items, Page: page, TotalPages: totalPages, Category: category,
	}, nil
}

func (c *Content) NewsItem(ctx context.Context, slug string, preview bool) (domain.NewsItem, error) {
	return c.repository.NewsBySlug(ctx, slug, preview)
}

func (c *Content) NewsCategories(ctx context.Context) ([]domain.NewsCategory, error) {
	return c.repository.ListNewsCategories(ctx)
}

func (c *Content) FAQs(ctx context.Context) ([]domain.FAQ, error) {
	return c.repository.ListFAQs(ctx, false)
}

func (c *Content) Documents(ctx context.Context) ([]domain.Document, error) {
	return c.repository.ListDocuments(ctx, false)
}

func (c *Content) Offices(ctx context.Context) ([]domain.Office, error) {
	return c.repository.ListOffices(ctx)
}

func (c *Content) CardProducts(ctx context.Context, city string) ([]domain.CardProduct, error) {
	items, err := c.repository.ListCardProducts(ctx, strings.TrimSpace(city))
	if err != nil {
		return nil, err
	}
	c.sanitizeCardProductDescriptions(items)
	return items, nil
}

func (c *Content) Tariffs(ctx context.Context, city string) ([]domain.Tariff, error) {
	items, err := c.repository.ListTariffs(ctx, strings.TrimSpace(city))
	if err != nil {
		return nil, err
	}
	c.sanitizeTariffDescriptions(items)
	return items, nil
}

func (c *Content) sanitizeCardProductDescriptions(items []domain.CardProduct) {
	for index := range items {
		items[index].Description = c.sanitizer.Sanitize(items[index].Description)
	}
}

func (c *Content) sanitizeTariffDescriptions(items []domain.Tariff) {
	for index := range items {
		items[index].Description = c.sanitizer.Sanitize(items[index].Description)
	}
}

func (c *Content) AdminPages(ctx context.Context, actor domain.User) ([]domain.Page, error) {
	if !actor.Role.CanEdit() {
		return nil, domain.ErrForbidden
	}
	return c.repository.ListPages(ctx)
}

func (c *Content) AdminNews(ctx context.Context, actor domain.User) ([]domain.NewsItem, error) {
	if !actor.Role.CanEdit() {
		return nil, domain.ErrForbidden
	}
	items, _, err := c.repository.ListNews(ctx, 100, 0, "", true)
	return items, err
}

func (c *Content) AdminPage(ctx context.Context, actor domain.User, id string) (domain.Page, error) {
	if !actor.Role.CanEdit() {
		return domain.Page{}, domain.ErrForbidden
	}
	return c.repository.PageByID(ctx, id)
}

// PreviewPage returns the saved Page for an editor-only preview. It does not
// write or change publication state, and sanitizes rich HTML again before the
// value reaches the existing safeHTML public renderer.
func (c *Content) PreviewPage(ctx context.Context, actor domain.User, id string) (domain.Page, error) {
	page, err := c.AdminPage(ctx, actor, id)
	if err != nil {
		return domain.Page{}, err
	}
	page.BodyHTML = c.sanitizer.Sanitize(page.BodyHTML)
	return page, nil
}

func (c *Content) SavePage(
	ctx context.Context,
	actor domain.User,
	page domain.Page,
	ip string,
) (domain.Page, error) {
	if !actor.Role.CanEdit() {
		return domain.Page{}, domain.ErrForbidden
	}
	page.Slug = strings.ToLower(strings.TrimSpace(page.Slug))
	page.Title = strings.TrimSpace(page.Title)
	page.Lead = strings.TrimSpace(page.Lead)
	page.ParentSlug = strings.ToLower(strings.TrimSpace(page.ParentSlug))
	page.MetaTitle = strings.TrimSpace(page.MetaTitle)
	page.MetaDesc = strings.TrimSpace(page.MetaDesc)
	page.BodyHTML = c.sanitizer.Sanitize(page.BodyHTML)

	action := "create"
	if page.ID != "" {
		action = "update"
		existing, err := c.repository.PageByID(ctx, page.ID)
		if err != nil {
			return page, err
		}
		// Retain historical values for database compatibility. They are no
		// longer part of Page administration or public header rendering.
		page.ParentSlug = existing.ParentSlug
		page.InMenu = existing.InMenu
		page.MenuOrder = existing.MenuOrder
		if !actor.Role.IsAdmin() {
			page.Slug = existing.Slug
		}
	} else if !actor.Role.IsAdmin() {
		return page, domain.ErrForbidden
	}

	if validation := validatePage(page); len(validation) > 0 {
		return page, validation
	}

	saved, err := c.repository.SavePage(ctx, page)
	if errors.Is(err, domain.ErrConflict) {
		return page, domain.ValidationErrors{{Field: "slug", Message: "Такой адрес уже используется"}}
	}
	if err != nil {
		return page, err
	}
	c.writeAudit(ctx, actor.ID, action, "page", saved.ID, ip, map[string]string{"slug": saved.Slug})
	return saved, nil
}

func (c *Content) DeletePage(
	ctx context.Context,
	actor domain.User,
	id, ip string,
) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	page, err := c.repository.PageByID(ctx, id)
	if err != nil {
		return err
	}
	if page.Slug == "home" {
		return fmt.Errorf("%w: главную страницу удалить нельзя", domain.ErrValidation)
	}
	if c.navigationReferences != nil {
		references, referenceErr := c.navigationReferences.NavigationReferenceCount(ctx, page.ID)
		if referenceErr != nil {
			return referenceErr
		}
		if references > 0 {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Страница используется в разделе «Навигация». Сначала удалите или измените связанные пункты.",
			}}
		}
	}
	if err := c.repository.DeletePage(ctx, id); err != nil {
		return err
	}
	c.writeAudit(ctx, actor.ID, "delete", "page", id, ip, map[string]string{"slug": page.Slug})
	return nil
}

func (c *Content) AdminNewsItem(
	ctx context.Context,
	actor domain.User,
	id string,
) (domain.NewsItem, error) {
	if !actor.Role.CanEdit() {
		return domain.NewsItem{}, domain.ErrForbidden
	}
	return c.repository.NewsByID(ctx, id)
}

// PreviewNewsItem returns the saved NewsItem for an editor-only preview. Like
// PreviewPage, this is read-only and re-applies the rich HTML trust boundary.
func (c *Content) PreviewNewsItem(
	ctx context.Context,
	actor domain.User,
	id string,
) (domain.NewsItem, error) {
	item, err := c.AdminNewsItem(ctx, actor, id)
	if err != nil {
		return domain.NewsItem{}, err
	}
	item.BodyHTML = c.sanitizer.Sanitize(item.BodyHTML)
	return item, nil
}

func (c *Content) SaveNews(
	ctx context.Context,
	actor domain.User,
	item domain.NewsItem,
	ip string,
) (domain.NewsItem, error) {
	if !actor.Role.CanEdit() {
		return domain.NewsItem{}, domain.ErrForbidden
	}
	item.Slug = strings.ToLower(strings.TrimSpace(item.Slug))
	item.Title = strings.TrimSpace(item.Title)
	item.Excerpt = strings.TrimSpace(item.Excerpt)
	item.CoverURL = strings.TrimSpace(item.CoverURL)
	item.BodyHTML = c.sanitizer.Sanitize(item.BodyHTML)
	if item.PublishedAt.IsZero() {
		item.PublishedAt = c.clock.Now()
	}
	if validation := validateNews(item); len(validation) > 0 {
		return item, validation
	}

	action := "create"
	if item.ID != "" {
		action = "update"
	}
	saved, err := c.repository.SaveNews(ctx, item)
	if errors.Is(err, domain.ErrConflict) {
		return item, domain.ValidationErrors{{Field: "slug", Message: "Такой адрес уже используется"}}
	}
	if err != nil {
		return item, err
	}
	c.writeAudit(ctx, actor.ID, action, "news", saved.ID, ip, map[string]string{"slug": saved.Slug})
	return saved, nil
}

func (c *Content) DeleteNews(ctx context.Context, actor domain.User, id, ip string) error {
	if !actor.Role.CanEdit() {
		return domain.ErrForbidden
	}
	if err := c.repository.DeleteNews(ctx, id); err != nil {
		return err
	}
	c.writeAudit(ctx, actor.ID, "delete", "news", id, ip, nil)
	return nil
}

func (c *Content) writeAudit(
	ctx context.Context,
	actorID, action, entity, entityID, ip string,
	metadata map[string]string,
) {
	_ = c.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: entity, EntityID: entityID,
		Metadata: metadata, IP: ip, CreatedAt: c.clock.Now(),
	})
}

func validatePage(page domain.Page) domain.ValidationErrors {
	var validation domain.ValidationErrors
	if !slugPattern.MatchString(page.Slug) || len(page.Slug) > 120 {
		validation = append(validation, domain.FieldError{
			Field: "slug", Message: "Латинские буквы, цифры и дефисы, до 120 символов",
		})
	}
	if page.Title == "" || len([]rune(page.Title)) > 240 {
		validation = append(validation, domain.FieldError{
			Field: "title", Message: "Введите заголовок до 240 символов",
		})
	}
	return validation
}

func validateNews(item domain.NewsItem) domain.ValidationErrors {
	var validation domain.ValidationErrors
	if !slugPattern.MatchString(item.Slug) || len(item.Slug) > 160 {
		validation = append(validation, domain.FieldError{
			Field: "slug", Message: "Латинские буквы, цифры и дефисы, до 160 символов",
		})
	}
	if item.Title == "" || len([]rune(item.Title)) > 260 {
		validation = append(validation, domain.FieldError{
			Field: "title", Message: "Введите заголовок до 260 символов",
		})
	}
	if len([]rune(item.Excerpt)) > 1000 {
		validation = append(validation, domain.FieldError{
			Field: "excerpt", Message: "Анонс должен быть короче 1000 символов",
		})
	}
	if item.PublishedAt.After(time.Now().AddDate(5, 0, 0)) {
		validation = append(validation, domain.FieldError{
			Field: "published_at", Message: "Проверьте дату публикации",
		})
	}
	return validation
}
