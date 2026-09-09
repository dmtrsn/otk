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
		       home_card_background_color, home_card_background_style, home_card_background_image_url,
		       home_card_background_image_mode, home_card_icon_url,
		       home_card_brand_enabled, home_card_brand_text, home_card_brand_color,
		       home_card_title_enabled, home_card_title_text, home_card_title_color,
		       home_card_number_enabled, home_card_number_text, home_card_number_color,
		       home_card_region_enabled, home_card_region_text, home_card_region_color,
		       home_card_ticket_enabled, home_card_ticket_text, home_card_ticket_color,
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
			footer_company_name, footer_description, footer_address,
			home_card_background_color, home_card_background_style, home_card_background_image_url, home_card_background_image_mode,
			home_card_icon_url,
			home_card_brand_enabled, home_card_brand_text, home_card_brand_color,
			home_card_title_enabled, home_card_title_text, home_card_title_color,
			home_card_number_enabled, home_card_number_text, home_card_number_color,
			home_card_region_enabled, home_card_region_text, home_card_region_color,
			home_card_ticket_enabled, home_card_ticket_text, home_card_ticket_color,
			updated_by
		)
		VALUES (
			1, $1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24, $25, $26, $27, $28, $29,
			NULLIF($30, '')::uuid
		)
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
			home_card_background_color = EXCLUDED.home_card_background_color,
			home_card_background_style = EXCLUDED.home_card_background_style,
			home_card_background_image_url = EXCLUDED.home_card_background_image_url,
			home_card_background_image_mode = EXCLUDED.home_card_background_image_mode,
			home_card_icon_url = EXCLUDED.home_card_icon_url,
			home_card_brand_enabled = EXCLUDED.home_card_brand_enabled,
			home_card_brand_text = EXCLUDED.home_card_brand_text,
			home_card_brand_color = EXCLUDED.home_card_brand_color,
			home_card_title_enabled = EXCLUDED.home_card_title_enabled,
			home_card_title_text = EXCLUDED.home_card_title_text,
			home_card_title_color = EXCLUDED.home_card_title_color,
			home_card_number_enabled = EXCLUDED.home_card_number_enabled,
			home_card_number_text = EXCLUDED.home_card_number_text,
			home_card_number_color = EXCLUDED.home_card_number_color,
			home_card_region_enabled = EXCLUDED.home_card_region_enabled,
			home_card_region_text = EXCLUDED.home_card_region_text,
			home_card_region_color = EXCLUDED.home_card_region_color,
			home_card_ticket_enabled = EXCLUDED.home_card_ticket_enabled,
			home_card_ticket_text = EXCLUDED.home_card_ticket_text,
			home_card_ticket_color = EXCLUDED.home_card_ticket_color,
			updated_by = EXCLUDED.updated_by,
			updated_at = now()
		RETURNING logo_url, brand_short_name, brand_full_name, support_phone, support_email, support_text,
		          footer_company_name, footer_description, footer_address,
		          home_card_background_color, home_card_background_style, home_card_background_image_url,
		          home_card_background_image_mode, home_card_icon_url,
		          home_card_brand_enabled, home_card_brand_text, home_card_brand_color,
		          home_card_title_enabled, home_card_title_text, home_card_title_color,
		          home_card_number_enabled, home_card_number_text, home_card_number_color,
		          home_card_region_enabled, home_card_region_text, home_card_region_color,
		          home_card_ticket_enabled, home_card_ticket_text, home_card_ticket_color,
		          COALESCE(updated_by::text, ''), updated_at`,
		settings.LogoURL, settings.BrandShortName, settings.BrandFullName,
		settings.SupportPhone, settings.SupportEmail, settings.SupportText,
		settings.FooterCompanyName, settings.FooterDescription, settings.FooterAddress,
		settings.HomeTransportCard.BackgroundColor,
		settings.HomeTransportCard.BackgroundStyle,
		settings.HomeTransportCard.BackgroundImageURL,
		settings.HomeTransportCard.BackgroundImageMode,
		settings.HomeTransportCard.IconURL,
		settings.HomeTransportCard.Brand.Enabled,
		settings.HomeTransportCard.Brand.Text,
		settings.HomeTransportCard.Brand.Color,
		settings.HomeTransportCard.Title.Enabled,
		settings.HomeTransportCard.Title.Text,
		settings.HomeTransportCard.Title.Color,
		settings.HomeTransportCard.Number.Enabled,
		settings.HomeTransportCard.Number.Text,
		settings.HomeTransportCard.Number.Color,
		settings.HomeTransportCard.Region.Enabled,
		settings.HomeTransportCard.Region.Text,
		settings.HomeTransportCard.Region.Color,
		settings.HomeTransportCard.Ticket.Enabled,
		settings.HomeTransportCard.Ticket.Text,
		settings.HomeTransportCard.Ticket.Color,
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
		&settings.FooterAddress,
		&settings.HomeTransportCard.BackgroundColor,
		&settings.HomeTransportCard.BackgroundStyle,
		&settings.HomeTransportCard.BackgroundImageURL,
		&settings.HomeTransportCard.BackgroundImageMode,
		&settings.HomeTransportCard.IconURL,
		&settings.HomeTransportCard.Brand.Enabled,
		&settings.HomeTransportCard.Brand.Text,
		&settings.HomeTransportCard.Brand.Color,
		&settings.HomeTransportCard.Title.Enabled,
		&settings.HomeTransportCard.Title.Text,
		&settings.HomeTransportCard.Title.Color,
		&settings.HomeTransportCard.Number.Enabled,
		&settings.HomeTransportCard.Number.Text,
		&settings.HomeTransportCard.Number.Color,
		&settings.HomeTransportCard.Region.Enabled,
		&settings.HomeTransportCard.Region.Text,
		&settings.HomeTransportCard.Region.Color,
		&settings.HomeTransportCard.Ticket.Enabled,
		&settings.HomeTransportCard.Ticket.Text,
		&settings.HomeTransportCard.Ticket.Color,
		&settings.UpdatedBy, &settings.UpdatedAt,
	)
	settings.HomeTransportCard.Configured = err == nil
	settings.HomeTransportCard.UpdatedAt = settings.UpdatedAt
	return settings, err
}
