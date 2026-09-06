package service

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
	"github.com/sotk/site/internal/platform/security"
)

func TestCatalogSanitizesRichDescriptionsAndPersistsCardImage(t *testing.T) {
	t.Parallel()
	repository := &catalogRepositoryFake{}
	audit := &catalogAuditFake{}
	catalog := NewCatalog(repository, repository, audit, security.HTMLCleaner{}, catalogTestClock{})
	actor := domain.User{ID: "editor-1", Role: domain.RoleEditor}

	product, err := catalog.SaveCardProduct(context.Background(), actor, domain.CardProduct{
		CityID: "city-1", Slug: "regular-card", Name: "Обычная карта", Audience: "Для поездок",
		Description: `<h2 onclick="alert(1)">Описание</h2><p><strong>Безопасный</strong> текст <script>alert(1)</script><a href="/cards">ссылка</a></p><img src="/uploads/card.jpg" data-size="50" onerror="alert(1)">`,
		ImageURL:    "/uploads/2026/09/regular-card.jpg", Published: true,
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("SaveCardProduct() error = %v", err)
	}
	if product.ImageURL != "/uploads/2026/09/regular-card.jpg" || repository.card.ImageURL != product.ImageURL {
		t.Fatalf("saved image URL = %q, repository = %q", product.ImageURL, repository.card.ImageURL)
	}
	for _, forbidden := range []string{"<script", "onclick", "onerror", "alert(1)"} {
		if strings.Contains(product.Description, forbidden) {
			t.Fatalf("sanitized card description retained %q: %q", forbidden, product.Description)
		}
	}
	for _, required := range []string{`<h2>Описание</h2>`, `<strong>Безопасный</strong>`, `href="/cards"`, `data-size="50"`} {
		if !strings.Contains(product.Description, required) {
			t.Fatalf("sanitized card description removed %q: %q", required, product.Description)
		}
	}

	tariff, err := catalog.SaveTariff(context.Background(), actor, domain.Tariff{
		CityID: "city-1", Name: "Поездка", Description: `<p><em>Выгодный</em> тариф <img src="javascript:alert(1)"></p>`,
		PriceKopeks: 4000, PeriodID: "period-1", Published: true,
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("SaveTariff() error = %v", err)
	}
	if strings.Contains(tariff.Description, "javascript:") || !strings.Contains(tariff.Description, "<em>Выгодный</em>") {
		t.Fatalf("sanitized tariff description = %q", tariff.Description)
	}
	if len(audit.entries) != 2 || audit.entries[0].Entity != "card_product" || audit.entries[1].Entity != "tariff" {
		t.Fatalf("audit entries = %#v", audit.entries)
	}
}

func TestCatalogValidatesAndNormalizesOfficeContactAndCoordinates(t *testing.T) {
	t.Parallel()
	repository := &catalogRepositoryFake{}
	catalog := NewCatalog(repository, repository, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})
	actor := domain.User{ID: "editor-1", Role: domain.RoleEditor}

	saved, err := catalog.SaveOffice(context.Background(), actor, domain.Office{
		CityID: "city-1", Name: " Главный офис ", Address: " ул. Крупской, 1 ",
		Phone: " +7 (846) 207-31-68 ", Email: " HELP@EXAMPLE.TEST ",
		WorkingTime: " Пн–Пт 09:00–18:00 ", Latitude: 53.1851, Longitude: 50.0867,
	}, "198.51.100.9")
	if err != nil {
		t.Fatalf("SaveOffice() error = %v", err)
	}
	if saved.City != "Самара" || saved.Phone != "+7 (846) 207-31-68" ||
		saved.Email != "help@example.test" || repository.officeSaves != 1 {
		t.Fatalf("saved office = %#v, calls = %d", saved, repository.officeSaves)
	}

	invalid := []struct {
		name      string
		office    domain.Office
		wantField string
	}{
		{name: "phone", office: domain.Office{Phone: "call-me", Latitude: 1, Longitude: 1}, wantField: "phone"},
		{name: "not a number", office: domain.Office{Latitude: math.NaN(), Longitude: 1}, wantField: "latitude"},
		{name: "infinity", office: domain.Office{Latitude: 1, Longitude: math.Inf(1)}, wantField: "longitude"},
		{name: "missing point", office: domain.Office{}, wantField: "latitude"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			test.office.CityID, test.office.Name, test.office.Address = "city-1", "Офис", "Адрес"
			_, err := catalog.SaveOffice(context.Background(), actor, test.office, "")
			if !catalogValidationContains(err, test.wantField) {
				t.Fatalf("SaveOffice() error = %v, want %s validation", err, test.wantField)
			}
		})
	}
	if repository.officeSaves != 1 {
		t.Fatalf("invalid office saves reached repository; calls = %d", repository.officeSaves)
	}
}

