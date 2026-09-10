package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/sotk/site/internal/core/domain"
	"github.com/sotk/site/internal/core/ports"
)

const holidayThemeMinimumContrast = 4.5

var holidayThemeHexColor = regexp.MustCompile(`^#[0-9A-Fa-f]{6}$`)

var holidayThemeDefinitions = []holidayThemeDefinition{
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeNewYear,
			Name: "Новый год",
		},
		palette: domain.HolidayThemePalette{
			Primary:          "#0B3B60",
			PrimaryDark:      "#06243C",
			Accent:           "#C79A2B",
			AccentSoft:       "#F4E4B5",
			HeroBackground:   "#EAF3F8",
			FooterBackground: "#06243C",
			Surface:          "#FFFFFF",
			Text:             "#132235",
		},
		effectConfig: effectConfig(map[string]any{
			"effects_enabled": true,
			"intensity":       string(domain.HolidayThemeIntensityLow),
			"snow_density":    12,
			"light_twinkle":   true,
		}),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeSpring,
			Name: "Весна",
		},
		palette: domain.HolidayThemePalette{
			Primary:          "#2F6B46",
			PrimaryDark:      "#1E4930",
			Accent:           "#B64874",
			AccentSoft:       "#F6D9E4",
			HeroBackground:   "#F7F5EA",
			FooterBackground: "#1E4930",
			Surface:          "#FFFFFF",
			Text:             "#1D2A22",
		},
		effectConfig: effectConfig(map[string]any{
			"effects_enabled":  true,
			"intensity":        string(domain.HolidayThemeIntensityLow),
			"petal_count":      6,
			"petal_drift":      true,
			"botanical_growth": true,
		}),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeDefendersDay,
			Name: "День защитника Отечества",
		},
		greetingTitle: "С Днём защитника Отечества!",
		palette: domain.HolidayThemePalette{
			Primary:          "#28517A",
			PrimaryDark:      "#142F4C",
			Accent:           "#9A7432",
			AccentSoft:       "#DCE8F2",
			HeroBackground:   "#EEF3F8",
			FooterBackground: "#142F4C",
			Surface:          "#FFFFFF",
			Text:             "#17283A",
		},
		effectConfig: commonHolidayEffectConfig(true),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeWomensDay,
			Name: "Международный женский день",
		},
		greetingTitle: "С Международным женским днём!",
		palette: domain.HolidayThemePalette{
			Primary:          "#7A3558",
			PrimaryDark:      "#4E263F",
			Accent:           "#B94F79",
			AccentSoft:       "#F8DDE8",
			HeroBackground:   "#FFF6FA",
			FooterBackground: "#4E263F",
			Surface:          "#FFFFFF",
			Text:             "#2E2230",
		},
		effectConfig: commonHolidayEffectConfig(true),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeVictoryDay,
			Name: "День Победы",
		},
		greetingTitle: "С Днём Победы!",
		palette: domain.HolidayThemePalette{
			Primary:          "#8A292B",
			PrimaryDark:      "#4E1D1D",
			Accent:           "#9A6A24",
			AccentSoft:       "#F2E2C4",
			HeroBackground:   "#F8F1E6",
			FooterBackground: "#4E1D1D",
			Surface:          "#FFFFFF",
			Text:             "#2D2421",
		},
		effectConfig: commonHolidayEffectConfig(false),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeRussiaDay,
			Name: "День России",
		},
		greetingTitle: "С Днём России!",
		palette: domain.HolidayThemePalette{
			Primary:          "#2457A5",
			PrimaryDark:      "#173B73",
			Accent:           "#B72F3D",
			AccentSoft:       "#DFE8F5",
			HeroBackground:   "#F7F9FC",
			FooterBackground: "#173B73",
			Surface:          "#FFFFFF",
			Text:             "#17263B",
		},
		effectConfig: commonHolidayEffectConfig(true),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeKnowledgeDay,
			Name: "День знаний",
		},
		greetingTitle: "С Днём знаний!",
		palette: domain.HolidayThemePalette{
			Primary:          "#754512",
			PrimaryDark:      "#45290E",
			Accent:           "#B85B20",
			AccentSoft:       "#F7E3B4",
			HeroBackground:   "#FFF8E8",
			FooterBackground: "#45290E",
			Surface:          "#FFFFFF",
			Text:             "#302516",
		},
		effectConfig: commonHolidayEffectConfig(true),
	},
	{
		definition: domain.HolidayThemeDefinition{
			Key:  domain.HolidayThemeNationalUnityDay,
			Name: "День народного единства",
		},
		greetingTitle: "С Днём народного единства!",
		palette: domain.HolidayThemePalette{
			Primary:          "#30476D",
			PrimaryDark:      "#17263F",
			Accent:           "#A8493F",
			AccentSoft:       "#E9D9CB",
			HeroBackground:   "#F2EEE8",
			FooterBackground: "#17263F",
			Surface:          "#FFFFFF",
			Text:             "#25242A",
		},
		effectConfig: commonHolidayEffectConfig(true),
	},
}

