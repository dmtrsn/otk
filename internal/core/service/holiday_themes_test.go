package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

func TestHolidayThemesSettingsUsesRegistryDefaults(t *testing.T) {
	repository := &holidayThemeRepositoryFake{}
	holidayThemes := newHolidayThemesForTest(repository)

	settings, err := holidayThemes.Settings(context.Background(), holidayThemeAdmin())
	if err != nil {
		t.Fatalf("Settings() error = %v", err)
	}
	if settings.State.Enabled {
		t.Fatal("Settings() returned enabled state without a persisted state row")
	}
	if len(settings.Themes) != 7 {
		t.Fatalf("Settings() themes = %d, want 7", len(settings.Themes))
	}
	expectedKeys := []domain.HolidayThemeKey{
		domain.HolidayThemeNewYear,
		domain.HolidayThemeSpring,
		domain.HolidayThemeDefendersDay,
		domain.HolidayThemeWomensDay,
		domain.HolidayThemeVictoryDay,
		domain.HolidayThemeRussiaDay,
		domain.HolidayThemeKnowledgeDay,
	}
	for index, key := range expectedKeys {
		if settings.Themes[index].Definition.Key != key {
			t.Errorf("theme %d = %q, want %q", index, settings.Themes[index].Definition.Key, key)
		}
	}
	if settings.Themes[0].Theme.NewYear == nil || settings.Themes[0].Theme.NewYear.SnowDensity != 12 {
		t.Fatalf("new year defaults = %#v, want snow density 12", settings.Themes[0].Theme.NewYear)
	}
	if settings.Themes[0].Theme.Palette.Primary != "#174F73" || settings.Themes[0].Theme.Palette.Accent != "#C99C46" {
		t.Fatalf("new year palette = %#v, want refined winter defaults", settings.Themes[0].Theme.Palette)
	}
	if settings.Themes[1].Theme.Spring == nil || settings.Themes[1].Theme.Spring.PetalCount != 6 {
		t.Fatalf("spring defaults = %#v, want petal count 6", settings.Themes[1].Theme.Spring)
	}
	if settings.Themes[3].Theme.Palette.Primary != "#466653" || settings.Themes[3].Theme.Palette.Accent != "#9C4F70" {
		t.Fatalf("women's day palette = %#v, want refined spring defaults", settings.Themes[3].Theme.Palette)
	}
	if settings.Themes[4].Theme.Palette.Primary != "#7B292D" || settings.Themes[4].Theme.Palette.Accent != "#A77A35" {
		t.Fatalf("victory day palette = %#v, want refined commemorative defaults", settings.Themes[4].Theme.Palette)
	}

	active, err := holidayThemes.Active(context.Background())
	if err != nil {
		t.Fatalf("Active() error = %v", err)
	}
	if active.Key != "" {
		t.Fatalf("Active() key = %q, want disabled zero value", active.Key)
	}
}

func TestAdditionalHolidayThemesUseDefaultAndCustomGreetings(t *testing.T) {
	tests := []struct {
		key      domain.HolidayThemeKey
		greeting string
	}{
		{domain.HolidayThemeDefendersDay, "С Днём защитника Отечества!"},
		{domain.HolidayThemeWomensDay, "С Международным женским днём!"},
		{domain.HolidayThemeVictoryDay, "С Днём Победы!"},
		{domain.HolidayThemeRussiaDay, "С Днём России!"},
		{domain.HolidayThemeKnowledgeDay, "С Днём знаний!"},
	}

	for _, test := range tests {
		t.Run(string(test.key), func(t *testing.T) {
			repository := &holidayThemeRepositoryFake{state: domain.HolidayThemeState{
				Enabled: true, ActiveThemeKey: test.key,
			}}
			holidayThemes := newHolidayThemesForTest(repository)

			active, err := holidayThemes.Active(context.Background())
			if err != nil {
				t.Fatalf("Active() default error = %v", err)
			}
			if active.Key != test.key || active.GreetingTitle != test.greeting {
				t.Fatalf("Active() default = %#v, want greeting %q", active, test.greeting)
			}

			update := validHolidayThemeUpdate(test.key)
			update.GreetingTitle = "  Индивидуальное поздравление  "
			update.GreetingText = "  Счастливых поездок!  "
			active, err = holidayThemes.Save(context.Background(), holidayThemeAdmin(), update, "")
			if err != nil {
				t.Fatalf("Save() custom greeting error = %v", err)
			}
			if active.GreetingTitle != "Индивидуальное поздравление" || active.GreetingText != "Счастливых поездок!" {
				t.Fatalf("custom greeting = %#v", active)
			}
			if repository.state.ActiveThemeKey != test.key || !repository.state.Enabled {
				t.Fatalf("selected state = %#v", repository.state)
			}
		})
	}
}

