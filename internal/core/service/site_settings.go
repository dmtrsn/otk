package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"net/url"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

const (
	DefaultSiteLogoURL             = "/static/img/logo.svg"
	DefaultSiteFaviconURL          = "/static/img/favicon.svg"
	DefaultBrandShortName          = "ОТК"
	DefaultBrandFullName           = "Объединенная транспортная карта"
	DefaultSupportPhone            = "8 929 707-61-38"
	DefaultSupportEmail            = "info@s-otk.ru"
	DefaultSupportText             = "Ежедневно 08:00–20:00"
	DefaultFooterCompanyName       = "ООО «Объединённая транспортная карта»"
	DefaultFooterDescription       = "Единый оператор бесконтактной оплаты проезда в Самаре и Самарской области."
	DefaultFooterAddress           = "Самара, ул. Крупской, д. 1"
	DefaultHomeCardBackgroundColor = "#0B73B6"
	DefaultHomeCardBackgroundStyle = "gradient"
	DefaultHomeCardBackgroundMode  = "cover"
)

type SiteSettings struct {
	repository ports.SiteSettingsRepository
	audit      ports.AuditRepository
	clock      ports.Clock
}

func NewSiteSettings(
	repository ports.SiteSettingsRepository,
	audit ports.AuditRepository,
	clock ports.Clock,
) *SiteSettings {
	return &SiteSettings{repository: repository, audit: audit, clock: clock}
}

// Settings returns the persisted CMS values. A missing singleton row keeps the
// logo empty and supplies the previous public contact values for safe recovery.
func (s *SiteSettings) Settings(
	ctx context.Context,
	actor domain.User,
) (domain.SiteSettings, error) {
	if !actor.Role.IsAdmin() {
		return domain.SiteSettings{}, domain.ErrForbidden
	}
	settings, err := s.repository.SiteSettings(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return defaultSiteSettings(), nil
	}
	settings = withDefaultSiteContent(settings)
	return settings, err
}

// Branding resolves persisted settings into safe values for shared layout
// rendering. It always returns the built-in brand as its value on lookup or
// validation failure; callers may log the accompanying error.
func (s *SiteSettings) Branding(ctx context.Context) (domain.SiteBranding, error) {
	settings, err := s.repository.SiteSettings(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return DefaultSiteBranding(), nil
	}
	if err != nil {
		return DefaultSiteBranding(), err
	}
	settings = withDefaultSiteContent(settings)
	branding, validation := siteBranding(settings)
	if len(validation) != 0 {
		return DefaultSiteBranding(), validation
	}
	return branding, nil
}

// Public resolves the singleton into safe values shared by public templates.
// Invalid or unavailable persisted data falls back to code-owned values.
func (s *SiteSettings) Public(
	ctx context.Context,
) (domain.SiteBranding, domain.SiteContacts, domain.SiteFooter, domain.HomeTransportCardSettings, error) {
	settings, err := s.repository.SiteSettings(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return DefaultSiteBranding(), DefaultSiteContacts(), DefaultSiteFooter(), DefaultHomeTransportCard(), nil
	}
	if err != nil {
		return DefaultSiteBranding(), DefaultSiteContacts(), DefaultSiteFooter(), DefaultHomeTransportCard(), err
	}
	settings = withDefaultSiteContent(settings)
	branding, validation := siteBranding(settings)
	if len(validation) != 0 {
		branding = DefaultSiteBranding()
	}
	contacts, contactValidation := siteContacts(settings)
	validation = append(validation, contactValidation...)
	if len(contactValidation) != 0 {
		contacts = DefaultSiteContacts()
	}
	footer, footerValidation := siteFooter(settings)
	validation = append(validation, footerValidation...)
	if len(footerValidation) != 0 {
		footer = DefaultSiteFooter()
	}
	homeCard, homeCardValidation := normalizeHomeTransportCard(settings.HomeTransportCard)
	homeCard.UpdatedAt = settings.UpdatedAt
	validation = append(validation, homeCardValidation...)
	if len(homeCardValidation) != 0 {
		homeCard = DefaultHomeTransportCard()
		homeCard.UpdatedAt = settings.UpdatedAt
	}
	if len(validation) != 0 {
		return branding, contacts, footer, homeCard, validation
	}
	return branding, contacts, footer, homeCard, nil
}

