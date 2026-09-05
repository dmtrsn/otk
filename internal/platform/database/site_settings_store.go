package database

import (
	"context"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) SiteSettings(ctx context.Context) (domain.SiteSettings, error) {
	settings, err := scanSiteSettings(s.pool.QueryRow(ctx, `
		SELECT logo_url, COALESCE(brand_short_name, ''), COALESCE(brand_full_name, ''),
		       COALESCE(support_phone, ''), COALESCE(support_email, ''),
		       COALESCE(support_text, ''),
		       COALESCE(footer_company_name, ''), COALESCE(footer_description, ''),
		       COALESCE(footer_address, ''),
		       COALESCE(updated_by::text, ''), updated_at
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
		INSERT INTO site_settings (
			id, logo_url, brand_short_name, brand_full_name, support_phone, support_email, support_text,
			footer_company_name, footer_description, footer_address, updated_by
		)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, NULLIF($10, '')::uuid)
		ON CONFLICT (id) DO UPDATE SET
			logo_url = EXCLUDED.logo_url,
			brand_short_name = EXCLUDED.brand_short_name,
			brand_full_name = EXCLUDED.brand_full_name,
			support_phone = EXCLUDED.support_phone,
			support_email = EXCLUDED.support_email,
			support_text = EXCLUDED.support_text,
			footer_company_name = EXCLUDED.footer_company_name,
			footer_description = EXCLUDED.footer_description,
			footer_address = EXCLUDED.footer_address,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING logo_url, brand_short_name, brand_full_name, support_phone, support_email, support_text,
		          footer_company_name, footer_description, footer_address,
		          COALESCE(updated_by::text, ''), updated_at`,
		settings.LogoURL, settings.BrandShortName, settings.BrandFullName,
		settings.SupportPhone, settings.SupportEmail, settings.SupportText,
		settings.FooterCompanyName, settings.FooterDescription, settings.FooterAddress,
		settings.UpdatedBy,
	))
	if err != nil {
		return domain.SiteSettings{}, fmt.Errorf("сохранение настроек сайта: %w", mapError(err))
	}
	return settings, nil
}

func scanSiteSettings(row scanner) (domain.SiteSettings, error) {
	var settings domain.SiteSettings
	err := row.Scan(
		&settings.LogoURL, &settings.BrandShortName, &settings.BrandFullName,
		&settings.SupportPhone, &settings.SupportEmail,
		&settings.SupportText, &settings.FooterCompanyName, &settings.FooterDescription,
		&settings.FooterAddress, &settings.UpdatedBy, &settings.UpdatedAt,
	)
	return settings, err
}