func TestSupportedHolidayThemesStillResolve(t *testing.T) {
	for _, key := range []domain.HolidayThemeKey{
		domain.HolidayThemeNewYear,
		domain.HolidayThemeSpring,
		domain.HolidayThemeDefendersDay,
		domain.HolidayThemeWomensDay,
		domain.HolidayThemeVictoryDay,
		domain.HolidayThemeRussiaDay,
		domain.HolidayThemeKnowledgeDay,
	} {
		t.Run(string(key), func(t *testing.T) {
			repository := &holidayThemeRepositoryFake{state: domain.HolidayThemeState{
				Enabled: true, ActiveThemeKey: key,
			}}
			theme, err := newHolidayThemesForTest(repository).Active(context.Background())
			if err != nil {
				t.Fatalf("Active() error = %v", err)
			}
			if theme.Key != key {
				t.Fatalf("Active() key = %q, want %q", theme.Key, key)
			}
		})
	}
}

func TestHolidayThemesRejectsNonAdminAndUnknownTheme(t *testing.T) {
	holidayThemes := newHolidayThemesForTest(&holidayThemeRepositoryFake{})
	update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)

	if _, err := holidayThemes.Settings(context.Background(), domain.User{Role: domain.RoleEditor}); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Settings() error = %v, want ErrForbidden", err)
	}
	if _, err := holidayThemes.Save(context.Background(), domain.User{Role: domain.RoleEditor}, update, ""); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("Save() error = %v, want ErrForbidden", err)
	}

	update.ThemeKey = domain.HolidayThemeKey("national-unity-day")
	_, err := holidayThemes.Save(context.Background(), holidayThemeAdmin(), update, "")
	assertHolidayThemeValidationField(t, err, "theme")
}

func TestHolidayThemesSaveNormalizesValuesAndAuditsBoundedMetadata(t *testing.T) {
	repository := &holidayThemeRepositoryFake{}
	holidayThemes, audit := newHolidayThemesForTestWithAudit(repository)
	update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
	update.GreetingTitle = "  С Новым годом!  "
	update.GreetingText = "  Пусть\r\nбудет светло.  "
	update.Palette = map[string]string{"accent": " #c79a2b "}
	update.EffectConfig = effectConfig(map[string]any{
		"effects_enabled": false,
		"intensity":       " medium ",
		"snow_density":    20,
		"light_twinkle":   false,
	})

	theme, err := holidayThemes.Save(context.Background(), holidayThemeAdmin(), update, "198.51.100.7")
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if theme.GreetingTitle != "С Новым годом!" || theme.GreetingText != "Пусть\nбудет светло." {
		t.Fatalf("normalized greeting = %#v", theme)
	}
	if theme.Palette.Accent != "#C79A2B" {
		t.Fatalf("accent = %q, want normalized uppercase hex", theme.Palette.Accent)
	}
	if theme.Effects.Enabled || theme.Effects.Intensity != domain.HolidayThemeIntensityMedium {
		t.Fatalf("effects = %#v, want disabled medium", theme.Effects)
	}
	if theme.NewYear == nil || theme.NewYear.SnowDensity != 20 || theme.NewYear.LightTwinkle {
		t.Fatalf("new year options = %#v", theme.NewYear)
	}
	if repository.saveCalls != 1 || repository.state.ActiveThemeKey != domain.HolidayThemeNewYear || !repository.state.Enabled {
		t.Fatalf("persisted state = %#v, calls = %d", repository.state, repository.saveCalls)
	}
	if saved := repository.configs[domain.HolidayThemeNewYear]; saved.GreetingTitle != "С Новым годом!" || saved.Palette["accent"] != "#C79A2B" {
		t.Fatalf("persisted config = %#v", saved)
	}
	if len(audit.entries) != 1 {
		t.Fatalf("audit entries = %d, want 1", len(audit.entries))
	}
	entry := audit.entries[0]
	if entry.Action != "update" || entry.Entity != "holiday_theme" || entry.EntityID != "new-year" {
		t.Fatalf("audit entry = %#v", entry)
	}
	if len(entry.Metadata) != 2 || entry.Metadata["theme_key"] != "new-year" || entry.Metadata["enabled"] != "true" {
		t.Fatalf("audit metadata = %#v", entry.Metadata)
	}
}