func TestCatalogRejectsUnsafeCardImageURL(t *testing.T) {
	t.Parallel()
	repository := &catalogRepositoryFake{}
	catalog := NewCatalog(repository, repository, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})

	_, err := catalog.SaveCardProduct(context.Background(), domain.User{Role: domain.RoleEditor}, domain.CardProduct{
		CityID: "city-1", Slug: "unsafe-card", Name: "Карта",
		ImageURL: "javascript:alert(1)",
	}, "")
	if !catalogValidationContains(err, "image_url") {
		t.Fatalf("SaveCardProduct() error = %v, want image_url validation", err)
	}
	if repository.cardSaves != 0 {
		t.Fatalf("SaveCardProduct() repository calls = %d, want 0", repository.cardSaves)
	}
}

func TestCatalogUsesSharedReferencesAndEnforcesDisabledSelections(t *testing.T) {
	t.Parallel()
	repository := &catalogRepositoryFake{
		cities: map[string]domain.City{
			"city-active":   {ID: "city-active", Name: "Самара", Enabled: true},
			"city-disabled": {ID: "city-disabled", Name: "Архивный город", Enabled: false},
		},
		periods: map[string]domain.TariffPeriod{
			"period-active":   {ID: "period-active", Name: "за поездку", Enabled: true},
			"period-disabled": {ID: "period-disabled", Name: "старый период", Enabled: false},
		},
	}
	catalog := NewCatalog(repository, repository, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})
	editor := domain.User{Role: domain.RoleEditor}

	if _, err := catalog.SaveCardProduct(context.Background(), editor, domain.CardProduct{
		CityID: "city-active", Slug: "card", Name: "Карта",
	}, ""); err != nil {
		t.Fatalf("SaveCardProduct() error = %v", err)
	}
	if _, err := catalog.SaveOffice(context.Background(), editor, domain.Office{
		CityID: "city-active", Name: "Офис", Address: "Адрес", Latitude: 1, Longitude: 1,
	}, ""); err != nil {
		t.Fatalf("SaveOffice() error = %v", err)
	}
	if _, err := catalog.SaveTariff(context.Background(), editor, domain.Tariff{
		CityID: "city-active", PeriodID: "period-active", Name: "Тариф", PriceKopeks: 4000,
	}, ""); err != nil {
		t.Fatalf("SaveTariff() error = %v", err)
	}
	if len(repository.cityLookups) != 3 {
		t.Fatalf("shared CityByID lookup count = %d, want card, office, and tariff", len(repository.cityLookups))
	}
	for _, id := range repository.cityLookups {
		if id != "city-active" {
			t.Fatalf("shared CityByID lookup = %q", id)
		}
	}

	if _, err := catalog.SaveCardProduct(context.Background(), editor, domain.CardProduct{
		CityID: "city-disabled", Slug: "disabled-card", Name: "Карта",
	}, ""); !catalogValidationContains(err, "city_id") {
		t.Fatalf("new disabled city error = %v", err)
	}
	if _, err := catalog.SaveTariff(context.Background(), editor, domain.Tariff{
		CityID: "city-active", PeriodID: "period-disabled", Name: "Тариф", PriceKopeks: 4000,
	}, ""); !catalogValidationContains(err, "period_id") {
		t.Fatalf("new disabled period error = %v", err)
	}
	if _, err := catalog.SaveOffice(context.Background(), editor, domain.Office{
		CityID: "missing", Name: "Офис", Address: "Адрес", Latitude: 1, Longitude: 1,
	}, ""); !catalogValidationContains(err, "city_id") {
		t.Fatalf("missing city error = %v", err)
	}

	repository.existingCard = domain.CardProduct{ID: "card-existing", CityID: "city-disabled"}
	if _, err := catalog.SaveCardProduct(context.Background(), editor, domain.CardProduct{
		ID: "card-existing", CityID: "city-disabled", Slug: "existing-card", Name: "Карта",
	}, ""); err != nil {
		t.Fatalf("existing disabled city was not preserved: %v", err)
	}
	repository.existingTariff = domain.Tariff{
		ID: "tariff-existing", CityID: "city-active", PeriodID: "period-disabled",
	}
	if _, err := catalog.SaveTariff(context.Background(), editor, domain.Tariff{
		ID: "tariff-existing", CityID: "city-active", PeriodID: "period-disabled",
		Name: "Старый тариф", PriceKopeks: 4000,
	}, ""); err != nil {
		t.Fatalf("existing disabled period was not preserved: %v", err)
	}
}

