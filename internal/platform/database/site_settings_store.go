package database

import (
	"context"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) SiteSettings(ctx context.Context) (domain.SiteSettings, error) {
	settings, err := scanSiteSettings(s.pool.QueryRow(ctx, `
		SELECT logo_url, COALESCE(updated_by::text, ''), updated_at
		FROM site_settings
		WHERE id = 1`,
	))
	if err != nil {
		return domain.SiteSettings{}, mapError(err)
	}
	return settings, nil
}

func (s *Store) SaveSiteSettings(
	ctx context.Context,
	settings domain.SiteSettings,
) (domain.SiteSettings, error) {
	settings, err := scanSiteSettings(s.pool.QueryRow(ctx, `
		INSERT INTO site_settings (id, logo_url, updated_by)
		VALUES (1, $1, NULLIF($2, '')::uuid)
		ON CONFLICT (id) DO UPDATE SET
			logo_url = EXCLUDED.logo_url,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING logo_url, COALESCE(updated_by::text, ''), updated_at`,
		settings.LogoURL, settings.UpdatedBy,
	))
	if err != nil {
		return domain.SiteSettings{}, fmt.Errorf("сохранение настроек сайта: %w", mapError(err))
	}
	return settings, nil
}

func scanSiteSettings(row scanner) (domain.SiteSettings, error) {
	var settings domain.SiteSettings
	err := row.Scan(&settings.LogoURL, &settings.UpdatedBy, &settings.UpdatedAt)
	return settings, err
}