func TestHolidayThemesValidationRejectsUnsafeConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		update domain.HolidayThemeUpdate
		field  string
	}{
		{
			name: "long greeting",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.GreetingTitle = strings.Repeat("а", 161)
				return update
			}(),
			field: "greeting_title",
		},
		{
			name: "invalid palette color",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"primary": "#12345"}
				return update
			}(),
			field: "palette.primary",
		},
		{
			name: "palette css injection key",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"primary;--injected": "#123456"}
				return update
			}(),
			field: "palette.primary;--injected",
		},
		{
			name: "unsafe text contrast",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"text": "#FFFFFF"}
				return update
			}(),
			field: "palette.text",
		},
		{
			name: "text unsafe on retained white panels",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{
					"text": "#FFFFFF", "surface": "#000000", "hero_background": "#000000",
				}
				return update
			}(),
			field: "palette.text",
		},
		{
			name: "primary unsafe on soft accent",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"accent_soft": "#0B3B60"}
				return update
			}(),
			field: "palette.accent_soft",
		},
		{
			name: "header secondary text contrast",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"primary_dark": "#767676"}
				return update
			}(),
			field: "palette.primary_dark",
		},
		{
			name: "footer secondary text contrast",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.Palette = map[string]string{"footer_background": "#767676"}
				return update
			}(),
			field: "palette.footer_background",
		},
		{
			name: "unknown effect option",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.EffectConfig = effectConfig(map[string]any{"custom_css": "body{}"})
				return update
			}(),
			field: "effect_config.custom_css",
		},
		{
			name: "new year density out of bounds",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
				update.EffectConfig = effectConfig(map[string]any{"snow_density": 25})
				return update
			}(),
			field: "effect_config.snow_density",
		},
		{
			name: "spring petal count out of bounds",
			update: func() domain.HolidayThemeUpdate {
				update := validHolidayThemeUpdate(domain.HolidayThemeSpring)
				update.EffectConfig = effectConfig(map[string]any{"petal_count": 13})
				return update
			}(),
			field: "effect_config.petal_count",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repository := &holidayThemeRepositoryFake{}
			holidayThemes := newHolidayThemesForTest(repository)
			_, err := holidayThemes.Save(context.Background(), holidayThemeAdmin(), test.update, "")
			assertHolidayThemeValidationField(t, err, test.field)
			if repository.saveCalls != 0 {
				t.Fatalf("SaveHolidayTheme() calls = %d, want 0", repository.saveCalls)
			}
		})
	}
}

