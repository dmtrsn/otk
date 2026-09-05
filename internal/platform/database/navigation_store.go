package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

const navigationColumns = `
	n.id, n.label, n.target_type, COALESCE(n.page_id::text, ''),
	COALESCE(p.title, ''), COALESCE(p.slug, ''), COALESCE(p.published, false),
	n.custom_url, COALESCE(n.parent_id::text, ''), n.sort_order, n.enabled,
	n.open_new_tab, n.created_at, n.updated_at`

func scanNavigationItem(row scanner) (domain.NavigationItem, error) {
	var item domain.NavigationItem
	err := row.Scan(
		&item.ID, &item.Label, &item.TargetType, &item.PageID,
		&item.PageTitle, &item.PageSlug, &item.PagePublished, &item.CustomURL,
		&item.ParentID, &item.SortOrder, &item.Enabled, &item.OpenNewTab,
		&item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (s *Store) ListNavigationItems(ctx context.Context) ([]domain.NavigationItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+navigationColumns+`
		FROM navigation_items n
		LEFT JOIN pages p ON p.id = n.page_id
		ORDER BY n.parent_id NULLS FIRST, n.sort_order, n.id`)
	if err != nil {
		return nil, fmt.Errorf("список навигации: %w", err)
	}
	defer rows.Close()

	items := make([]domain.NavigationItem, 0)
	for rows.Next() {
		item, scanErr := scanNavigationItem(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("чтение пункта навигации: %w", scanErr)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) NavigationItemByID(ctx context.Context, id string) (domain.NavigationItem, error) {
	item, err := scanNavigationItem(s.pool.QueryRow(ctx, `
		SELECT `+navigationColumns+`
		FROM navigation_items n
		LEFT JOIN pages p ON p.id = n.page_id
		WHERE n.id = $1`, id))
	if err != nil {
		return domain.NavigationItem{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveNavigationItem(
	ctx context.Context,
	item domain.NavigationItem,
) (domain.NavigationItem, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			WITH saved AS (
				INSERT INTO navigation_items (
					label, target_type, page_id, custom_url, parent_id,
					sort_order, enabled, open_new_tab
				) VALUES ($1,$2,NULLIF($3, '')::uuid,$4,NULLIF($5, '')::uuid,$6,$7,$8)
				RETURNING *
			)
			SELECT `+navigationColumns+`
			FROM saved n LEFT JOIN pages p ON p.id = n.page_id`,
			item.Label, item.TargetType, item.PageID, item.CustomURL, item.ParentID,
			item.SortOrder, item.Enabled, item.OpenNewTab,
		)
	} else {
		row = s.pool.QueryRow(ctx, `
			WITH saved AS (
				UPDATE navigation_items SET
					label=$2, target_type=$3, page_id=NULLIF($4, '')::uuid,
					custom_url=$5, parent_id=NULLIF($6, '')::uuid,
					sort_order=$7, enabled=$8, open_new_tab=$9, updated_at=now()
				WHERE id=$1
				RETURNING *
			)
			SELECT `+navigationColumns+`
			FROM saved n LEFT JOIN pages p ON p.id = n.page_id`,
			item.ID, item.Label, item.TargetType, item.PageID, item.CustomURL,
			item.ParentID, item.SortOrder, item.Enabled, item.OpenNewTab,
		)
	}
	saved, err := scanNavigationItem(row)
	if err != nil {
		return domain.NavigationItem{}, mapError(err)
	}
	return saved, nil
}

func (s *Store) DeleteNavigationItem(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM navigation_items WHERE id = $1`, id)
	if err != nil {
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrValidation) {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Сначала переместите или удалите дочерние пункты этого раздела.",
			}}
		}
		return mapped
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ReorderNavigationItems(ctx context.Context, parentID string, orderedIDs []string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("начало изменения порядка навигации: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for index, id := range orderedIDs {
		tag, updateErr := tx.Exec(ctx, `
			UPDATE navigation_items
			SET sort_order = $3, updated_at = now()
			WHERE id = $1
			  AND parent_id IS NOT DISTINCT FROM NULLIF($2, '')::uuid`,
			id, parentID, (index+1)*10,
		)
		if updateErr != nil {
			return fmt.Errorf("изменение порядка навигации: %w", updateErr)
		}
		if tag.RowsAffected() != 1 {
			return domain.ErrValidation
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("сохранение порядка навигации: %w", err)
	}
	return nil
}

func (s *Store) NavigationReferenceCount(ctx context.Context, pageID string) (int, error) {
	var count int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*)::int FROM navigation_items WHERE page_id = $1`, pageID,
	).Scan(&count); err != nil {
		return 0, fmt.Errorf("проверка ссылок навигации: %w", err)
	}
	return count, nil
}