// SupportRecipient supplies the configured support mailbox to the feedback
// service while retaining a safe address during settings lookup failures.
func (s *SiteSettings) SupportRecipient(ctx context.Context) string {
	_, contacts, _, _, _ := s.Public(ctx)
	return contacts.SupportEmail
}

func (s *SiteSettings) Save(
	ctx context.Context,
	actor domain.User,
	settings domain.SiteSettings,
	ip string,
) (domain.SiteSettings, error) {
	if !actor.Role.IsAdmin() {
		return settings, domain.ErrForbidden
	}
	settings.LogoURL = strings.TrimSpace(settings.LogoURL)
	settings.BrandShortName = strings.TrimSpace(settings.BrandShortName)
	settings.BrandFullName = strings.TrimSpace(settings.BrandFullName)
	settings.SupportPhone = strings.TrimSpace(settings.SupportPhone)
	settings.SupportEmail = strings.ToLower(strings.TrimSpace(settings.SupportEmail))
	settings.SupportText = strings.TrimSpace(settings.SupportText)
	settings.FooterCompanyName = strings.TrimSpace(settings.FooterCompanyName)
	settings.FooterDescription = strings.TrimSpace(settings.FooterDescription)
	settings.FooterAddress = strings.TrimSpace(settings.FooterAddress)
	settings = withDefaultSiteContent(settings)
	homeCard, homeCardValidation := normalizeHomeTransportCard(settings.HomeTransportCard)
	settings.HomeTransportCard = homeCard
	_, brandingValidation := siteBranding(settings)
	_, contactValidation := siteContacts(settings)
	_, footerValidation := siteFooter(settings)
	validation := append(brandingValidation, contactValidation...)
	validation = append(validation, footerValidation...)
	validation = append(validation, homeCardValidation...)
	if len(validation) > 0 {
		return settings, validation
	}
	settings.UpdatedBy = actor.ID
	saved, err := s.repository.SaveSiteSettings(ctx, settings)
	if err != nil {
		return settings, err
	}
	logoState := "default"
	if saved.LogoURL != "" {
		logoState = "configured"
	}
	_ = s.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID: actor.ID, Action: "update", Entity: "site_settings", EntityID: "singleton",
		Metadata: map[string]string{"logo": logoState, "brand_names": "updated", "support_contacts": "updated", "footer_content": "updated", "home_transport_card": "updated"},
		IP:       ip, CreatedAt: s.clock.Now(),
	})
	return saved, nil
}

func DefaultSiteBranding() domain.SiteBranding {
	return domain.SiteBranding{
		LogoURL: DefaultSiteLogoURL, FaviconURL: DefaultSiteFaviconURL,
		FaviconMIME: "image/svg+xml",
		ShortName:   DefaultBrandShortName, FullName: DefaultBrandFullName,
	}
}

func DefaultSiteContacts() domain.SiteContacts {
	return domain.SiteContacts{
		SupportPhone: DefaultSupportPhone,
		PhoneDial:    phoneDial(DefaultSupportPhone),
		SupportEmail: DefaultSupportEmail,
		SupportText:  DefaultSupportText,
	}
}

func DefaultSiteFooter() domain.SiteFooter {
	return domain.SiteFooter{
		CompanyName: DefaultFooterCompanyName,
		Description: DefaultFooterDescription,
		Address:     DefaultFooterAddress,
	}
}