func TestHolidayThemesActiveUsesDefaultsAndFailsClosed(t *testing.T) {
	updatedAt := time.Date(2026, time.January, 5, 6, 7, 8, 0, time.UTC)
	repository := &holidayThemeRepositoryFake{
		state: domain.HolidayThemeState{
			Enabled:        true,
			ActiveThemeKey: domain.HolidayThemeNewYear,
			UpdatedAt:      updatedAt,
		},
	}
	holidayThemes := newHolidayThemesForTest(repository)

	theme, err := holidayThemes.Active(context.Background())
	if err != nil {
		t.Fatalf("Active() with missing config error = %v", err)
	}
	if theme.Key != domain.HolidayThemeNewYear || theme.NewYear == nil || theme.NewYear.SnowDensity != 12 {
		t.Fatalf("Active() missing config = %#v", theme)
	}
	if !theme.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("Active() UpdatedAt = %v, want state timestamp %v", theme.UpdatedAt, updatedAt)
	}

	repository.state.ActiveThemeKey = domain.HolidayThemeKey("national-unity-day")
	theme, err = holidayThemes.Active(context.Background())
	if err != nil {
		t.Fatalf("Active() with unknown key error = %v", err)
	}
	if theme.Key != "" {
		t.Fatalf("Active() with unknown key = %#v, want disabled", theme)
	}
	settings, err := holidayThemes.Settings(context.Background(), holidayThemeAdmin())
	if err != nil {
		t.Fatalf("Settings() with retired key error = %v", err)
	}
	if settings.State.Enabled || settings.State.ActiveThemeKey != "" {
		t.Fatalf("Settings() stale state = %#v, want neutral disabled state", settings.State)
	}
	for _, configured := range settings.Themes {
		if configured.Definition.Key == domain.HolidayThemeKey("national-unity-day") {
			t.Fatal("Settings() exposed the retired theme as selectable")
		}
	}

	repository.state.ActiveThemeKey = domain.HolidayThemeNewYear
	repository.configs = map[domain.HolidayThemeKey]domain.HolidayThemeConfig{
		domain.HolidayThemeNewYear: {
			ThemeKey:      domain.HolidayThemeNewYear,
			GreetingTitle: "  С праздником!  ",
			EffectConfig:  effectConfig(map[string]any{"snow_density": 99}),
		},
	}
	_, err = holidayThemes.Active(context.Background())
	assertHolidayThemeValidationField(t, err, "effect_config.snow_density")

	settings, err = holidayThemes.Settings(context.Background(), holidayThemeAdmin())
	if err != nil {
		t.Fatalf("Settings() with invalid saved config error = %v", err)
	}
	if !settings.Themes[0].NeedsRepair {
		t.Fatal("Settings() did not mark invalid saved config for repair")
	}
	if settings.Themes[0].Theme.GreetingTitle != "С праздником!" ||
		settings.Themes[0].Theme.NewYear == nil || settings.Themes[0].Theme.NewYear.SnowDensity != 12 {
		t.Fatalf("recovered admin theme = %#v, want valid greeting and default effects", settings.Themes[0].Theme)
	}
}

func TestHolidayThemesDisableRetainsSavedConfiguration(t *testing.T) {
	repository := &holidayThemeRepositoryFake{}
	holidayThemes := newHolidayThemesForTest(repository)
	update := validHolidayThemeUpdate(domain.HolidayThemeNewYear)
	update.Enabled = true
	update.GreetingTitle = "Праздник"

	if _, err := holidayThemes.Save(context.Background(), holidayThemeAdmin(), update, ""); err != nil {
		t.Fatalf("enabled Save() error = %v", err)
	}
	update.Enabled = false
	if _, err := holidayThemes.Save(context.Background(), holidayThemeAdmin(), update, ""); err != nil {
		t.Fatalf("disabled Save() error = %v", err)
	}
	if repository.state.Enabled || repository.state.ActiveThemeKey != domain.HolidayThemeNewYear {
		t.Fatalf("disabled state = %#v", repository.state)
	}
	saved, ok := repository.configs[domain.HolidayThemeNewYear]
	if !ok || saved.GreetingTitle != "Праздник" {
		t.Fatalf("saved configuration after disable = %#v", saved)
	}
}

func validHolidayThemeUpdate(key domain.HolidayThemeKey) domain.HolidayThemeUpdate {
	return domain.HolidayThemeUpdate{Enabled: true, ThemeKey: key}
}

func holidayThemeAdmin() domain.User {
	return domain.User{ID: "00000000-0000-0000-0000-000000000001", Role: domain.RoleAdmin}
}