func TestContentSanitizesCatalogDescriptionsForPublicRendering(t *testing.T) {
	t.Parallel()
	repository := catalogContentRepositoryFake{
		products: []domain.CardProduct{{Description: `<p onclick="alert(1)">Карта <strong>ОТК</strong><script>alert(1)</script></p>`}},
		tariffs:  []domain.Tariff{{Description: `Тариф <img src="javascript:alert(1)"><u>безопасный</u>`}},
	}
	content := NewContent(repository, nil, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})

	products, err := content.CardProducts(context.Background(), "Самара")
	if err != nil {
		t.Fatalf("CardProducts() error = %v", err)
	}
	if strings.Contains(products[0].Description, "alert(1)") || !strings.Contains(products[0].Description, "<strong>ОТК</strong>") {
		t.Fatalf("public card description = %q", products[0].Description)
	}

	tariffs, err := content.Tariffs(context.Background(), "Самара")
	if err != nil {
		t.Fatalf("Tariffs() error = %v", err)
	}
	if strings.Contains(tariffs[0].Description, "javascript:") || !strings.Contains(tariffs[0].Description, "<u>безопасный</u>") {
		t.Fatalf("public tariff description = %q", tariffs[0].Description)
	}
}

func catalogValidationContains(err error, field string) bool {
	validation, ok := err.(domain.ValidationErrors)
	if !ok {
		return false
	}
	for _, item := range validation {
		if item.Field == field {
			return true
		}
	}
	return false
}

type catalogRepositoryFake struct {
	ports.ContentRepository
	ports.ReferenceRepository
	card           domain.CardProduct
	cardSaves      int
	tariffSaves    int
	officeSaves    int
	cities         map[string]domain.City
	periods        map[string]domain.TariffPeriod
	cityLookups    []string
	existingCard   domain.CardProduct
	existingTariff domain.Tariff
}

func (r *catalogRepositoryFake) CityByID(_ context.Context, id string) (domain.City, error) {
	r.cityLookups = append(r.cityLookups, id)
	if r.cities != nil {
		item, ok := r.cities[id]
		if !ok {
			return domain.City{}, domain.ErrNotFound
		}
		return item, nil
	}
	if id != "city-1" {
		return domain.City{}, domain.ErrNotFound
	}
	return domain.City{ID: id, Name: "Самара", Enabled: true}, nil
}

func (r *catalogRepositoryFake) TariffPeriodByID(_ context.Context, id string) (domain.TariffPeriod, error) {
	if r.periods != nil {
		item, ok := r.periods[id]
		if !ok {
			return domain.TariffPeriod{}, domain.ErrNotFound
		}
		return item, nil
	}
	if id != "period-1" {
		return domain.TariffPeriod{}, domain.ErrNotFound
	}
	return domain.TariffPeriod{ID: id, Name: "за поездку", Enabled: true}, nil
}

func (r *catalogRepositoryFake) CardProductByID(_ context.Context, id string) (domain.CardProduct, error) {
	if r.existingCard.ID == id {
		return r.existingCard, nil
	}
	return domain.CardProduct{}, domain.ErrNotFound
}

func (r *catalogRepositoryFake) TariffByID(_ context.Context, id string) (domain.Tariff, error) {
	if r.existingTariff.ID == id {
		return r.existingTariff, nil
	}
	return domain.Tariff{}, domain.ErrNotFound
}

func (r *catalogRepositoryFake) SaveOffice(_ context.Context, item domain.Office) (domain.Office, error) {
	r.officeSaves++
	if item.ID == "" {
		item.ID = "office-1"
	}
	return item, nil
}

func (r *catalogRepositoryFake) SaveCardProduct(_ context.Context, item domain.CardProduct) (domain.CardProduct, error) {
	r.cardSaves++
	if item.ID == "" {
		item.ID = "card-1"
	}
	r.card = item
	return item, nil
}

func (r *catalogRepositoryFake) SaveTariff(_ context.Context, item domain.Tariff) (domain.Tariff, error) {
	r.tariffSaves++
	if item.ID == "" {
		item.ID = "tariff-1"
	}
	return item, nil
}

type catalogContentRepositoryFake struct {
	ports.ContentRepository
	products []domain.CardProduct
	tariffs  []domain.Tariff
}

func (r catalogContentRepositoryFake) ListCardProducts(context.Context, string) ([]domain.CardProduct, error) {
	return append([]domain.CardProduct(nil), r.products...), nil
}

func (r catalogContentRepositoryFake) ListTariffs(context.Context, string) ([]domain.Tariff, error) {
	return append([]domain.Tariff(nil), r.tariffs...), nil
}

type catalogAuditFake struct {
	ports.AuditRepository
	entries []domain.AuditEntry
}

func (a *catalogAuditFake) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

type catalogTestClock struct{}

func (catalogTestClock) Now() time.Time {
	return time.Date(2026, time.September, 4, 12, 0, 0, 0, time.UTC)
}