// DefaultHomeTransportCard reproduces the homepage's established decorative
// card. It never contains or substitutes data from an authenticated account.
func DefaultHomeTransportCard() domain.HomeTransportCardSettings {
	return domain.HomeTransportCardSettings{
		Configured:          true,
		BackgroundColor:     DefaultHomeCardBackgroundColor,
		BackgroundStyle:     DefaultHomeCardBackgroundStyle,
		BackgroundImageMode: DefaultHomeCardBackgroundMode,
		Brand: domain.HomeTransportCardLabel{
			Enabled: true, Text: "ОТК", Color: "#FFFFFF",
		},
		Title: domain.HomeTransportCardLabel{
			Enabled: true, Text: "Транспортная карта", Color: "#BDD5E5",
		},
		Number: domain.HomeTransportCardLabel{
			Enabled: true, Text: "•••• •••• 4382", Color: "#FFFFFF",
		},
		Region: domain.HomeTransportCardLabel{
			Enabled: true, Text: "Самарская область", Color: "#BDD5E5",
		},
		Ticket: domain.HomeTransportCardLabel{
			Enabled: true, Text: "Единый билет", Color: "#BDD5E5",
		},
	}
}

func defaultSiteSettings() domain.SiteSettings {
	return domain.SiteSettings{
		BrandShortName:    DefaultBrandShortName,
		BrandFullName:     DefaultBrandFullName,
		SupportPhone:      DefaultSupportPhone,
		SupportEmail:      DefaultSupportEmail,
		SupportText:       DefaultSupportText,
		FooterCompanyName: DefaultFooterCompanyName,
		FooterDescription: DefaultFooterDescription,
		FooterAddress:     DefaultFooterAddress,
		HomeTransportCard: DefaultHomeTransportCard(),
	}
}

func withDefaultSiteContent(settings domain.SiteSettings) domain.SiteSettings {
	defaults := defaultSiteSettings()
	if strings.TrimSpace(settings.BrandShortName) == "" {
		settings.BrandShortName = defaults.BrandShortName
	}
	if strings.TrimSpace(settings.BrandFullName) == "" {
		settings.BrandFullName = defaults.BrandFullName
	}
	if strings.TrimSpace(settings.SupportPhone) == "" {
		settings.SupportPhone = defaults.SupportPhone
	}
	if strings.TrimSpace(settings.SupportEmail) == "" {
		settings.SupportEmail = defaults.SupportEmail
	}
	if strings.TrimSpace(settings.SupportText) == "" {
		settings.SupportText = defaults.SupportText
	}
	if strings.TrimSpace(settings.FooterCompanyName) == "" {
		settings.FooterCompanyName = defaults.FooterCompanyName
	}
	if strings.TrimSpace(settings.FooterDescription) == "" {
		settings.FooterDescription = defaults.FooterDescription
	}
	if strings.TrimSpace(settings.FooterAddress) == "" {
		settings.FooterAddress = defaults.FooterAddress
	}
	if !settings.HomeTransportCard.Configured {
		settings.HomeTransportCard = defaults.HomeTransportCard
	}
	return settings
}

