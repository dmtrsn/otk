package service

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

// References owns administrator-managed catalog dictionaries. The catalog
// service uses the same repository port for authoritative reference checks.
type References struct {
	repository ports.ReferenceRepository
	audit      ports.AuditRepository
	clock      ports.Clock
}

func NewReferences(
	repository ports.ReferenceRepository,
	audit ports.AuditRepository,
	clock ports.Clock,
) *References {
	return &References{repository: repository, audit: audit, clock: clock}
}

func (r *References) ActiveCities(ctx context.Context) ([]domain.City, error) {
	return r.repository.ListCities(ctx, false)
}

func (r *References) CityOptions(
	ctx context.Context,
	actor domain.User,
	currentID string,
) ([]domain.City, error) {
	if !actor.Role.CanEdit() {
		return nil, domain.ErrForbidden
	}
	items, err := r.repository.ListCities(ctx, false)
	if err != nil {
		return nil, err
	}
	return appendCurrentCity(ctx, r.repository, items, currentID)
}

func (r *References) TariffPeriodOptions(
	ctx context.Context,
	actor domain.User,
	currentID string,
) ([]domain.TariffPeriod, error) {
	if !actor.Role.CanEdit() {
		return nil, domain.ErrForbidden
	}
	items, err := r.repository.ListTariffPeriods(ctx, false)
	if err != nil {
		return nil, err
	}
	if currentID == "" || containsTariffPeriod(items, currentID) {
		return items, nil
	}
	current, err := r.repository.TariffPeriodByID(ctx, currentID)
	if err != nil {
		return nil, err
	}
	items = append(items, current)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SortOrder == items[j].SortOrder {
			return items[i].Name < items[j].Name
		}
		return items[i].SortOrder < items[j].SortOrder
	})
	return items, nil
}

func (r *References) AdminCities(ctx context.Context, actor domain.User) ([]domain.City, error) {
	if !actor.Role.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return r.repository.ListCities(ctx, true)
}

func (r *References) AdminCity(ctx context.Context, actor domain.User, id string) (domain.City, error) {
	if !actor.Role.IsAdmin() {
		return domain.City{}, domain.ErrForbidden
	}
	return r.repository.CityByID(ctx, id)
}

func (r *References) SaveCity(
	ctx context.Context,
	actor domain.User,
	item domain.City,
	ip string,
) (domain.City, error) {
	if !actor.Role.IsAdmin() {
		return item, domain.ErrForbidden
	}
	item.Name = strings.TrimSpace(item.Name)
	if validation := validateReference(item.Name, item.SortOrder); len(validation) > 0 {
		return item, validation
	}
	saved, err := r.repository.SaveCity(ctx, item)
	if errors.Is(err, domain.ErrConflict) {
		return item, domain.ValidationErrors{{Field: "name", Message: "Такой город уже существует"}}
	}
	if err != nil {
		return item, err
	}
	r.record(ctx, actor.ID, actionFor(item.ID), "city", saved.ID, ip)
	return saved, nil
}

func (r *References) DeleteCity(ctx context.Context, actor domain.User, id, ip string) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	if err := r.repository.DeleteCity(ctx, id); err != nil {
		if errors.Is(err, domain.ErrValidation) {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Город используется в видах карт, тарифах или офисах. Сначала измените связанные записи.",
			}}
		}
		return err
	}
	r.record(ctx, actor.ID, "delete", "city", id, ip)
	return nil
}

func (r *References) AdminTariffPeriods(
	ctx context.Context,
	actor domain.User,
) ([]domain.TariffPeriod, error) {
	if !actor.Role.IsAdmin() {
		return nil, domain.ErrForbidden
	}
	return r.repository.ListTariffPeriods(ctx, true)
}

func (r *References) AdminTariffPeriod(
	ctx context.Context,
	actor domain.User,
	id string,
) (domain.TariffPeriod, error) {
	if !actor.Role.IsAdmin() {
		return domain.TariffPeriod{}, domain.ErrForbidden
	}
	return r.repository.TariffPeriodByID(ctx, id)
}

func (r *References) SaveTariffPeriod(
	ctx context.Context,
	actor domain.User,
	item domain.TariffPeriod,
	ip string,
) (domain.TariffPeriod, error) {
	if !actor.Role.IsAdmin() {
		return item, domain.ErrForbidden
	}
	item.Name = strings.TrimSpace(item.Name)
	if validation := validateReference(item.Name, item.SortOrder); len(validation) > 0 {
		return item, validation
	}
	saved, err := r.repository.SaveTariffPeriod(ctx, item)
	if errors.Is(err, domain.ErrConflict) {
		return item, domain.ValidationErrors{{Field: "name", Message: "Такой период уже существует"}}
	}
	if err != nil {
		return item, err
	}
	r.record(ctx, actor.ID, actionFor(item.ID), "tariff_period", saved.ID, ip)
	return saved, nil
}

func (r *References) DeleteTariffPeriod(
	ctx context.Context,
	actor domain.User,
	id, ip string,
) error {
	if !actor.Role.IsAdmin() {
		return domain.ErrForbidden
	}
	if err := r.repository.DeleteTariffPeriod(ctx, id); err != nil {
		if errors.Is(err, domain.ErrValidation) {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Период используется в тарифах. Сначала измените связанные тарифы.",
			}}
		}
		return err
	}
	r.record(ctx, actor.ID, "delete", "tariff_period", id, ip)
	return nil
}

func (r *References) record(ctx context.Context, actorID, action, entity, id, ip string) {
	_ = r.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actorID, Action: action, Entity: entity, EntityID: id,
		IP: ip, CreatedAt: r.clock.Now(),
	})
}

func validateReference(name string, sortOrder int) domain.ValidationErrors {
	var validation domain.ValidationErrors
	if name == "" || len([]rune(name)) > 120 {
		validation = append(validation, domain.FieldError{Field: "name", Message: "Введите название до 120 символов"})
	}
	if sortOrder < 0 || sortOrder > 10000 {
		validation = append(validation, domain.FieldError{Field: "sort_order", Message: "Значение от 0 до 10000"})
	}
	return validation
}

func appendCurrentCity(
	ctx context.Context,
	repository ports.ReferenceRepository,
	items []domain.City,
	currentID string,
) ([]domain.City, error) {
	if currentID == "" || containsCity(items, currentID) {
		return items, nil
	}
	current, err := repository.CityByID(ctx, currentID)
	if err != nil {
		return nil, err
	}
	items = append(items, current)
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].SortOrder == items[j].SortOrder {
			return items[i].Name < items[j].Name
		}
		return items[i].SortOrder < items[j].SortOrder
	})
	return items, nil
}

func containsCity(items []domain.City, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}

func containsTariffPeriod(items []domain.TariffPeriod, id string) bool {
	for _, item := range items {
		if item.ID == id {
			return true
		}
	}
	return false
}