type holidayThemeDefinition struct {
	definition    domain.HolidayThemeDefinition
	greetingTitle string
	palette       domain.HolidayThemePalette
	effectConfig  map[string]json.RawMessage
}

type HolidayThemes struct {
	repository ports.HolidayThemeRepository
	audit      ports.AuditRepository
	clock      ports.Clock
}

func NewHolidayThemes(
	repository ports.HolidayThemeRepository,
	audit ports.AuditRepository,
	clock ports.Clock,
) *HolidayThemes {
	return &HolidayThemes{repository: repository, audit: audit, clock: clock}
}

// Settings returns every code-supported theme with its saved configuration or
// registry defaults. It is intentionally admin-only because it exposes the
// global activation state and editable configuration.
func (s *HolidayThemes) Settings(
	ctx context.Context,
	actor domain.User,
) (domain.HolidayThemeSettings, error) {
	if !actor.Role.IsAdmin() {
		return domain.HolidayThemeSettings{}, domain.ErrForbidden
	}

	state, err := s.repository.HolidayThemeState(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		state = domain.HolidayThemeState{}
	} else if err != nil {
		return domain.HolidayThemeSettings{}, err
	}
	configs, err := s.repository.ListHolidayThemeConfigs(ctx)
	if err != nil {
		return domain.HolidayThemeSettings{}, err
	}
	saved := make(map[domain.HolidayThemeKey]domain.HolidayThemeConfig, len(configs))
	for _, config := range configs {
		saved[config.ThemeKey] = config
	}

	settings := domain.HolidayThemeSettings{
		State:  state,
		Themes: make([]domain.HolidayThemeConfiguration, 0, len(holidayThemeDefinitions)),
	}
	for _, definition := range holidayThemeDefinitions {
		config, ok := saved[definition.definition.Key]
		if !ok {
			config = definition.defaultConfig()
		}
		theme, validation := normalizeHolidayTheme(definition, config)
		needsRepair := len(validation) > 0
		if needsRepair {
			theme, validation = recoverHolidayThemeForAdmin(definition, config)
			if len(validation) > 0 {
				return domain.HolidayThemeSettings{}, validation
			}
		}
		settings.Themes = append(settings.Themes, domain.HolidayThemeConfiguration{
			Definition:  definition.definition,
			Theme:       theme,
			NeedsRepair: needsRepair,
		})
	}
	return settings, nil
}

// Active resolves only a validated, currently enabled theme. Unknown keys are
// treated as disabled so a database row can never select an implementation not
// present in the running binary.
func (s *HolidayThemes) Active(ctx context.Context) (domain.ActiveHolidayTheme, error) {
	state, err := s.repository.HolidayThemeState(ctx)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.ActiveHolidayTheme{}, nil
	}
	if err != nil {
		return domain.ActiveHolidayTheme{}, err
	}
	if !state.Enabled {
		return domain.ActiveHolidayTheme{}, nil
	}
	definition, ok := holidayThemeDefinitionByKey(state.ActiveThemeKey)
	if !ok {
		return domain.ActiveHolidayTheme{}, nil
	}

	config, err := s.repository.HolidayThemeConfig(ctx, state.ActiveThemeKey)
	if errors.Is(err, domain.ErrNotFound) {
		config = definition.defaultConfig()
	} else if err != nil {
		return domain.ActiveHolidayTheme{}, err
	}
	theme, validation := normalizeHolidayTheme(definition, config)
	if len(validation) > 0 {
		return domain.ActiveHolidayTheme{}, validation
	}
	theme.UpdatedAt = state.UpdatedAt
	return theme, nil
}