func normalizeHomeTransportCard(card domain.HomeTransportCardSettings) (domain.HomeTransportCardSettings, domain.ValidationErrors) {
	card.Configured = true
	card.BackgroundColor = strings.ToUpper(strings.TrimSpace(card.BackgroundColor))
	card.BackgroundStyle = strings.ToLower(strings.TrimSpace(card.BackgroundStyle))
	card.BackgroundImageURL = strings.TrimSpace(card.BackgroundImageURL)
	card.BackgroundImageMode = strings.ToLower(strings.TrimSpace(card.BackgroundImageMode))
	card.IconURL = strings.TrimSpace(card.IconURL)
	var validation domain.ValidationErrors
	if !holidayThemeHexColor.MatchString(card.BackgroundColor) {
		validation = append(validation, domain.FieldError{
			Field: "home_card_background_color", Message: "Введите цвет в формате #RRGGBB",
		})
	}
	if card.BackgroundStyle != "gradient" && card.BackgroundStyle != "solid" {
		validation = append(validation, domain.FieldError{
			Field: "home_card_background_style", Message: "Выберите фирменный градиент или сплошной цвет",
		})
	}
	if card.BackgroundImageMode != "cover" && card.BackgroundImageMode != "contain" {
		validation = append(validation, domain.FieldError{
			Field: "home_card_background_image_mode", Message: "Выберите режим «Заполнить» или «Вместить»",
		})
	}
	for _, image := range []struct {
		field string
		value string
	}{
		{"home_card_background_image_url", card.BackgroundImageURL},
		{"home_card_icon_url", card.IconURL},
	} {
		if image.value != "" && (len(image.value) > 2000 || !safeCatalogURL(image.value) || rasterImageMIMEType(image.value) == "") {
			validation = append(validation, domain.FieldError{
				Field: image.field, Message: "Укажите внутренний путь или HTTPS-адрес изображения PNG, JPG, WebP или GIF",
			})
		}
	}
	labels := []struct {
		prefix  string
		label   *domain.HomeTransportCardLabel
		maximum int
	}{
		{"home_card_brand", &card.Brand, 60},
		{"home_card_title", &card.Title, 80},
		{"home_card_number", &card.Number, 60},
		{"home_card_region", &card.Region, 80},
		{"home_card_ticket", &card.Ticket, 80},
	}
	for _, item := range labels {
		item.label.Text = strings.TrimSpace(item.label.Text)
		item.label.Color = strings.ToUpper(strings.TrimSpace(item.label.Color))
		if item.label.Text == "" || !utf8.ValidString(item.label.Text) ||
			len([]rune(item.label.Text)) > item.maximum || containsDisallowedControl(item.label.Text, false) {
			validation = append(validation, domain.FieldError{
				Field: item.prefix + "_text", Message: fmt.Sprintf("Введите обычный текст до %d символов", item.maximum),
			})
		}
		if !holidayThemeHexColor.MatchString(item.label.Color) {
			validation = append(validation, domain.FieldError{
				Field: item.prefix + "_color", Message: "Введите цвет в формате #RRGGBB",
			})
		}
	}
	return card, validation
}

// ValidateHomeTransportCardPreview applies the same normalization used for a
// persisted mutation without writing anything. The admin stylesheet preview
// uses it so user-supplied CSS values never bypass service validation.
func ValidateHomeTransportCardPreview(card domain.HomeTransportCardSettings) (domain.HomeTransportCardSettings, error) {
	card, validation := normalizeHomeTransportCard(card)
	if len(validation) != 0 {
		return card, validation
	}
	return card, nil
}

func siteContacts(settings domain.SiteSettings) (domain.SiteContacts, domain.ValidationErrors) {
	phone := strings.TrimSpace(settings.SupportPhone)
	email := strings.ToLower(strings.TrimSpace(settings.SupportEmail))
	text := strings.TrimSpace(settings.SupportText)
	var validation domain.ValidationErrors
	if !validPhone(phone) {
		validation = append(validation, domain.FieldError{
			Field: "support_phone", Message: "Укажите телефон из 7–15 цифр",
		})
	}
	address, err := mail.ParseAddress(email)
	if err != nil || !strings.EqualFold(address.Address, email) || len(email) > 254 {
		validation = append(validation, domain.FieldError{
			Field: "support_email", Message: "Проверьте электронную почту",
		})
	}
	if text == "" || len([]rune(text)) > 500 {
		validation = append(validation, domain.FieldError{
			Field: "support_text", Message: "Введите информацию о поддержке до 500 символов",
		})
	}
	return domain.SiteContacts{
		SupportPhone: phone, PhoneDial: phoneDial(phone),
		SupportEmail: email, SupportText: text,
	}, validation
}