func assertHolidayThemeValidationField(t *testing.T, err error, field string) {
	t.Helper()
	var validation domain.ValidationErrors
	if !errors.As(err, &validation) {
		t.Fatalf("error = %v, want validation error for %q", err, field)
	}
	for _, item := range validation {
		if item.Field == field {
			return
		}
	}
	t.Fatalf("validation = %#v, want field %q", validation, field)
}

func newHolidayThemesForTest(repository *holidayThemeRepositoryFake) *HolidayThemes {
	holidayThemes, _ := newHolidayThemesForTestWithAudit(repository)
	return holidayThemes
}

func newHolidayThemesForTestWithAudit(
	repository *holidayThemeRepositoryFake,
) (*HolidayThemes, *holidayThemeAuditFake) {
	audit := &holidayThemeAuditFake{}
	return NewHolidayThemes(repository, audit, holidayThemeTestClock{
		now: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC),
	}), audit
}

type holidayThemeRepositoryFake struct {
	state     domain.HolidayThemeState
	stateErr  error
	configs   map[domain.HolidayThemeKey]domain.HolidayThemeConfig
	listErr   error
	saveErr   error
	saveCalls int
}

func (r *holidayThemeRepositoryFake) HolidayThemeState(context.Context) (domain.HolidayThemeState, error) {
	if r.stateErr != nil {
		return domain.HolidayThemeState{}, r.stateErr
	}
	if r.state == (domain.HolidayThemeState{}) {
		return domain.HolidayThemeState{}, domain.ErrNotFound
	}
	return r.state, nil
}

func (r *holidayThemeRepositoryFake) HolidayThemeConfig(
	_ context.Context,
	key domain.HolidayThemeKey,
) (domain.HolidayThemeConfig, error) {
	config, ok := r.configs[key]
	if !ok {
		return domain.HolidayThemeConfig{}, domain.ErrNotFound
	}
	return config, nil
}

func (r *holidayThemeRepositoryFake) ListHolidayThemeConfigs(context.Context) ([]domain.HolidayThemeConfig, error) {
	if r.listErr != nil {
		return nil, r.listErr
	}
	configs := make([]domain.HolidayThemeConfig, 0, len(r.configs))
	for _, config := range r.configs {
		configs = append(configs, config)
	}
	return configs, nil
}

func (r *holidayThemeRepositoryFake) SaveHolidayTheme(
	_ context.Context,
	state domain.HolidayThemeState,
	config domain.HolidayThemeConfig,
) (domain.HolidayThemeState, error) {
	r.saveCalls++
	if r.saveErr != nil {
		return domain.HolidayThemeState{}, r.saveErr
	}
	if r.configs == nil {
		r.configs = make(map[domain.HolidayThemeKey]domain.HolidayThemeConfig)
	}
	state.UpdatedAt = time.Date(2026, time.January, 2, 3, 4, 6, 0, time.UTC)
	r.state = state
	r.configs[config.ThemeKey] = config
	return state, nil
}

type holidayThemeAuditFake struct {
	entries []domain.AuditEntry
}

func (a *holidayThemeAuditFake) AppendAudit(_ context.Context, entry domain.AuditEntry) error {
	a.entries = append(a.entries, entry)
	return nil
}

func (*holidayThemeAuditFake) ListAudit(context.Context, int) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*holidayThemeAuditFake) CountAudit(context.Context, domain.AuditListFilter) (int, error) {
	return 0, nil
}

func (*holidayThemeAuditFake) ListAuditPage(context.Context, domain.AuditListFilter, int, int) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*holidayThemeAuditFake) ListAuditByActor(context.Context, string, int, string, bool) ([]domain.AuditEntry, error) {
	return nil, nil
}

func (*holidayThemeAuditFake) ListAuditActionsByActor(context.Context, string) ([]string, error) {
	return nil, nil
}

func (*holidayThemeAuditFake) AuditSummaryByActor(context.Context, string) (domain.UserAuditSummary, error) {
	return domain.UserAuditSummary{}, nil
}

type holidayThemeTestClock struct {
	now time.Time
}

func (c holidayThemeTestClock) Now() time.Time {
	return c.now
}
