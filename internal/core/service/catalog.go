package service

import (
	"context"
	"errors"
	"math"
	"net/mail"
	"net/url"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

type Catalog struct {
	repository ports.ContentRepository
	references ports.ReferenceRepository
	audit      ports.AuditRepository
	sanitizer  ports.HTMLSanitizer
	clock      ports.Clock
}

func NewCatalog(
	repository ports.ContentRepository,
	references ports.ReferenceRepository,
	audit ports.AuditRepository,
	sanitizer ports.HTMLSanitizer,
	clock ports.Clock,
) *Catalog {
	return &Catalog{
		repository: repository, references: references, audit: audit,
		sanitizer: sanitizer, clock: clock,
	}
}

func (c *Catalog) FAQ(ctx context.Context, actor domain.User, id string) (domain.FAQ, error) {
	if !actor.Role.CanEdit() {
		return domain.FAQ{}, domain.ErrForbidden
	}
	return c.repository.FAQByID(ctx, id)
}

func (c *Catalog) SaveFAQ(
	ctx context.Context,
	actor domain.User,
	item domain.FAQ,
	ip string,
) (domain.FAQ, error) {
	if !actor.Role.CanEdit() {
		return domain.FAQ{}, domain.ErrForbidden
	}
	item.Question = strings.TrimSpace(item.Question)
	item.Answer = strings.TrimSpace(item.Answer)
	var validation domain.ValidationErrors
	if item.Question == "" || len([]rune(item.Question)) > 500 {
		validation = append(validation, domain.FieldError{Field: "question", Message: "Введите вопрос до 500 символов"})
	}
	if item.Answer == "" || len([]rune(item.Answer)) > 5000 {
		validation = append(validation, domain.FieldError{Field: "answer", Message: "Введите ответ до 5000 символов"})
	}
	if len(validation) > 0 {
		return domain.FAQ{}, validation
	}
	saved, err := c.repository.SaveFAQ(ctx, item)
	if err != nil {
		return domain.FAQ{}, err
	}
	c.record(ctx, actor.ID, actionFor(item.ID), "faq", saved.ID, ip)
	return saved, nil
}

func (c *Catalog) DeleteFAQ(ctx context.Context, actor domain.User, id, ip string) error {
	return c.delete(ctx, actor, id, ip, "faq", c.repository.DeleteFAQ)
}

func (c *Catalog) Document(ctx context.Context, actor domain.User, id string) (domain.Document, error) {
	if !actor.Role.CanEdit() {
		return domain.Document{}, domain.ErrForbidden
	}
	return c.repository.DocumentByID(ctx, id)
}

func (c *Catalog) SaveDocument(
	ctx context.Context,
	actor domain.User,
	item domain.Document,
	ip string,
) (domain.Document, error) {
	if !actor.Role.CanEdit() {
		return domain.Document{}, domain.ErrForbidden
	}
	item.Title = strings.TrimSpace(item.Title)
	item.Description = strings.TrimSpace(item.Description)
	item.FileURL = strings.TrimSpace(item.FileURL)
	item.FileType = strings.ToUpper(strings.TrimSpace(item.FileType))
	var validation domain.ValidationErrors
	if item.Title == "" || len([]rune(item.Title)) > 260 {
		validation = append(validation, domain.FieldError{Field: "title", Message: "Введите название до 260 символов"})
	}
	if !safeCatalogURL(item.FileURL) {
		validation = append(validation, domain.FieldError{Field: "file_url", Message: "Укажите внутреннюю ссылку или HTTPS-адрес"})
	}
	if len(item.FileType) > 40 {
		validation = append(validation, domain.FieldError{Field: "file_type", Message: "Не более 40 символов"})
	}
	if item.FileSize < 0 {
		validation = append(validation, domain.FieldError{Field: "file_size", Message: "Размер не может быть отрицательным"})
	}
	if len(validation) > 0 {
		return domain.Document{}, validation
	}
	saved, err := c.repository.SaveDocument(ctx, item)
	if err != nil {
		return domain.Document{}, err
	}
	c.record(ctx, actor.ID, actionFor(item.ID), "document", saved.ID, ip)
	return saved, nil
}

func (c *Catalog) DeleteDocument(ctx context.Context, actor domain.User, id, ip string) error {
	return c.delete(ctx, actor, id, ip, "document", c.repository.DeleteDocument)
}

func (c *Catalog) Office(ctx context.Context, actor domain.User, id string) (domain.Office, error) {
	if !actor.Role.CanEdit() {
		return domain.Office{}, domain.ErrForbidden
	}
	return c.repository.OfficeByID(ctx, id)
}

func (c *Catalog) SaveOffice(
	ctx context.Context,
	actor domain.User,
	item domain.Office,
	ip string,
) (domain.Office, error) {
	if !actor.Role.CanEdit() {
		return domain.Office{}, domain.ErrForbidden
	}
	currentCityID := ""
	if item.ID != "" {
		existing, err := c.repository.OfficeByID(ctx, item.ID)
		if err != nil {
			return item, err
		}
		currentCityID = existing.CityID
	}
	city, err := c.validCity(ctx, item.CityID, currentCityID)
	if err != nil {
		return item, err
	}
	item.CityID, item.City = city.ID, city.Name
	item.Name = strings.TrimSpace(item.Name)
	item.Address = strings.TrimSpace(item.Address)
	item.Phone = strings.TrimSpace(item.Phone)
	item.Email = strings.ToLower(strings.TrimSpace(item.Email))
	item.WorkingTime = strings.TrimSpace(item.WorkingTime)
	var validation domain.ValidationErrors
	if item.Name == "" || len([]rune(item.Name)) > 200 {
		validation = append(validation, domain.FieldError{Field: "name", Message: "Укажите название офиса"})
	}
	if item.Address == "" || len([]rune(item.Address)) > 1000 {
		validation = append(validation, domain.FieldError{Field: "address", Message: "Укажите адрес"})
	}
	if item.Phone != "" && !validPhone(item.Phone) {
		validation = append(validation, domain.FieldError{Field: "phone", Message: "Укажите телефон из 7–15 цифр"})
	}
	if item.Email != "" {
		address, err := mail.ParseAddress(item.Email)
		if err != nil || !strings.EqualFold(address.Address, item.Email) || len(item.Email) > 254 {
			validation = append(validation, domain.FieldError{Field: "email", Message: "Проверьте электронную почту"})
		}
	}
	if len([]rune(item.WorkingTime)) > 1000 {
		validation = append(validation, domain.FieldError{Field: "working_time", Message: "Не более 1000 символов"})
	}
	if math.IsNaN(item.Latitude) || math.IsInf(item.Latitude, 0) || item.Latitude < -90 || item.Latitude > 90 {
		validation = append(validation, domain.FieldError{Field: "latitude", Message: "Значение от −90 до 90"})
	}
	if math.IsNaN(item.Longitude) || math.IsInf(item.Longitude, 0) || item.Longitude < -180 || item.Longitude > 180 {
		validation = append(validation, domain.FieldError{Field: "longitude", Message: "Значение от −180 до 180"})
	}
	if item.Latitude == 0 && item.Longitude == 0 {
		validation = append(validation,
			domain.FieldError{Field: "latitude", Message: "Укажите фактические координаты офиса"},
			domain.FieldError{Field: "longitude", Message: "Укажите фактические координаты офиса"},
		)
	}
	if len(validation) > 0 {
		return domain.Office{}, validation
	}
	saved, err := c.repository.SaveOffice(ctx, item)
	if err != nil {
		return domain.Office{}, err
	}
	c.record(ctx, actor.ID, actionFor(item.ID), "office", saved.ID, ip)
	return saved, nil
}

func (c *Catalog) DeleteOffice(ctx context.Context, actor domain.User, id, ip string) error {
	return c.delete(ctx, actor, id, ip, "office", c.repository.DeleteOffice)
}

func (c *Catalog) CardProduct(ctx context.Context, actor domain.User, id string) (domain.CardProduct, error) {
	if !actor.Role.CanEdit() {
		return domain.CardProduct{}, domain.ErrForbidden
	}
	return c.repository.CardProductByID(ctx, id)
}

func (c *Catalog) SaveCardProduct(
	ctx context.Context,
	actor domain.User,
	item domain.CardProduct,
	ip string,
) (domain.CardProduct, error) {
	if !actor.Role.CanEdit() {
		return domain.CardProduct{}, domain.ErrForbidden
	}
	currentCityID := ""
	if item.ID != "" {
		existing, err := c.repository.CardProductByID(ctx, item.ID)
		if err != nil {
			return item, err
		}
		currentCityID = existing.CityID
	}
	city, err := c.validCity(ctx, item.CityID, currentCityID)
	if err != nil {
		return item, err
	}
	item.CityID, item.City = city.ID, city.Name
	item.Slug = strings.ToLower(strings.TrimSpace(item.Slug))
	item.Name = strings.TrimSpace(item.Name)
	item.Audience = strings.TrimSpace(item.Audience)
	item.Description = c.sanitizer.Sanitize(strings.TrimSpace(item.Description))
	item.ImageURL = strings.TrimSpace(item.ImageURL)
	var validation domain.ValidationErrors
	if !slugPattern.MatchString(item.Slug) || len(item.Slug) > 140 {
		validation = append(validation, domain.FieldError{Field: "slug", Message: "Латинские буквы, цифры и дефисы"})
	}
	if item.Name == "" || len([]rune(item.Name)) > 220 {
		validation = append(validation, domain.FieldError{Field: "name", Message: "Введите название"})
	}
	if len(item.ImageURL) > 2000 || (item.ImageURL != "" && !safeCatalogURL(item.ImageURL)) {
		validation = append(validation, domain.FieldError{Field: "image_url", Message: "Укажите внутреннюю ссылку или HTTPS-адрес"})
	}
	if len(validation) > 0 {
		return domain.CardProduct{}, validation
	}
	saved, err := c.repository.SaveCardProduct(ctx, item)
	if errors.Is(err, domain.ErrConflict) {
		return domain.CardProduct{}, domain.ValidationErrors{{Field: "slug", Message: "Такой адрес уже используется"}}
	}
	if err != nil {
		return domain.CardProduct{}, err
	}
	c.record(ctx, actor.ID, actionFor(item.ID), "card_product", saved.ID, ip)
	return saved, nil
}

func (c *Catalog) DeleteCardProduct(ctx context.Context, actor domain.User, id, ip string) error {
	return c.delete(ctx, actor, id, ip, "card_product", c.repository.DeleteCardProduct)
}

func (c *Catalog) Tariff(ctx context.Context, actor domain.User, id string) (domain.Tariff, error) {
	if !actor.Role.CanEdit() {
		return domain.Tariff{}, domain.ErrForbidden
	}
	return c.repository.TariffByID(ctx, id)
}

func (c *Catalog) SaveTariff(
	ctx context.Context,
	actor domain.User,
	item domain.Tariff,
	ip string,
) (domain.Tariff, error) {
	if !actor.Role.CanEdit() {
		return domain.Tariff{}, domain.ErrForbidden
	}
	currentCityID, currentPeriodID := "", ""
	if item.ID != "" {
		existing, err := c.repository.TariffByID(ctx, item.ID)
		if err != nil {
			return item, err
		}
		currentCityID, currentPeriodID = existing.CityID, existing.PeriodID
	}
	city, err := c.validCity(ctx, item.CityID, currentCityID)
	if err != nil {
		return item, err
	}
	period, err := c.validTariffPeriod(ctx, item.PeriodID, currentPeriodID)
	if err != nil {
		return item, err
	}
	item.CityID, item.City = city.ID, city.Name
	item.PeriodID, item.Period = period.ID, period.Name
	item.Name = strings.TrimSpace(item.Name)
	item.Description = c.sanitizer.Sanitize(strings.TrimSpace(item.Description))
	var validation domain.ValidationErrors
	if item.Name == "" || len([]rune(item.Name)) > 220 {
		validation = append(validation, domain.FieldError{Field: "name", Message: "Введите название тарифа"})
	}
	if item.PriceKopeks < 0 || item.PriceKopeks > 100_000_000 {
		validation = append(validation, domain.FieldError{Field: "price", Message: "Проверьте стоимость"})
	}
	if len(validation) > 0 {
		return domain.Tariff{}, validation
	}
	saved, err := c.repository.SaveTariff(ctx, item)
	if err != nil {
		return domain.Tariff{}, err
	}
	c.record(ctx, actor.ID, actionFor(item.ID), "tariff", saved.ID, ip)
	return saved, nil
}

func (c *Catalog) DeleteTariff(ctx context.Context, actor domain.User, id, ip string) error {
	return c.delete(ctx, actor, id, ip, "tariff", c.repository.DeleteTariff)
}

func (c *Catalog) validCity(
	ctx context.Context,
	cityID, currentCityID string,
) (domain.City, error) {
	cityID = strings.TrimSpace(cityID)
	if cityID == "" {
		return domain.City{}, domain.ValidationErrors{{Field: "city_id", Message: "Выберите город"}}
	}
	city, err := c.references.CityByID(ctx, cityID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.City{}, domain.ValidationErrors{{Field: "city_id", Message: "Выбранный город не существует"}}
	}
	if err != nil {
		return domain.City{}, err
	}
	if !city.Enabled && city.ID != currentCityID {
		return domain.City{}, domain.ValidationErrors{{Field: "city_id", Message: "Выбранный город отключён"}}
	}
	return city, nil
}

func (c *Catalog) validTariffPeriod(
	ctx context.Context,
	periodID, currentPeriodID string,
) (domain.TariffPeriod, error) {
	periodID = strings.TrimSpace(periodID)
	if periodID == "" {
		return domain.TariffPeriod{}, domain.ValidationErrors{{Field: "period_id", Message: "Выберите период"}}
	}
	period, err := c.references.TariffPeriodByID(ctx, periodID)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.TariffPeriod{}, domain.ValidationErrors{{Field: "period_id", Message: "Выбранный период не существует"}}
	}
	if err != nil {
		return domain.TariffPeriod{}, err
	}
	if !period.Enabled && period.ID != currentPeriodID {
		return domain.TariffPeriod{}, domain.ValidationErrors{{Field: "period_id", Message: "Выбранный период отключён"}}
	}
	return period, nil
}

func (c *Catalog) delete(
	ctx context.Context,
	actor domain.User,
	id, ip, entity string,
	remove func(context.Context, string) error,
) error {
	if !actor.Role.CanEdit() {
		return domain.ErrForbidden
	}
	if err := remove(ctx, id); err != nil {
		return err
	}
	c.record(ctx, actor.ID, "delete", entity, id, ip)
	return nil
}

func (c *Catalog) record(ctx context.Context, actorID, action, entity, id, ip string) {
	_ = c.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: entity, EntityID: id,
		IP: ip, CreatedAt: c.clock.Now(),
	})
}

func actionFor(id string) string {
	if id == "" {
		return "create"
	}
	return "update"
}

func safeCatalogURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	if !parsed.IsAbs() {
		return parsed.Host == "" && strings.HasPrefix(parsed.Path, "/") &&
			!strings.HasPrefix(parsed.Path, "//")
	}
	return parsed.User == nil && parsed.Host != "" && parsed.Scheme == "https"
}