func (s *HolidayThemes) Save(
	ctx context.Context,
	actor domain.User,
	update domain.HolidayThemeUpdate,
	ip string,
) (domain.ActiveHolidayTheme, error) {
	if !actor.Role.IsAdmin() {
		return domain.ActiveHolidayTheme{}, domain.ErrForbidden
	}
	definition, ok := holidayThemeDefinitionByKey(update.ThemeKey)
	if !ok {
		return domain.ActiveHolidayTheme{}, domain.ValidationErrors{{
			Field: "theme", Message: "Выберите поддерживаемую праздничную тему",
		}}
	}

	config := domain.HolidayThemeConfig{
		ThemeKey:      update.ThemeKey,
		GreetingTitle: update.GreetingTitle,
		GreetingText:  update.GreetingText,
		Palette:       cloneStringMap(update.Palette),
		EffectConfig:  cloneRawMessageMap(update.EffectConfig),
		UpdatedBy:     actor.ID,
	}
	theme, validation := normalizeHolidayTheme(definition, config)
	if len(validation) > 0 {
		return domain.ActiveHolidayTheme{}, validation
	}

	state, err := s.repository.SaveHolidayTheme(ctx, domain.HolidayThemeState{
		Enabled:        update.Enabled,
		ActiveThemeKey: update.ThemeKey,
		UpdatedBy:      actor.ID,
	}, persistedHolidayThemeConfig(config, theme))
	if err != nil {
		return domain.ActiveHolidayTheme{}, err
	}
	theme.UpdatedAt = state.UpdatedAt
	_ = s.audit.AppendAudit(ctx, domain.AuditEntry{
		ActorID:  actor.ID,
		Action:   "update",
		Entity:   "holiday_theme",
		EntityID: string(update.ThemeKey),
		Metadata: map[string]string{
			"theme_key": string(update.ThemeKey),
			"enabled":   strconv.FormatBool(update.Enabled),
		},
		IP: ip, CreatedAt: s.clock.Now(),
	})
	return theme, nil
}

func (definition holidayThemeDefinition) defaultConfig() domain.HolidayThemeConfig {
	return domain.HolidayThemeConfig{
		ThemeKey:      definition.definition.Key,
		GreetingTitle: definition.greetingTitle,
		Palette:       paletteMap(definition.palette),
		EffectConfig:  cloneRawMessageMap(definition.effectConfig),
	}
}

func holidayThemeDefinitionByKey(key domain.HolidayThemeKey) (holidayThemeDefinition, bool) {
	for _, definition := range holidayThemeDefinitions {
		if definition.definition.Key == key {
			return definition, true
		}
	}
	return holidayThemeDefinition{}, false
}

func normalizeHolidayTheme(
	definition holidayThemeDefinition,
	config domain.HolidayThemeConfig,
) (domain.ActiveHolidayTheme, domain.ValidationErrors) {
	var validation domain.ValidationErrors
	if config.ThemeKey != definition.definition.Key {
		validation = append(validation, domain.FieldError{
			Field: "theme", Message: "Выберите поддерживаемую праздничную тему",
		})
	}
	title, titleValidation := normalizeHolidayGreeting(config.GreetingTitle, 160, false, "greeting_title")
	text, textValidation := normalizeHolidayGreeting(config.GreetingText, 500, true, "greeting_text")
	validation = append(validation, titleValidation...)
	validation = append(validation, textValidation...)

	palette, paletteValidation := normalizeHolidayPalette(config.Palette, definition.palette)
	validation = append(validation, paletteValidation...)
	effects, newYear, spring, effectsValidation := normalizeHolidayEffects(definition, config.EffectConfig)
	validation = append(validation, effectsValidation...)
	if len(validation) > 0 {
		return domain.ActiveHolidayTheme{}, validation
	}
	return domain.ActiveHolidayTheme{
		Key:           definition.definition.Key,
		GreetingTitle: title,
		GreetingText:  text,
		Palette:       palette,
		Effects:       effects,
		NewYear:       newYear,
		Spring:        spring,
		UpdatedAt:     config.UpdatedAt,
	}, nil
}

