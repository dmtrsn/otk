package web

import (
	"bytes"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

func TestTemplatesParse(t *testing.T) {
	t.Parallel()
	if _, err := NewRenderer(); err != nil {
		t.Fatalf("NewRenderer() error = %v", err)
	}
}

func TestTemplatesExposeHolidayDecorationHooks(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	for page, view := range renderer.templates {
		for _, hook := range []string{
			"holiday-header-decoration",
			"holiday-footer-decoration",
			"holiday-home-decoration",
		} {
			if view.Lookup(hook) == nil {
				t.Errorf("template %s does not expose %s", page, hook)
			}
		}
	}
}

func TestTemplatesExecute(t *testing.T) {
	t.Parallel()
	renderer, err := NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	user := domain.User{ID: "user-1", Login: "admin", Role: domain.RoleAdmin, Active: true}
	page := domain.Page{ID: "page-1", Slug: "about", Title: "О компании", BodyHTML: "<p>Текст</p>", Published: true}
	news := domain.NewsItem{
		ID: "news-1", Slug: "news", Title: "Новость", Excerpt: "Анонс",
		BodyHTML: "<p>Текст</p>", Published: true, PublishedAt: now,
	}
	card := domain.TransportCard{
		ID: "card-1", UserID: user.ID, MaskedNumber: "•••• 1234",
		Name: "Карта", City: "Самара", BalanceKopeks: 10000, LastSyncedAt: now,
	}
	payment := domain.Payment{
		ID: "payment-1", UserID: user.ID, CardID: card.ID,
		AmountKopeks: 50000, Status: domain.PaymentPaid, CreatedAt: now,
	}
	data := ViewData{
		Title: "ОТК", Description: "Описание", Canonical: "https://example.test",
		Year: now.Year(), CSRF: "token", User: &user,
		Form: map[string]string{}, Errors: map[string]string{},
		Page: page, EditPage: page, EditNews: news,
		Home: domain.HomeContent{
			Page: page, News: []domain.NewsItem{news},
			FAQs:         []domain.FAQ{{Question: "Вопрос?", Answer: "Ответ."}},
			CardProducts: []domain.CardProduct{{Name: "Карта", City: "Самара"}},
		},
		NewsPage:   domain.NewsPage{Items: []domain.NewsItem{news}, Page: 1, TotalPages: 1},
		NewsItem:   news,
		Categories: []domain.NewsCategory{{ID: "category-1", Slug: "company", Name: "Компания"}},
		FAQs:       []domain.FAQ{{Question: "Вопрос?", Answer: "Ответ."}},
		Documents:  []domain.Document{{Title: "Документ", FileURL: "/rules", FileType: "HTML"}},
		Offices:    []domain.Office{{City: "Самара", Name: "Офис", Address: "Адрес"}},
		Products:   []domain.CardProduct{{Name: "Карта", City: "Самара"}},
		Tariffs:    []domain.Tariff{{Name: "Тариф", City: "Самара", PriceKopeks: 4000}},
		Cities:     []string{"Самара"},
		Receipt:    &domain.Receipt{Number: "1", AmountKopeks: 4000, PaidAt: now},
		Account: domain.AccountOverview{
			Cards:    []domain.TransportCard{card},
			Trips:    map[string][]domain.Trip{card.ID: {{Route: "24", OccurredAt: now}}},
			Payments: []domain.Payment{payment},
		},
		Admin: domain.AdminOverview{
			Pages: []domain.Page{page}, News: []domain.NewsItem{news},
			Users: []domain.User{user},
			Feedback: []domain.Feedback{{
				Topic: "Тема", Message: "Текст", Status: domain.FeedbackNew,
			}},
			FeedbackView: "open",
			FeedbackCounts: domain.FeedbackCounts{Total: 2, New: 1, InProgress: 1, Mine: 1},
			AuditEntries: []domain.AuditEntry{{
				Action: "update", Entity: "page", ActorLogin: "admin",
				Metadata: map[string]string{"slug": "about"}, CreatedAt: now,
			}},
		},
		AdminUser: domain.AdminUserDetail{
			User: user,
			Summary: domain.UserAuditSummary{
				TotalActions: 3, LoginCount: 1, LastLoginAt: now, LastActionAt: now,
			},
			AuditEntries: []domain.AuditEntry{{
				Action: "login", Entity: "session", CreatedAt: now,
			}},
			Cards: []domain.TransportCard{card},
			Payments: []domain.Payment{payment},
			Transactions: []domain.CardTransaction{{
				Kind: domain.TxKindTopUp, ID: payment.ID, CardID: card.ID,
				CardMask: card.MaskedNumber, CardName: card.Name,
				AmountKopeks: payment.AmountKopeks, Status: payment.Status,
				Title: "Пополнение", OccurredAt: now,
			}, {
				Kind: domain.TxKindTrip, ID: "trip-1", CardID: card.ID,
				CardMask: card.MaskedNumber, CardName: card.Name,
				AmountKopeks: 3500, Title: "24", Detail: "Автобус",
				OccurredAt: now,
			}},
			PaidTotal: payment.AmountKopeks, SpentTotal: 3500,
			PaymentCount: 1, TripCount: 1,
			TxPage: 1, TxTotalPages: 1, TxTotal: 2,
			AuditPage: 1, AuditTotalPages: 1, AuditTotal: 1,
		},
		AdminSection: "home",
		AuthMode:     "register",
	}
	for name, view := range renderer.templates {
		name, view := name, view
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var output bytes.Buffer
			if err := view.ExecuteTemplate(&output, "layout", data); err != nil {
				t.Fatalf("execute %s: %v", name, err)
			}
			if output.Len() == 0 {
				t.Fatalf("execute %s returned empty output", name)
			}
		})
	}
}

func TestFormatMoney(t *testing.T) {
	t.Parallel()
	tests := map[int64]string{
		0:       "0 ₽",
		4000:    "40 ₽",
		123456:  "1 234,56 ₽",
		-999900: "−9 999 ₽",
	}
	for value, expected := range tests {
		if actual := formatMoney(value); actual != expected {
			t.Errorf("formatMoney(%d) = %q, want %q", value, actual, expected)
		}
	}
}
