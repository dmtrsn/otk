package database

import (
	"context"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) ListCities(ctx context.Context, includeDisabled bool) ([]domain.City, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, enabled, sort_order
		FROM cities
		WHERE $1 OR enabled
		ORDER BY sort_order, name, id`, includeDisabled)
	if err != nil {
		return nil, fmt.Errorf("города: %w", err)
	}
	defer rows.Close()

	items := make([]domain.City, 0)
	for rows.Next() {
		var item domain.City
		if err := rows.Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder); err != nil {
			return nil, fmt.Errorf("город: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CityByID(ctx context.Context, id string) (domain.City, error) {
	var item domain.City
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, enabled, sort_order
		FROM cities WHERE id = $1`, id,
	).Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder)
	if err != nil {
		return domain.City{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveCity(ctx context.Context, item domain.City) (domain.City, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO cities (name, enabled, sort_order)
			VALUES ($1, $2, $3)
			RETURNING id, name, enabled, sort_order`,
			item.Name, item.Enabled, item.SortOrder)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE cities SET name = $2, enabled = $3, sort_order = $4
			WHERE id = $1
			RETURNING id, name, enabled, sort_order`,
			item.ID, item.Name, item.Enabled, item.SortOrder)
	}
	if err := row.Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder); err != nil {
		return domain.City{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteCity(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM cities WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ListTariffPeriods(
	ctx context.Context,
	includeDisabled bool,
) ([]domain.TariffPeriod, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, enabled, sort_order
		FROM tariff_periods
		WHERE $1 OR enabled
		ORDER BY sort_order, name, id`, includeDisabled)
	if err != nil {
		return nil, fmt.Errorf("периоды тарифов: %w", err)
	}
	defer rows.Close()

	items := make([]domain.TariffPeriod, 0)
	for rows.Next() {
		var item domain.TariffPeriod
		if err := rows.Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder); err != nil {
			return nil, fmt.Errorf("период тарифа: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) TariffPeriodByID(ctx context.Context, id string) (domain.TariffPeriod, error) {
	var item domain.TariffPeriod
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, enabled, sort_order
		FROM tariff_periods WHERE id = $1`, id,
	).Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder)
	if err != nil {
		return domain.TariffPeriod{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveTariffPeriod(
	ctx context.Context,
	item domain.TariffPeriod,
) (domain.TariffPeriod, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO tariff_periods (name, enabled, sort_order)
			VALUES ($1, $2, $3)
			RETURNING id, name, enabled, sort_order`,
			item.Name, item.Enabled, item.SortOrder)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE tariff_periods SET name = $2, enabled = $3, sort_order = $4
			WHERE id = $1
			RETURNING id, name, enabled, sort_order`,
			item.ID, item.Name, item.Enabled, item.SortOrder)
	}
	if err := row.Scan(&item.ID, &item.Name, &item.Enabled, &item.SortOrder); err != nil {
		return domain.TariffPeriod{}, mapError(err)
	}
	return item, nil
}

func (s *Store) DeleteTariffPeriod(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM tariff_periods WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