// recoverHolidayThemeForAdmin keeps the neutral admin recovery surface usable
// when a configuration saved by an older binary no longer passes current
// validation. Invalid sections fall back to code-owned defaults; valid greeting
// fields are retained so the administrator can repair, disable, and save.
func recoverHolidayThemeForAdmin(
	definition holidayThemeDefinition,
	config domain.HolidayThemeConfig,
) (domain.ActiveHolidayTheme, domain.ValidationErrors) {
	recovered, validation := normalizeHolidayTheme(definition, definition.defaultConfig())
	if len(validation) > 0 {
		return domain.ActiveHolidayTheme{}, validation
	}
	recovered.UpdatedAt = config.UpdatedAt

	if title, titleValidation := normalizeHolidayGreeting(config.GreetingTitle, 160, false, "greeting_title"); len(titleValidation) == 0 {
		recovered.GreetingTitle = title
	}
	if text, textValidation := normalizeHolidayGreeting(config.GreetingText, 500, true, "greeting_text"); len(textValidation) == 0 {
		recovered.GreetingText = text
	}
	if palette, paletteValidation := normalizeHolidayPalette(config.Palette, definition.palette); len(paletteValidation) == 0 {
		recovered.Palette = palette
	}
	if effects, newYear, spring, effectsValidation := normalizeHolidayEffects(definition, config.EffectConfig); len(effectsValidation) == 0 {
		recovered.Effects = effects
		recovered.NewYear = newYear
		recovered.Spring = spring
	}
	return recovered, nil
}

func normalizeHolidayGreeting(
	value string,
	limit int,
	multiline bool,
	field string,
) (string, domain.ValidationErrors) {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = strings.TrimSpace(value)
	if !utf8.ValidString(value) || containsDisallowedControl(value, multiline) {
		return value, domain.ValidationErrors{{
			Field: field, Message: "Разрешён только обычный текст",
		}}
	}
	if utf8.RuneCountInString(value) > limit {
		return value, domain.ValidationErrors{{
			Field: field, Message: fmt.Sprintf("Не более %d символов", limit),
		}}
	}
	return value, nil
}

func containsDisallowedControl(value string, multiline bool) bool {
	for _, runeValue := range value {
		if runeValue == '\n' && multiline {
			continue
		}
		if runeValue < 32 || runeValue == 127 {
			return true
		}
	}
	return false
}

func normalizeHolidayPalette(
	values map[string]string,
	defaults domain.HolidayThemePalette,
) (domain.HolidayThemePalette, domain.ValidationErrors) {
	palette := defaults
	var validation domain.ValidationErrors
	unknownKeys := make([]string, 0)
	for key := range values {
		if !isHolidayThemePaletteKey(key) {
			unknownKeys = append(unknownKeys, key)
		}
	}
	sort.Strings(unknownKeys)
	for _, key := range unknownKeys {
		validation = append(validation, domain.FieldError{
			Field: "palette." + key, Message: "Неизвестный цветовой параметр",
		})
	}
	for _, key := range holidayThemePaletteKeys() {
		value, ok := values[key]
		if !ok {
			continue
		}
		value = strings.ToUpper(strings.TrimSpace(value))
		if !holidayThemeHexColor.MatchString(value) {
			validation = append(validation, domain.FieldError{
				Field: "palette." + key, Message: "Введите цвет в формате #RRGGBB",
			})
			continue
		}
		setHolidayThemePaletteValue(&palette, key, value)
	}
	if len(validation) > 0 {
		return domain.HolidayThemePalette{}, validation
	}
	return palette, validateHolidayThemePaletteContrast(palette)
}

