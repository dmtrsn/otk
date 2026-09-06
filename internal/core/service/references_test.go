package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

func TestReferenceDirectoriesAreAdministratorManaged(t *testing.T) {
	t.Parallel()
	repository := &referenceRepositoryFake{
		cities:  []domain.City{{ID: "city-1", Name: "Самара", Enabled: true, SortOrder: 10}},
		periods: []domain.TariffPeriod{{ID: "period-1", Name: "за поездку", Enabled: true, SortOrder: 10}},
	}
	audit := &catalogAuditFake{}
	references := NewReferences(repository, audit, catalogTestClock{})
	admin := domain.User{ID: "admin-1", Role: domain.RoleAdmin}

	city, err := references.SaveCity(context.Background(), admin, domain.City{
		Name: "  Кинель  ", Enabled: true, SortOrder: 60,
	}, "198.51.100.8")
	if err != nil {
		t.Fatalf("SaveCity() error = %v", err)
	}
	if city.Name != "Кинель" || repository.savedCity.Name != "Кинель" {
		t.Fatalf("saved city = %#v", city)
	}
	period, err := references.SaveTariffPeriod(context.Background(), admin, domain.TariffPeriod{
		Name: "  сутки  ", Enabled: true, SortOrder: 20,
	}, "198.51.100.8")
	if err != nil {
		t.Fatalf("SaveTariffPeriod() error = %v", err)
	}
	if period.Name != "сутки" || repository.savedPeriod.Name != "сутки" {
		t.Fatalf("saved period = %#v", period)
	}
	if len(audit.entries) != 2 || audit.entries[0].Entity != "city" || audit.entries[1].Entity != "tariff_period" {
		t.Fatalf("audit entries = %#v", audit.entries)
	}

	editor := domain.User{Role: domain.RoleEditor}
	if _, err := references.AdminCities(context.Background(), editor); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("AdminCities(editor) error = %v, want forbidden", err)
	}
	if _, err := references.SaveCity(context.Background(), editor, domain.City{Name: "Сызрань"}, ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("SaveCity(editor) error = %v, want forbidden", err)
	}
}

func TestReferenceOptionsKeepOnlyCurrentDisabledValue(t *testing.T) {
	t.Parallel()
	repository := &referenceRepositoryFake{
		cities: []domain.City{
			{ID: "city-active", Name: "Самара", Enabled: true, SortOrder: 10},
			{ID: "city-disabled", Name: "Архивный город", Enabled: false, SortOrder: 20},
		},
		periods: []domain.TariffPeriod{
			{ID: "period-active", Name: "за поездку", Enabled: true, SortOrder: 10},
			{ID: "period-disabled", Name: "старый период", Enabled: false, SortOrder: 20},
		},
	}
	references := NewReferences(repository, &catalogAuditFake{}, catalogTestClock{})
	editor := domain.User{Role: domain.RoleEditor}

	cities, err := references.CityOptions(context.Background(), editor, "")
	if err != nil || len(cities) != 1 || cities[0].ID != "city-active" {
		t.Fatalf("new CityOptions() = %#v, %v", cities, err)
	}
	cities, err = references.CityOptions(context.Background(), editor, "city-disabled")
	if err != nil || len(cities) != 2 || !containsCity(cities, "city-disabled") {
		t.Fatalf("edit CityOptions() = %#v, %v", cities, err)
	}
	periods, err := references.TariffPeriodOptions(context.Background(), editor, "period-disabled")
	if err != nil || len(periods) != 2 || !containsTariffPeriod(periods, "period-disabled") {
		t.Fatalf("edit TariffPeriodOptions() = %#v, %v", periods, err)
	}
}

func TestDeletingReferencedDirectoriesReturnsClearValidation(t *testing.T) {
	t.Parallel()
	repository := &referenceRepositoryFake{
		deleteCityErr:   domain.ErrValidation,
		deletePeriodErr: domain.ErrValidation,
	}
	references := NewReferences(repository, &catalogAuditFake{}, catalogTestClock{})
	admin := domain.User{Role: domain.RoleAdmin}

	if err := references.DeleteCity(context.Background(), admin, "city-1", ""); !catalogValidationContains(err, "_form") ||
		!stringsContainsValidation(err, "вид") {
		t.Fatalf("DeleteCity() error = %v", err)
	}
	if err := references.DeleteTariffPeriod(context.Background(), admin, "period-1", ""); !catalogValidationContains(err, "_form") ||
		!stringsContainsValidation(err, "тариф") {
		t.Fatalf("DeleteTariffPeriod() error = %v", err)
	}
}

func stringsContainsValidation(err error, fragment string) bool {
	validation, ok := err.(domain.ValidationErrors)
	if !ok {
		return false
	}
	for _, item := range validation {
		if strings.Contains(item.Message, fragment) {
			return true
		}
	}
	return false
}

type referenceRepositoryFake struct {
	ports.ReferenceRepository
	cities          []domain.City
	periods         []domain.TariffPeriod
	savedCity       domain.City
	savedPeriod     domain.TariffPeriod
	deleteCityErr   error
	deletePeriodErr error
}

func (r *referenceRepositoryFake) ListCities(_ context.Context, includeDisabled bool) ([]domain.City, error) {
	items := make([]domain.City, 0, len(r.cities))
	for _, item := range r.cities {
		if includeDisabled || item.Enabled {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *referenceRepositoryFake) CityByID(_ context.Context, id string) (domain.City, error) {
	for _, item := range r.cities {
		if item.ID == id {
			return item, nil
		}
	}
	return domain.City{}, domain.ErrNotFound
}

func (r *referenceRepositoryFake) SaveCity(_ context.Context, item domain.City) (domain.City, error) {
	if item.ID == "" {
		item.ID = "city-new"
	}
	r.savedCity = item
	return item, nil
}

func (r *referenceRepositoryFake) DeleteCity(context.Context, string) error {
	return r.deleteCityErr
}

func (r *referenceRepositoryFake) ListTariffPeriods(_ context.Context, includeDisabled bool) ([]domain.TariffPeriod, error) {
	items := make([]domain.TariffPeriod, 0, len(r.periods))
	for _, item := range r.periods {
		if includeDisabled || item.Enabled {
			items = append(items, item)
		}
	}
	return items, nil
}

func (r *referenceRepositoryFake) TariffPeriodByID(_ context.Context, id string) (domain.TariffPeriod, error) {
	for _, item := range r.periods {
		if item.ID == id {
			return item, nil
		}
	}
	return domain.TariffPeriod{}, domain.ErrNotFound
}

func (r *referenceRepositoryFake) SaveTariffPeriod(_ context.Context, item domain.TariffPeriod) (domain.TariffPeriod, error) {
	if item.ID == "" {
		item.ID = "period-new"
	}
	r.savedPeriod = item
	return item, nil
}

func (r *referenceRepositoryFake) DeleteTariffPeriod(context.Context, string) error {
	return r.deletePeriodErr
}
