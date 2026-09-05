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
	catalog := NewCatalog(repository, audit, security.HTMLCleaner{}, catalogTestClock{})
	actor := domain.User{ID: "editor-1", Role: domain.RoleEditor}

	product, err := catalog.SaveCardProduct(context.Background(), actor, domain.CardProduct{
		City: "Самара", Slug: "regular-card", Name: "Обычная карта", Audience: "Для поездок",
		Description: `<h2 onclick="alert(1)">Описание</h2><p><strong>Безопасный</strong> текст <script>alert(1)</script><a href="/cards">ссылка</a></p><img src="/uploads/card.jpg" data-size="50" onerror="alert(1)">`,
		Accent:      "green", ImageURL: "/uploads/2026/09/regular-card.jpg", Published: true,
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
		City: "Самара", Name: "Поездка", Description: `<p><em>Выгодный</em> тариф <img src="javascript:alert(1)"></p>`,
		PriceKopeks: 4000, Period: "за поездку", Published: true,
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
	catalog := NewCatalog(repository, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})
	actor := domain.User{ID: "editor-1", Role: domain.RoleEditor}

	saved, err := catalog.SaveOffice(context.Background(), actor, domain.Office{
		City: " Самара ", Name: " Главный офис ", Address: " ул. Крупской, 1 ",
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
			test.office.City, test.office.Name, test.office.Address = "Самара", "Офис", "Адрес"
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
	catalog := NewCatalog(repository, &catalogAuditFake{}, security.HTMLCleaner{}, catalogTestClock{})

	_, err := catalog.SaveCardProduct(context.Background(), domain.User{Role: domain.RoleEditor}, domain.CardProduct{
		City: "Самара", Slug: "unsafe-card", Name: "Карта", Accent: "blue",
		ImageURL: "javascript:alert(1)",
	}, "")
	if !catalogValidationContains(err, "image_url") {
		t.Fatalf("SaveCardProduct() error = %v, want image_url validation", err)
	}
	if repository.cardSaves != 0 {
		t.Fatalf("SaveCardProduct() repository calls = %d, want 0", repository.cardSaves)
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
	card        domain.CardProduct
	cardSaves   int
	tariffSaves int
	officeSaves int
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