func holidayThemePaletteKeys() []string {
	return []string{
		"primary", "primary_dark", "accent", "accent_soft", "hero_background",
		"footer_background", "surface", "text",
	}
}

func isHolidayThemePaletteKey(key string) bool {
	for _, allowed := range holidayThemePaletteKeys() {
		if key == allowed {
			return true
		}
	}
	return false
}

func setHolidayThemePaletteValue(palette *domain.HolidayThemePalette, key, value string) {
	switch key {
	case "primary":
		palette.Primary = value
	case "primary_dark":
		palette.PrimaryDark = value
	case "accent":
		palette.Accent = value
	case "accent_soft":
		palette.AccentSoft = value
	case "hero_background":
		palette.HeroBackground = value
	case "footer_background":
		palette.FooterBackground = value
	case "surface":
		palette.Surface = value
	case "text":
		palette.Text = value
	}
}

func validateHolidayThemePaletteContrast(palette domain.HolidayThemePalette) domain.ValidationErrors {
	pairs := []struct {
		field      string
		foreground string
		background string
	}{
		{field: "palette.text", foreground: palette.Text, background: palette.Surface},
		{field: "palette.text", foreground: palette.Text, background: palette.HeroBackground},
		// Several existing public panels deliberately retain a white background.
		// Keep the configured text token readable on those surfaces as well as on
		// the configurable surface token.
		{field: "palette.text", foreground: palette.Text, background: "#FFFFFF"},
		{field: "palette.primary", foreground: "#FFFFFF", background: palette.Primary},
		{field: "palette.primary", foreground: palette.Primary, background: palette.Surface},
		{field: "palette.primary", foreground: palette.Primary, background: palette.HeroBackground},
		{field: "palette.accent_soft", foreground: palette.Primary, background: palette.AccentSoft},
		{field: "palette.primary_dark", foreground: "#FFFFFF", background: palette.PrimaryDark},
		{field: "palette.primary_dark", foreground: "#D8EAF6", background: palette.PrimaryDark},
		{field: "palette.primary_dark", foreground: palette.PrimaryDark, background: palette.HeroBackground},
		{field: "palette.accent_soft", foreground: palette.PrimaryDark, background: palette.AccentSoft},
		{field: "palette.footer_background", foreground: "#FFFFFF", background: palette.FooterBackground},
		{field: "palette.footer_background", foreground: "#A9C0CF", background: palette.FooterBackground},
	}
	var validation domain.ValidationErrors
	for _, pair := range pairs {
		if contrastRatio(pair.foreground, pair.background) < holidayThemeMinimumContrast {
			validation = append(validation, domain.FieldError{
				Field:   pair.field,
				Message: "Недостаточная контрастность текста и фона",
			})
		}
	}
	return validation
}

func contrastRatio(first, second string) float64 {
	firstLuminance := relativeLuminance(first)
	secondLuminance := relativeLuminance(second)
	light, dark := math.Max(firstLuminance, secondLuminance), math.Min(firstLuminance, secondLuminance)
	return (light + 0.05) / (dark + 0.05)
}

