package domain

import (
	"encoding/json"
	"time"
)

type Role string

const (
	RoleUser   Role = "user"
	RoleEditor Role = "editor"
	RoleAdmin  Role = "admin"
)

func (r Role) CanEdit() bool {
	return r == RoleEditor || r == RoleAdmin
}

func (r Role) IsAdmin() bool {
	return r == RoleAdmin
}

type User struct {
	ID           string
	Login        string
	Email        string
	PasswordHash string
	Role         Role
	Active       bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

type UserListFilter struct {
	Search  string
	Deleted bool
}

type Session struct {
	TokenHash []byte
	UserID    string
	ExpiresAt time.Time
	CreatedAt time.Time
	IP        string
	UserAgent string
}

type Page struct {
	ID       string
	Slug     string
	Title    string
	Lead     string
	BodyHTML string
	// ParentSlug, InMenu, and MenuOrder are retained legacy fields. Page
	// administration and public header rendering no longer use them;
	// NavigationItem owns all header structure and ordering.
	ParentSlug string
	InMenu     bool
	MenuOrder  int
	Published  bool
	MetaTitle  string
	MetaDesc   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type NavigationTargetType string

const (
	NavigationTargetPage      NavigationTargetType = "page"
	NavigationTargetCustomURL NavigationTargetType = "custom_url"
	NavigationTargetNone      NavigationTargetType = "none"
)

// NavigationItem is independent from Page content. PageTitle and PageSlug are
// read-only joined values used for administration and URL resolution; PageID
// is the persisted reference and the Page slug is never copied into navigation.
type NavigationItem struct {
	ID            string
	Label         string
	TargetType    NavigationTargetType
	PageID        string
	PageTitle     string
	PageSlug      string
	PagePublished bool
	CustomURL     string
	ParentID      string
	SortOrder     int
	Enabled       bool
	OpenNewTab    bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type NewsCategory struct {
	ID   string
	Slug string
	Name string
}

type NewsItem struct {
	ID           string
	CategoryID   string
	CategorySlug string
	CategoryName string
	Slug         string
	Title        string
	Excerpt      string
	BodyHTML     string
	CoverURL     string
	Published    bool
	PublishedAt  time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type FAQ struct {
	ID        string
	Question  string
	Answer    string
	SortOrder int
	Published bool
}

type Document struct {
	ID          string
	Title       string
	Description string
	FileURL     string
	FileType    string
	FileSize    int64
	SortOrder   int
	Published   bool
	UpdatedAt   time.Time
}

// City is the single catalog location directory shared by card products,
// tariffs, and offices. Catalog models retain the joined City display name so
// public and administrator templates never need to resolve references.
type City struct {
	ID        string
	Name      string
	Enabled   bool
	SortOrder int
}

type TariffPeriod struct {
	ID        string
	Name      string
	Enabled   bool
	SortOrder int
}

type Office struct {
	ID          string
	CityID      string
	City        string
	Name        string
	Address     string
	Phone       string
	Email       string
	WorkingTime string
	Latitude    float64
	Longitude   float64
	SortOrder   int
}

type CardProduct struct {
	ID          string
	CityID      string
	City        string
	Slug        string
	Name        string
	Audience    string
	Description string
	ImageURL    string
	SortOrder   int
	Published   bool
}

type Tariff struct {
	ID          string
	CityID      string
	City        string
	Name        string
	Description string
	PriceKopeks int64
	PeriodID    string
	Period      string
	SortOrder   int
	Published   bool
}

type TransportCard struct {
	ID                string
	UserID            string
	EncryptedNumber   []byte
	NumberFingerprint []byte
	MaskedNumber      string
	Name              string
	City              string
	BalanceKopeks     int64
	CreatedAt         time.Time
	LastSyncedAt      time.Time
}

type Trip struct {
	ID           string
	CardID       string
	Route        string
	Vehicle      string
	AmountKopeks int64
	OccurredAt   time.Time
}

type PaymentStatus string

const (
	PaymentPending   PaymentStatus = "pending"
	PaymentPaid      PaymentStatus = "paid"
	PaymentFailed    PaymentStatus = "failed"
	PaymentCancelled PaymentStatus = "cancelled"
)

type Payment struct {
	ID                string
	UserID            string
	CardID            string
	AmountKopeks      int64
	Status            PaymentStatus
	Provider          string
	ProviderPaymentID string
	PaymentURL        string
	FailureReason     string
	CreatedAt         time.Time
	UpdatedAt         time.Time
	PaidAt            *time.Time
}

type FeedbackStatus string

const (
	FeedbackNew        FeedbackStatus = "new"
	FeedbackInProgress FeedbackStatus = "in_progress"
	FeedbackClosed     FeedbackStatus = "closed"
)

type Feedback struct {
	ID              string
	Name            string
	Email           string
	Phone           string
	Topic           string
	Message         string
	Status          FeedbackStatus
	AssignedToID    string
	AssignedToLogin string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type FeedbackFilter struct {
	Status     FeedbackStatus
	AssignedTo string
	OpenOnly   bool
	Limit      int
}

type FeedbackCounts struct {
	Total      int
	New        int
	InProgress int
	Closed     int
	Mine       int
}

func (c FeedbackCounts) Open() int {
	return c.New + c.InProgress
}

type Receipt struct {
	Number       string
	PaymentID    string
	TicketNumber string
	AmountKopeks int64
	PaidAt       time.Time
	Description  string
	FiscalURL    string
}

type AuditEntry struct {
	ID         int64
	ActorID    string
	ActorLogin string
	Action     string
	Entity     string
	EntityID   string
	Metadata   map[string]string
	IP         string
	CreatedAt  time.Time
}

// AuditListFilter contains the database-ready boundaries for the global audit
// log. From is inclusive and To is exclusive, which makes a selected calendar
// end date include its entire local day.
type AuditListFilter struct {
	From      time.Time
	To        time.Time
	Ascending bool
}

type UserAuditSummary struct {
	TotalActions int
	LoginCount   int
	LastActionAt time.Time
	LastLoginAt  time.Time
}

const (
	TxKindTopUp = "topup"
	TxKindTrip  = "trip"
)

type CardTransaction struct {
	Kind         string
	ID           string
	CardID       string
	CardMask     string
	CardName     string
	AmountKopeks int64
	Status       PaymentStatus
	Title        string
	Detail       string
	Provider     string
	OccurredAt   time.Time
}

type AdminUserDetail struct {
	User            User
	Summary         UserAuditSummary
	AuditEntries    []AuditEntry
	AuditActions    []string
	AuditAction     string
	AuditOrder      string
	AuditPage       int
	AuditTotalPages int
	AuditTotal      int
	Cards           []TransportCard
	Payments        []Payment
	Transactions    []CardTransaction
	TxKind          string
	TxCardID        string
	TxOrder         string
	TxID            string
	TxFrom          string
	TxTo            string
	TxPage          int
	TxTotalPages    int
	TxTotal         int
	PaidTotal       int64
	SpentTotal      int64
	PaymentCount    int
	TripCount       int
}

type Upload struct {
	ID            string
	URL           string
	Title         string
	Name          string
	MIMEType      string
	Size          int64
	UploaderID    string
	UploaderLogin string
	CreatedAt     time.Time
}

// SiteSettings is the small, persisted singleton used for editorial settings
// that apply to the whole site. Infrastructure configuration remains outside
// this model.
type SiteSettings struct {
	LogoURL           string
	BrandShortName    string
	BrandFullName     string
	SupportPhone      string
	SupportEmail      string
	SupportText       string
	FooterCompanyName string
	FooterDescription string
	FooterAddress     string
	HomeTransportCard HomeTransportCardSettings
	UpdatedBy         string
	UpdatedAt         time.Time
}

// HomeTransportCardSettings is the typed visual configuration for the
// decorative transport-card composition on the public homepage. It is
// intentionally separate from a user's persisted TransportCard records.
type HomeTransportCardSettings struct {
	Configured          bool
	BackgroundColor     string
	BackgroundStyle     string
	BackgroundImageURL  string
	BackgroundImageMode string
	IconURL             string
	Brand               HomeTransportCardLabel
	Title               HomeTransportCardLabel
	Number              HomeTransportCardLabel
	Region              HomeTransportCardLabel
	Ticket              HomeTransportCardLabel
	UpdatedAt           time.Time
}

// HomeTransportCardLabel keeps every fixed decorative inscription on the
// homepage card on the same enabled/text/color contract.
type HomeTransportCardLabel struct {
	Enabled bool
	Text    string
	Color   string
}

// SiteBranding contains validated, render-ready global visual branding values.
// LogoURL is always populated with either the configured asset or the built-in logo.
type SiteBranding struct {
	LogoURL        string
	FaviconURL     string
	FaviconMIME    string
	LogoConfigured bool
	ShortName      string
	FullName       string
}

// SiteContacts contains validated, render-ready global support details. The
// displayed phone remains editorial text while PhoneDial is safe for tel: links.
type SiteContacts struct {
	SupportPhone string
	PhoneDial    string
	SupportEmail string
	SupportText  string
}

// SiteFooter contains validated, render-ready organization information for
// the shared footer. Phone and email intentionally remain SiteContacts values.
type SiteFooter struct {
	CompanyName string
	Description string
	Address     string
}

type NewsPage struct {
	Items      []NewsItem
	Page       int
	TotalPages int
	Category   string
}

type HomeContent struct {
	Page         Page
	News         []NewsItem
	FAQs         []FAQ
	CardProducts []CardProduct
}

type AccountOverview struct {
	Cards    []TransportCard
	Trips    map[string][]Trip
	Payments []Payment
}

type AdminOverview struct {
	Pages           []Page
	News            []NewsItem
	FAQs            []FAQ
	Documents       []Document
	Offices         []Office
	CardProducts    []CardProduct
	Tariffs         []Tariff
	Users           []User
	UserSearch      string
	UserView        string
	UserDeleted     bool
	UserPage        int
	UserTotalPages  int
	UserTotal       int
	UserFirstPage   int
	UserLastPage    int
	UserPrevious    int
	UserNext        int
	Feedback        []Feedback
	FeedbackView    string
	FeedbackCounts  FeedbackCounts
	AuditEntries    []AuditEntry
	AuditOrder      string
	AuditFrom       string
	AuditTo         string
	AuditPage       int
	AuditTotalPages int
	AuditTotal      int
	AuditFirstPage  int
	AuditLastPage   int
	AuditPrevious   int
	AuditNext       int
	Uploads         []Upload
}

type HolidayThemeKey string

const (
	HolidayThemeNewYear          HolidayThemeKey = "new-year"
	HolidayThemeSpring           HolidayThemeKey = "spring"
	HolidayThemeDefendersDay     HolidayThemeKey = "defenders-day"
	HolidayThemeWomensDay        HolidayThemeKey = "womens-day"
	HolidayThemeVictoryDay       HolidayThemeKey = "victory-day"
	HolidayThemeRussiaDay        HolidayThemeKey = "russia-day"
	HolidayThemeKnowledgeDay     HolidayThemeKey = "knowledge-day"
	HolidayThemeNationalUnityDay HolidayThemeKey = "national-unity-day"
)

type HolidayThemeState struct {
	Enabled        bool
	ActiveThemeKey HolidayThemeKey
	UpdatedBy      string
	UpdatedAt      time.Time
}

// HolidayThemeConfig is the persisted, untrusted configuration shape. The
// service validates and normalizes its JSON-backed values before exposing them
// to callers that could render a public theme.
type HolidayThemeConfig struct {
	ThemeKey      HolidayThemeKey
	GreetingTitle string
	GreetingText  string
	Palette       map[string]string
	EffectConfig  map[string]json.RawMessage
	UpdatedBy     string
	UpdatedAt     time.Time
}

type HolidayThemePalette struct {
	Primary          string
	PrimaryDark      string
	Accent           string
	AccentSoft       string
	HeroBackground   string
	FooterBackground string
	Surface          string
	Text             string
}

type HolidayThemeIntensity string

const (
	HolidayThemeIntensityLow    HolidayThemeIntensity = "low"
	HolidayThemeIntensityMedium HolidayThemeIntensity = "medium"
)

type HolidayThemeEffects struct {
	Enabled   bool
	Intensity HolidayThemeIntensity
}

type NewYearHolidayThemeOptions struct {
	SnowDensity  int
	LightTwinkle bool
}

type SpringHolidayThemeOptions struct {
	PetalCount      int
	PetalDrift      bool
	BotanicalGrowth bool
}

// ActiveHolidayTheme is the validated configuration consumed by public
// rendering. It intentionally contains no raw JSON, CSS, HTML, template names,
// or placement data.
type ActiveHolidayTheme struct {
	Key           HolidayThemeKey
	GreetingTitle string
	GreetingText  string
	Palette       HolidayThemePalette
	Effects       HolidayThemeEffects
	NewYear       *NewYearHolidayThemeOptions
	Spring        *SpringHolidayThemeOptions
	UpdatedAt     time.Time
}

type HolidayThemeDefinition struct {
	Key  HolidayThemeKey
	Name string
}

type HolidayThemeConfiguration struct {
	Definition  HolidayThemeDefinition
	Theme       ActiveHolidayTheme
	NeedsRepair bool
}

type HolidayThemeSettings struct {
	State  HolidayThemeState
	Themes []HolidayThemeConfiguration
}

// HolidayThemeUpdate is the core-service input used by the admin form. Palette
// and effect values are validated against the selected code-defined theme
// before persistence.
type HolidayThemeUpdate struct {
	Enabled       bool
	ThemeKey      HolidayThemeKey
	GreetingTitle string
	GreetingText  string
	Palette       map[string]string
	EffectConfig  map[string]json.RawMessage
}
