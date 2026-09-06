package database

import (
	"context"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) FAQByID(ctx context.Context, id string) (domain.FAQ, error) {
	var item domain.FAQ
	err := s.pool.QueryRow(ctx, `
		SELECT id, question, answer, sort_order, published
		FROM faqs WHERE id = $1`, id,
	).Scan(&item.ID, &item.Question, &item.Answer, &item.SortOrder, &item.Published)
	if err != nil {
		return domain.FAQ{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveFAQ(ctx context.Context, item domain.FAQ) (domain.FAQ, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO faqs (question, answer, sort_order, published)
			VALUES ($1,$2,$3,$4)
			RETURNING id, question, answer, sort_order, published`,
			item.Question, item.Answer, item.SortOrder, item.Published)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE faqs SET question=$2, answer=$3, sort_order=$4, published=$5
			WHERE id=$1
			RETURNING id, question, answer, sort_order, published`,
			item.ID, item.Question, item.Answer, item.SortOrder, item.Published)
	}
	if err := row.Scan(&item.ID, &item.Question, &item.Answer, &item.SortOrder, &item.Published); err != nil {
		return domain.FAQ{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteFAQ(ctx context.Context, id string) error {
	return s.deleteCatalogRow(ctx, "faqs", id)
}

func (s *Store) DocumentByID(ctx context.Context, id string) (domain.Document, error) {
	var item domain.Document
	err := s.pool.QueryRow(ctx, `
		SELECT id, title, description, file_url, file_type, file_size,
		       sort_order, published, updated_at
		FROM documents WHERE id = $1`, id,
	).Scan(
		&item.ID, &item.Title, &item.Description, &item.FileURL,
		&item.FileType, &item.FileSize, &item.SortOrder, &item.Published,
		&item.UpdatedAt,
	)
	if err != nil {
		return domain.Document{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveDocument(ctx context.Context, item domain.Document) (domain.Document, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO documents (
				title, description, file_url, file_type, file_size, sort_order, published
			) VALUES ($1,$2,$3,$4,$5,$6,$7)
			RETURNING id, title, description, file_url, file_type, file_size,
			          sort_order, published, updated_at`,
			item.Title, item.Description, item.FileURL, item.FileType,
			item.FileSize, item.SortOrder, item.Published)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE documents SET
				title=$2, description=$3, file_url=$4, file_type=$5,
				file_size=$6, sort_order=$7, published=$8, updated_at=now()
			WHERE id=$1
			RETURNING id, title, description, file_url, file_type, file_size,
			          sort_order, published, updated_at`,
			item.ID, item.Title, item.Description, item.FileURL, item.FileType,
			item.FileSize, item.SortOrder, item.Published)
	}
	if err := row.Scan(
		&item.ID, &item.Title, &item.Description, &item.FileURL,
		&item.FileType, &item.FileSize, &item.SortOrder, &item.Published,
		&item.UpdatedAt,
	); err != nil {
		return domain.Document{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteDocument(ctx context.Context, id string) error {
	return s.deleteCatalogRow(ctx, "documents", id)
}

func (s *Store) OfficeByID(ctx context.Context, id string) (domain.Office, error) {
	var item domain.Office
	err := s.pool.QueryRow(ctx, `
		SELECT item.id, item.city_id, city.name, item.name, item.address,
		       item.phone, item.email, item.working_time, item.latitude,
		       item.longitude, item.sort_order
		FROM offices item
		JOIN cities city ON city.id = item.city_id
		WHERE item.id = $1`, id,
	).Scan(
		&item.ID, &item.CityID, &item.City, &item.Name, &item.Address,
		&item.Phone, &item.Email, &item.WorkingTime, &item.Latitude,
		&item.Longitude, &item.SortOrder,
	)
	if err != nil {
		return domain.Office{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveOffice(ctx context.Context, item domain.Office) (domain.Office, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO offices (
				city_id, name, address, phone, email, working_time,
				latitude, longitude, sort_order
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
			RETURNING id, city_id, name, address, phone, email, working_time,
			          latitude, longitude, sort_order`,
			item.CityID, item.Name, item.Address, item.Phone, item.Email,
			item.WorkingTime, item.Latitude, item.Longitude, item.SortOrder)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE offices SET
				city_id=$2, name=$3, address=$4, phone=$5, email=$6,
				working_time=$7, latitude=$8, longitude=$9, sort_order=$10
			WHERE id=$1
			RETURNING id, city_id, name, address, phone, email, working_time,
			          latitude, longitude, sort_order`,
			item.ID, item.CityID, item.Name, item.Address, item.Phone, item.Email,
			item.WorkingTime, item.Latitude, item.Longitude, item.SortOrder)
	}
	if err := row.Scan(
		&item.ID, &item.CityID, &item.Name, &item.Address, &item.Phone,
		&item.Email, &item.WorkingTime, &item.Latitude, &item.Longitude, &item.SortOrder,
	); err != nil {
		return domain.Office{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteOffice(ctx context.Context, id string) error {
	return s.deleteCatalogRow(ctx, "offices", id)
}

func (s *Store) ListAllCardProducts(ctx context.Context) ([]domain.CardProduct, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT item.id, item.city_id, city.name, item.slug, item.name,
		       item.audience, item.description, item.image_url,
		       item.sort_order, item.published
		FROM card_products item
		JOIN cities city ON city.id = item.city_id
		ORDER BY item.sort_order, city.name, item.name`)
	if err != nil {
		return nil, fmt.Errorf("все виды карт: %w", err)
	}
	defer rows.Close()
	items := make([]domain.CardProduct, 0)
	for rows.Next() {
		var item domain.CardProduct
		if err := rows.Scan(
			&item.ID, &item.CityID, &item.City, &item.Slug, &item.Name, &item.Audience,
			&item.Description, &item.ImageURL, &item.SortOrder, &item.Published,
		); err != nil {
			return nil, fmt.Errorf("вид карты: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CardProductByID(ctx context.Context, id string) (domain.CardProduct, error) {
	var item domain.CardProduct
	err := s.pool.QueryRow(ctx, `
		SELECT item.id, item.city_id, city.name, item.slug, item.name,
		       item.audience, item.description, item.image_url,
		       item.sort_order, item.published
		FROM card_products item
		JOIN cities city ON city.id = item.city_id
		WHERE item.id = $1`, id,
	).Scan(
		&item.ID, &item.CityID, &item.City, &item.Slug, &item.Name, &item.Audience,
		&item.Description, &item.ImageURL, &item.SortOrder, &item.Published,
	)
	if err != nil {
		return domain.CardProduct{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveCardProduct(ctx context.Context, item domain.CardProduct) (domain.CardProduct, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO card_products (
				city_id, slug, name, audience, description, image_url, sort_order, published
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
			RETURNING id, city_id, slug, name, audience, description, image_url, sort_order, published`,
			item.CityID, item.Slug, item.Name, item.Audience, item.Description,
			item.ImageURL, item.SortOrder, item.Published)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE card_products SET
				city_id=$2, slug=$3, name=$4, audience=$5, description=$6,
				image_url=$7, sort_order=$8, published=$9
			WHERE id=$1
			RETURNING id, city_id, slug, name, audience, description, image_url, sort_order, published`,
			item.ID, item.CityID, item.Slug, item.Name, item.Audience,
			item.Description, item.ImageURL, item.SortOrder, item.Published)
	}
	if err := row.Scan(
		&item.ID, &item.CityID, &item.Slug, &item.Name, &item.Audience,
		&item.Description, &item.ImageURL, &item.SortOrder, &item.Published,
	); err != nil {
		return domain.CardProduct{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteCardProduct(ctx context.Context, id string) error {
	return s.deleteCatalogRow(ctx, "card_products", id)
}

func (s *Store) ListAllTariffs(ctx context.Context) ([]domain.Tariff, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT item.id, item.city_id, city.name, item.name, item.description,
		       item.price_kopeks, item.period_id, period.name,
		       item.sort_order, item.published
		FROM tariffs item
		JOIN cities city ON city.id = item.city_id
		JOIN tariff_periods period ON period.id = item.period_id
		ORDER BY item.sort_order, city.name, item.name`)
	if err != nil {
		return nil, fmt.Errorf("все тарифы: %w", err)
	}
	defer rows.Close()
	items := make([]domain.Tariff, 0)
	for rows.Next() {
		var item domain.Tariff
		if err := rows.Scan(
			&item.ID, &item.CityID, &item.City, &item.Name, &item.Description,
			&item.PriceKopeks, &item.PeriodID, &item.Period, &item.SortOrder, &item.Published,
		); err != nil {
			return nil, fmt.Errorf("тариф: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) TariffByID(ctx context.Context, id string) (domain.Tariff, error) {
	var item domain.Tariff
	err := s.pool.QueryRow(ctx, `
		SELECT item.id, item.city_id, city.name, item.name, item.description,
		       item.price_kopeks, item.period_id, period.name,
		       item.sort_order, item.published
		FROM tariffs item
		JOIN cities city ON city.id = item.city_id
		JOIN tariff_periods period ON period.id = item.period_id
		WHERE item.id = $1`, id,
	).Scan(
		&item.ID, &item.CityID, &item.City, &item.Name, &item.Description,
		&item.PriceKopeks, &item.PeriodID, &item.Period, &item.SortOrder, &item.Published,
	)
	if err != nil {
		return domain.Tariff{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveTariff(ctx context.Context, item domain.Tariff) (domain.Tariff, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO tariffs (
				city_id, name, description, price_kopeks, period_id, sort_order, published
			) VALUES ($1,$2,$3,$4,$5,$6,$7)
			RETURNING id, city_id, name, description, price_kopeks, period_id, sort_order, published`,
			item.CityID, item.Name, item.Description, item.PriceKopeks,
			item.PeriodID, item.SortOrder, item.Published)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE tariffs SET
				city_id=$2, name=$3, description=$4, price_kopeks=$5,
				period_id=$6, sort_order=$7, published=$8
			WHERE id=$1
			RETURNING id, city_id, name, description, price_kopeks, period_id, sort_order, published`,
			item.ID, item.CityID, item.Name, item.Description, item.PriceKopeks,
			item.PeriodID, item.SortOrder, item.Published)
	}
	if err := row.Scan(
		&item.ID, &item.CityID, &item.Name, &item.Description,
		&item.PriceKopeks, &item.PeriodID, &item.SortOrder, &item.Published,
	); err != nil {
		return domain.Tariff{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteTariff(ctx context.Context, id string) error {
	return s.deleteCatalogRow(ctx, "tariffs", id)
}

func (s *Store) deleteCatalogRow(ctx context.Context, table, id string) error {
	queries := map[string]string{
		"faqs":          `DELETE FROM faqs WHERE id = $1`,
		"documents":     `DELETE FROM documents WHERE id = $1`,
		"offices":       `DELETE FROM offices WHERE id = $1`,
		"card_products": `DELETE FROM card_products WHERE id = $1`,
		"tariffs":       `DELETE FROM tariffs WHERE id = $1`,
	}
	query, ok := queries[table]
	if !ok {
		return fmt.Errorf("неизвестный справочник %q", table)
	}
	tag, err := s.pool.Exec(ctx, query, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