func relativeLuminance(value string) float64 {
	components := [3]float64{}
	for index := range components {
		component, _ := strconv.ParseInt(value[1+index*2:3+index*2], 16, 64)
		normalized := float64(component) / 255
		if normalized <= 0.04045 {
			components[index] = normalized / 12.92
		} else {
			components[index] = math.Pow((normalized+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*components[0] + 0.7152*components[1] + 0.0722*components[2]
}

func normalizeHolidayEffects(
	definition holidayThemeDefinition,
	values map[string]json.RawMessage,
) (
	domain.HolidayThemeEffects,
	*domain.NewYearHolidayThemeOptions,
	*domain.SpringHolidayThemeOptions,
	domain.ValidationErrors,
) {
	merged := cloneRawMessageMap(definition.effectConfig)
	var validation domain.ValidationErrors
	unknownKeys := make([]string, 0)
	for key := range values {
		if !isHolidayThemeEffectKey(definition.definition.Key, key) {
			unknownKeys = append(unknownKeys, key)
			continue
		}
		merged[key] = append(json.RawMessage(nil), values[key]...)
	}
	sort.Strings(unknownKeys)
	for _, key := range unknownKeys {
		validation = append(validation, domain.FieldError{
			Field: "effect_config." + key, Message: "Неизвестный параметр эффекта",
		})
	}

	enabled, enabledValidation := holidayThemeBool(merged, "effects_enabled")
	intensity, intensityValidation := holidayThemeIntensity(merged)
	validation = append(validation, enabledValidation...)
	validation = append(validation, intensityValidation...)

	switch definition.definition.Key {
	case domain.HolidayThemeNewYear:
		snowDensity, snowValidation := holidayThemeInteger(merged, "snow_density", 4, 24)
		twinkle, twinkleValidation := holidayThemeBool(merged, "light_twinkle")
		validation = append(validation, snowValidation...)
		validation = append(validation, twinkleValidation...)
		if len(validation) > 0 {
			return domain.HolidayThemeEffects{}, nil, nil, validation
		}
		return domain.HolidayThemeEffects{Enabled: enabled, Intensity: intensity}, &domain.NewYearHolidayThemeOptions{
			SnowDensity: snowDensity, LightTwinkle: twinkle,
		}, nil, nil
	case domain.HolidayThemeSpring:
		petalCount, countValidation := holidayThemeInteger(merged, "petal_count", 3, 12)
		petalDrift, driftValidation := holidayThemeBool(merged, "petal_drift")
		botanicalGrowth, growthValidation := holidayThemeBool(merged, "botanical_growth")
		validation = append(validation, countValidation...)
		validation = append(validation, driftValidation...)
		validation = append(validation, growthValidation...)
		if len(validation) > 0 {
			return domain.HolidayThemeEffects{}, nil, nil, validation
		}
		return domain.HolidayThemeEffects{Enabled: enabled, Intensity: intensity}, nil, &domain.SpringHolidayThemeOptions{
			PetalCount: petalCount, PetalDrift: petalDrift, BotanicalGrowth: botanicalGrowth,
		}, nil
	case domain.HolidayThemeDefendersDay,
		domain.HolidayThemeWomensDay,
		domain.HolidayThemeVictoryDay,
		domain.HolidayThemeRussiaDay,
		domain.HolidayThemeKnowledgeDay,
		domain.HolidayThemeNationalUnityDay:
		if len(validation) > 0 {
			return domain.HolidayThemeEffects{}, nil, nil, validation
		}
		return domain.HolidayThemeEffects{Enabled: enabled, Intensity: intensity}, nil, nil, nil
	default:
		return domain.HolidayThemeEffects{}, nil, nil, append(validation, domain.FieldError{
			Field: "theme", Message: "Выберите поддерживаемую праздничную тему",
		})
	}
}

func isHolidayThemeEffectKey(themeKey domain.HolidayThemeKey, key string) bool {
	common := key == "effects_enabled" || key == "intensity"
	if common {
		return true
	}
	switch themeKey {
	case domain.HolidayThemeNewYear:
		return key == "snow_density" || key == "light_twinkle"
	case domain.HolidayThemeSpring:
		return key == "petal_count" || key == "petal_drift" || key == "botanical_growth"
	default:
		return false
	}
}

func holidayThemeBool(values map[string]json.RawMessage, key string) (bool, domain.ValidationErrors) {
	var value bool
	if err := json.Unmarshal(values[key], &value); err != nil {
		return false, domain.ValidationErrors{{
			Field: "effect_config." + key, Message: "Ожидается логическое значение",
		}}
	}
	return value, nil
}

func holidayThemeInteger(
	values map[string]json.RawMessage,
	key string,
	minimum, maximum int,
) (int, domain.ValidationErrors) {
	var value int
	if err := json.Unmarshal(values[key], &value); err != nil || value < minimum || value > maximum {
		return 0, domain.ValidationErrors{{
			Field:   "effect_config." + key,
			Message: fmt.Sprintf("Введите число от %d до %d", minimum, maximum),
		}}
	}
	return value, nil
}

func holidayThemeIntensity(values map[string]json.RawMessage) (domain.HolidayThemeIntensity, domain.ValidationErrors) {
	var value string
	if err := json.Unmarshal(values["intensity"], &value); err != nil {
		return "", domain.ValidationErrors{{
			Field: "effect_config.intensity", Message: "Выберите интенсивность эффекта",
		}}
	}
	intensity := domain.HolidayThemeIntensity(strings.ToLower(strings.TrimSpace(value)))
	if intensity != domain.HolidayThemeIntensityLow && intensity != domain.HolidayThemeIntensityMedium {
		return "", domain.ValidationErrors{{
			Field: "effect_config.intensity", Message: "Выберите допустимую интенсивность",
		}}
	}
	return intensity, nil
}

func persistedHolidayThemeConfig(
	config domain.HolidayThemeConfig,
	theme domain.ActiveHolidayTheme,
) domain.HolidayThemeConfig {
	persisted := domain.HolidayThemeConfig{
		ThemeKey:      theme.Key,
		GreetingTitle: theme.GreetingTitle,
		GreetingText:  theme.GreetingText,
		Palette:       paletteMap(theme.Palette),
		EffectConfig: effectConfig(map[string]any{
			"effects_enabled": theme.Effects.Enabled,
			"intensity":       string(theme.Effects.Intensity),
		}),
		UpdatedBy: config.UpdatedBy,
		UpdatedAt: config.UpdatedAt,
	}
	if theme.NewYear != nil {
		persisted.EffectConfig["snow_density"] = rawMessage(theme.NewYear.SnowDensity)
		persisted.EffectConfig["light_twinkle"] = rawMessage(theme.NewYear.LightTwinkle)
	}
	if theme.Spring != nil {
		persisted.EffectConfig["petal_count"] = rawMessage(theme.Spring.PetalCount)
		persisted.EffectConfig["petal_drift"] = rawMessage(theme.Spring.PetalDrift)
		persisted.EffectConfig["botanical_growth"] = rawMessage(theme.Spring.BotanicalGrowth)
	}
	return persisted
}

func paletteMap(palette domain.HolidayThemePalette) map[string]string {
	return map[string]string{
		"primary":           palette.Primary,
		"primary_dark":      palette.PrimaryDark,
		"accent":            palette.Accent,
		"accent_soft":       palette.AccentSoft,
		"hero_background":   palette.HeroBackground,
		"footer_background": palette.FooterBackground,
		"surface":           palette.Surface,
		"text":              palette.Text,
	}
}

func effectConfig(values map[string]any) map[string]json.RawMessage {
	result := make(map[string]json.RawMessage, len(values))
	for key, value := range values {
		result[key] = rawMessage(value)
	}
	return result
}

func commonHolidayEffectConfig(enabled bool) map[string]json.RawMessage {
	return effectConfig(map[string]any{
		"effects_enabled": enabled,
		"intensity":       string(domain.HolidayThemeIntensityLow),
	})
}

func rawMessage(value any) json.RawMessage {
	encoded, err := json.Marshal(value)
	if err != nil {
		panic(fmt.Sprintf("encode holiday theme default: %v", err))
	}
	return json.RawMessage(encoded)
}

func cloneStringMap(values map[string]string) map[string]string {
	if values == nil {
		return nil
	}
	result := make(map[string]string, len(values))
	for key, value := range values {
		result[key] = value
	}
	return result
}

func cloneRawMessageMap(values map[string]json.RawMessage) map[string]json.RawMessage {
	if values == nil {
		return nil
	}
	result := make(map[string]json.RawMessage, len(values))
	for key, value := range values {
		result[key] = append(json.RawMessage(nil), value...)
	}
	return result
}
