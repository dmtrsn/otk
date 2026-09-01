package database

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) HolidayThemeState(ctx context.Context) (domain.HolidayThemeState, error) {
	var state domain.HolidayThemeState
	err := s.pool.QueryRow(ctx, `
		SELECT enabled, COALESCE(active_theme_key, ''), COALESCE(updated_by::text, ''), updated_at
		FROM holiday_theme_state
		WHERE id = 1`,
	).Scan(&state.Enabled, &state.ActiveThemeKey, &state.UpdatedBy, &state.UpdatedAt)
	if err != nil {
		return domain.HolidayThemeState{}, mapError(err)
	}
	return state, nil
}

func (s *Store) HolidayThemeConfig(
	ctx context.Context,
	themeKey domain.HolidayThemeKey,
) (domain.HolidayThemeConfig, error) {
	config, err := scanHolidayThemeConfig(s.pool.QueryRow(ctx, `
		SELECT theme_key, greeting_title, greeting_text, palette, effect_config,
		       COALESCE(updated_by::text, ''), updated_at
		FROM holiday_theme_configs
		WHERE theme_key = $1`, themeKey))
	if err != nil {
		return domain.HolidayThemeConfig{}, mapError(err)
	}
	return config, nil
}

func (s *Store) ListHolidayThemeConfigs(ctx context.Context) ([]domain.HolidayThemeConfig, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT theme_key, greeting_title, greeting_text, palette, effect_config,
		       COALESCE(updated_by::text, ''), updated_at
		FROM holiday_theme_configs
		ORDER BY theme_key`)
	if err != nil {
		return nil, fmt.Errorf("список праздничных тем: %w", err)
	}
	defer rows.Close()

	configs := make([]domain.HolidayThemeConfig, 0)
	for rows.Next() {
		config, scanErr := scanHolidayThemeConfig(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		configs = append(configs, config)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("чтение праздничных тем: %w", err)
	}
	return configs, nil
}

func (s *Store) SaveHolidayTheme(
	ctx context.Context,
	state domain.HolidayThemeState,
	config domain.HolidayThemeConfig,
) (domain.HolidayThemeState, error) {
	palette, err := json.Marshal(config.Palette)
	if err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("кодирование палитры праздничной темы: %w", err)
	}
	effectConfig, err := json.Marshal(config.EffectConfig)
	if err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("кодирование эффектов праздничной темы: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("начало сохранения праздничной темы: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if _, err := tx.Exec(ctx, `
		INSERT INTO holiday_theme_configs (
			theme_key, greeting_title, greeting_text, palette, effect_config, updated_by
		) VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')::uuid)
		ON CONFLICT (theme_key) DO UPDATE SET
			greeting_title = EXCLUDED.greeting_title,
			greeting_text = EXCLUDED.greeting_text,
			palette = EXCLUDED.palette,
			effect_config = EXCLUDED.effect_config,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()`,
		config.ThemeKey, config.GreetingTitle, config.GreetingText, palette, effectConfig, state.UpdatedBy,
	); err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("сохранение праздничной темы: %w", mapError(err))
	}

	err = tx.QueryRow(ctx, `
		INSERT INTO holiday_theme_state (id, enabled, active_theme_key, updated_by)
		VALUES (1, $1, NULLIF($2, ''), NULLIF($3, '')::uuid)
		ON CONFLICT (id) DO UPDATE SET
			enabled = EXCLUDED.enabled,
			active_theme_key = EXCLUDED.active_theme_key,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING enabled, COALESCE(active_theme_key, ''), COALESCE(updated_by::text, ''), updated_at`,
		state.Enabled, state.ActiveThemeKey, state.UpdatedBy,
	).Scan(&state.Enabled, &state.ActiveThemeKey, &state.UpdatedBy, &state.UpdatedAt)
	if err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("сохранение состояния праздничной темы: %w", mapError(err))
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.HolidayThemeState{}, fmt.Errorf("фиксация праздничной темы: %w", err)
	}
	return state, nil
}

func scanHolidayThemeConfig(row scanner) (domain.HolidayThemeConfig, error) {
	var config domain.HolidayThemeConfig
	var palette, effectConfig []byte
	if err := row.Scan(
		&config.ThemeKey, &config.GreetingTitle, &config.GreetingText,
		&palette, &effectConfig, &config.UpdatedBy, &config.UpdatedAt,
	); err != nil {
		return domain.HolidayThemeConfig{}, err
	}
	decodedPalette, err := decodeHolidayThemePalette(palette)
	if err != nil {
		return domain.HolidayThemeConfig{}, fmt.Errorf("чтение палитры праздничной темы: %w", err)
	}
	config.Palette = decodedPalette
	if err := json.Unmarshal(effectConfig, &config.EffectConfig); err != nil {
		return domain.HolidayThemeConfig{}, fmt.Errorf("чтение эффектов праздничной темы: %w", err)
	}
	return config, nil
}

// decodeHolidayThemePalette preserves wrong-typed JSON object values as
// invalid strings. The core service then rejects them for public rendering and
// can still open the neutral admin recovery form with safe defaults.
func decodeHolidayThemePalette(encoded []byte) (map[string]string, error) {
	var rawValues map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &rawValues); err != nil {
		return nil, err
	}
	values := make(map[string]string, len(rawValues))
	for key, rawValue := range rawValues {
		var value string
		if err := json.Unmarshal(rawValue, &value); err != nil {
			values[key] = string(rawValue)
			continue
		}
		values[key] = value
	}
	return values, nil
}
