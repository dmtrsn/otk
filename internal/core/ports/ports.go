package ports

import (
	"context"
	"io"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

type UserRepository interface {
	CreateUser(context.Context, domain.User) (domain.User, error)
	UserByLoginOrEmail(context.Context, string) (domain.User, error)
	UserByID(context.Context, string) (domain.User, error)
	ListUsers(context.Context, int) ([]domain.User, error)
	CountUsers(context.Context, domain.UserListFilter) (int, error)
	ListUsersPage(context.Context, domain.UserListFilter, int, int) ([]domain.User, error)
	SetUserActive(context.Context, string, bool) error
	SoftDeleteUser(context.Context, string, time.Time) error
	EnsureAdmin(context.Context, domain.User) error
}

type SessionRepository interface {
	CreateSession(context.Context, domain.Session) error
	UserBySession(context.Context, []byte, time.Time) (domain.User, error)
	DeleteSession(context.Context, []byte) error
	DeleteUserSessions(context.Context, string) error
	PruneSessions(context.Context, time.Time) error
}

type ContentRepository interface {
	PageBySlug(context.Context, string, bool) (domain.Page, error)
	PageByID(context.Context, string) (domain.Page, error)
	ListPages(context.Context) ([]domain.Page, error)
	SavePage(context.Context, domain.Page) (domain.Page, error)
	DeletePage(context.Context, string) error

	ListNews(context.Context, int, int, string, bool) ([]domain.NewsItem, int, error)
	NewsBySlug(context.Context, string, bool) (domain.NewsItem, error)
	NewsByID(context.Context, string) (domain.NewsItem, error)
	SaveNews(context.Context, domain.NewsItem) (domain.NewsItem, error)
	DeleteNews(context.Context, string) error
	ListNewsCategories(context.Context) ([]domain.NewsCategory, error)

	ListFAQs(context.Context, bool) ([]domain.FAQ, error)
	FAQByID(context.Context, string) (domain.FAQ, error)
	SaveFAQ(context.Context, domain.FAQ) (domain.FAQ, error)
	DeleteFAQ(context.Context, string) error
	ListDocuments(context.Context, bool) ([]domain.Document, error)
	DocumentByID(context.Context, string) (domain.Document, error)
	SaveDocument(context.Context, domain.Document) (domain.Document, error)
	DeleteDocument(context.Context, string) error
	ListOffices(context.Context) ([]domain.Office, error)
	OfficeByID(context.Context, string) (domain.Office, error)
	SaveOffice(context.Context, domain.Office) (domain.Office, error)
	DeleteOffice(context.Context, string) error
	ListCardProducts(context.Context, string) ([]domain.CardProduct, error)
	ListAllCardProducts(context.Context) ([]domain.CardProduct, error)
	CardProductByID(context.Context, string) (domain.CardProduct, error)
	SaveCardProduct(context.Context, domain.CardProduct) (domain.CardProduct, error)
	DeleteCardProduct(context.Context, string) error
	ListTariffs(context.Context, string) ([]domain.Tariff, error)
	ListAllTariffs(context.Context) ([]domain.Tariff, error)
	TariffByID(context.Context, string) (domain.Tariff, error)
	SaveTariff(context.Context, domain.Tariff) (domain.Tariff, error)
	DeleteTariff(context.Context, string) error
}

type ReferenceRepository interface {
	ListCities(context.Context, bool) ([]domain.City, error)
	CityByID(context.Context, string) (domain.City, error)
	SaveCity(context.Context, domain.City) (domain.City, error)
	DeleteCity(context.Context, string) error

	ListTariffPeriods(context.Context, bool) ([]domain.TariffPeriod, error)
	TariffPeriodByID(context.Context, string) (domain.TariffPeriod, error)
	SaveTariffPeriod(context.Context, domain.TariffPeriod) (domain.TariffPeriod, error)
	DeleteTariffPeriod(context.Context, string) error
}

type NavigationRepository interface {
	ListNavigationItems(context.Context) ([]domain.NavigationItem, error)
	NavigationItemByID(context.Context, string) (domain.NavigationItem, error)
	SaveNavigationItem(context.Context, domain.NavigationItem) (domain.NavigationItem, error)
	DeleteNavigationItem(context.Context, string) error
	ReorderNavigationItems(context.Context, string, []string) error
	NavigationPageReferences
}

// NavigationPageReferences is the narrow cross-domain query used only to
// prevent deletion of Page content that Navigation Items still reference.
type NavigationPageReferences interface {
	NavigationReferenceCount(context.Context, string) (int, error)
}

type SupportRepository interface {
	CreateFeedback(context.Context, domain.Feedback) (domain.Feedback, error)
	ListFeedback(context.Context, domain.FeedbackFilter) ([]domain.Feedback, error)
	CountFeedback(context.Context, string) (domain.FeedbackCounts, error)
	FeedbackByID(context.Context, string) (domain.Feedback, error)
	UpdateFeedback(context.Context, string, domain.FeedbackStatus, string, time.Time) error
}

type CardRepository interface {
	CreateCard(context.Context, domain.TransportCard) (domain.TransportCard, error)
	CardsByUser(context.Context, string) ([]domain.TransportCard, error)
	CardByID(context.Context, string) (domain.TransportCard, error)
	DeleteCard(context.Context, string, string) error
	UpdateCardSnapshot(context.Context, string, int64, time.Time) error
}

type PaymentRepository interface {
	CreatePayment(context.Context, domain.Payment) (domain.Payment, error)
	PaymentByID(context.Context, string) (domain.Payment, error)
	PaymentsByUser(context.Context, string, int) ([]domain.Payment, error)
	SetPaymentProvider(context.Context, string, string, string) error
	SetPaymentStatus(context.Context, string, domain.PaymentStatus, string, *time.Time) error
}

type AuditRepository interface {
	AppendAudit(context.Context, domain.AuditEntry) error
	ListAudit(context.Context, int) ([]domain.AuditEntry, error)
	CountAudit(context.Context, domain.AuditListFilter) (int, error)
	ListAuditPage(context.Context, domain.AuditListFilter, int, int) ([]domain.AuditEntry, error)
	ListAuditByActor(context.Context, string, int, string, bool) ([]domain.AuditEntry, error)
	ListAuditActionsByActor(context.Context, string) ([]string, error)
	AuditSummaryByActor(context.Context, string) (domain.UserAuditSummary, error)
}

type HolidayThemeRepository interface {
	HolidayThemeState(context.Context) (domain.HolidayThemeState, error)
	HolidayThemeConfig(context.Context, domain.HolidayThemeKey) (domain.HolidayThemeConfig, error)
	ListHolidayThemeConfigs(context.Context) ([]domain.HolidayThemeConfig, error)
	SaveHolidayTheme(context.Context, domain.HolidayThemeState, domain.HolidayThemeConfig) (domain.HolidayThemeState, error)
}

type HealthRepository interface {
	Ping(context.Context) error
}

type PasswordHasher interface {
	Hash(string) (string, error)
	Compare(string, string) error
}

type SessionTokens interface {
	New() (raw string, hash []byte, err error)
	Hash(string) []byte
}

type CardCipher interface {
	Encrypt(string) ([]byte, error)
	Decrypt([]byte) (string, error)
	Fingerprint(string) []byte
}

type HTMLSanitizer interface {
	Sanitize(string) string
}

type Message struct {
	To      string
	Subject string
	Text    string
	HTML    string
}

type Mailer interface {
	Send(context.Context, Message) error
}

type PaymentRequest struct {
	OrderID      string
	AmountKopeks int64
	Description  string
	ReturnURL    string
	FailURL      string
	ClientEmail  string
}

type PaymentResult struct {
	ProviderID string
	PaymentURL string
}

type PaymentGateway interface {
	CreatePayment(context.Context, PaymentRequest) (PaymentResult, error)
	PaymentStatus(context.Context, string) (domain.PaymentStatus, error)
}

type CardSnapshot struct {
	BalanceKopeks int64
	Trips         []domain.Trip
}

type TransportGateway interface {
	ValidateCard(context.Context, string) error
	CardSnapshot(context.Context, string, time.Time, time.Time) (CardSnapshot, error)
	ApplyTopUp(context.Context, string, int64, string) error
	FindReceipt(context.Context, string, string) (domain.Receipt, error)
}

type UploadFile struct {
	Name        string
	ContentType string
	Size        int64
	Reader      io.Reader
}

type FileStorage interface {
	Save(context.Context, UploadFile) (domain.Upload, error)
	List(context.Context) ([]domain.Upload, error)
	Delete(context.Context, string) error
}

type UploadRepository interface {
	SaveUpload(context.Context, domain.Upload) (domain.Upload, error)
	ListUploads(context.Context) ([]domain.Upload, error)
}

type SiteSettingsRepository interface {
	SiteSettings(context.Context) (domain.SiteSettings, error)
	SaveSiteSettings(context.Context, domain.SiteSettings) (domain.SiteSettings, error)
}

type Clock interface {
	Now() time.Time
}