func siteFooter(settings domain.SiteSettings) (domain.SiteFooter, domain.ValidationErrors) {
	footer := domain.SiteFooter{
		CompanyName: strings.TrimSpace(settings.FooterCompanyName),
		Description: strings.TrimSpace(settings.FooterDescription),
		Address:     strings.TrimSpace(settings.FooterAddress),
	}
	var validation domain.ValidationErrors
	for _, field := range []struct {
		name    string
		value   string
		maximum int
		message string
	}{
		{"footer_company_name", footer.CompanyName, 300, "Введите юридическое наименование до 300 символов"},
		{"footer_description", footer.Description, 600, "Введите описание компании до 600 символов"},
		{"footer_address", footer.Address, 500, "Введите адрес до 500 символов"},
	} {
		if field.value == "" || len([]rune(field.value)) > field.maximum {
			validation = append(validation, domain.FieldError{Field: field.name, Message: field.message})
		}
	}
	return footer, validation
}

func validPhone(value string) bool {
	if value == "" || len([]rune(value)) > 80 {
		return false
	}
	digits := 0
	for _, character := range value {
		if character >= '0' && character <= '9' {
			digits++
			continue
		}
		if unicode.IsSpace(character) || strings.ContainsRune("+()-.–—", character) {
			continue
		}
		return false
	}
	return digits >= 7 && digits <= 15
}

func phoneDial(value string) string {
	var digits strings.Builder
	for _, character := range value {
		if character >= '0' && character <= '9' {
			digits.WriteRune(character)
		}
	}
	result := digits.String()
	if len(result) == 11 && strings.HasPrefix(result, "8") {
		return "+7" + result[1:]
	}
	if strings.HasPrefix(strings.TrimSpace(value), "+") {
		return "+" + result
	}
	return result
}

// PhoneDial returns a normalized dial string only for a valid display phone.
func PhoneDial(value string) (string, bool) {
	if !validPhone(strings.TrimSpace(value)) {
		return "", false
	}
	return phoneDial(value), true
}

func siteBranding(settings domain.SiteSettings) (domain.SiteBranding, domain.ValidationErrors) {
	logoURL := strings.TrimSpace(settings.LogoURL)
	branding := DefaultSiteBranding()
	branding.ShortName = strings.TrimSpace(settings.BrandShortName)
	branding.FullName = strings.TrimSpace(settings.BrandFullName)
	var validation domain.ValidationErrors
	if logoURL != "" {
		if len(logoURL) > 2000 || !safeCatalogURL(logoURL) {
			validation = append(validation, domain.FieldError{
				Field: "logo_url", Message: "Укажите внутренний путь или HTTPS-адрес изображения",
			})
		} else if mimeType := logoMIMEType(logoURL); mimeType == "" {
			validation = append(validation, domain.FieldError{
				Field: "logo_url", Message: "Используйте SVG, PNG, JPG, WebP, GIF или ICO",
			})
		} else {
			branding.LogoURL = logoURL
			branding.FaviconURL = logoURL
			branding.FaviconMIME = mimeType
			branding.LogoConfigured = true
		}
	}
	for _, field := range []struct {
		name    string
		value   string
		maximum int
		message string
	}{
		{"brand_short_name", branding.ShortName, 100, "Введите краткое название до 100 символов"},
		{"brand_full_name", branding.FullName, 300, "Введите полное название до 300 символов"},
	} {
		if field.value == "" || len([]rune(field.value)) > field.maximum {
			validation = append(validation, domain.FieldError{Field: field.name, Message: field.message})
		}
	}
	return branding, validation
}

func logoMIMEType(value string) string {
	parsed, err := url.Parse(value)
	if err != nil {
		return ""
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	case ".ico":
		return "image/x-icon"
	default:
		return ""
	}
}

func rasterImageMIMEType(value string) string {
	parsed, err := url.Parse(value)
	if err != nil {
		return ""
	}
	switch strings.ToLower(path.Ext(parsed.Path)) {
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	case ".gif":
		return "image/gif"
	default:
		return ""
	}
}
