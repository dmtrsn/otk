package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

type scanner interface {
	Scan(...any) error
}

const pageColumns = `
	id, slug, title, lead, body_html, parent_slug, in_menu, menu_order,
	published, meta_title, meta_description, created_at, updated_at`

func scanPage(row scanner) (domain.Page, error) {
	var page domain.Page
	err := row.Scan(
		&page.ID, &page.Slug, &page.Title, &page.Lead, &page.BodyHTML,
		&page.ParentSlug, &page.InMenu, &page.MenuOrder, &page.Published,
		&page.MetaTitle, &page.MetaDesc, &page.CreatedAt, &page.UpdatedAt,
	)
	return page, err
}

func (s *Store) Menu(ctx context.Context) ([]domain.Page, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+pageColumns+`
		FROM pages
		WHERE in_menu AND published
		ORDER BY CASE WHEN parent_slug = '' THEN 0 ELSE 1 END, parent_slug, menu_order, title`)
	if err != nil {
		return nil, fmt.Errorf("меню: %w", err)
	}
	defer rows.Close()

	pages := make([]domain.Page, 0)
	for rows.Next() {
		page, err := scanPage(rows)
		if err != nil {
			return nil, fmt.Errorf("пункт меню: %w", err)
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func (s *Store) PageBySlug(ctx context.Context, slug string, includeDraft bool) (domain.Page, error) {
	page, err := scanPage(s.pool.QueryRow(ctx, `
		SELECT `+pageColumns+`
		FROM pages WHERE slug = $1 AND (published OR $2)`, slug, includeDraft))
	if err != nil {
		return domain.Page{}, mapError(err)
	}
	return page, nil
}

func (s *Store) PageByID(ctx context.Context, id string) (domain.Page, error) {
	page, err := scanPage(s.pool.QueryRow(ctx, `
		SELECT `+pageColumns+`
		FROM pages WHERE id = $1`, id))
	if err != nil {
		return domain.Page{}, mapError(err)
	}
	return page, nil
}

func (s *Store) ListPages(ctx context.Context) ([]domain.Page, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+pageColumns+`
		FROM pages ORDER BY title, slug`)
	if err != nil {
		return nil, fmt.Errorf("список страниц: %w", err)
	}
	defer rows.Close()

	pages := make([]domain.Page, 0)
	for rows.Next() {
		page, err := scanPage(rows)
		if err != nil {
			return nil, fmt.Errorf("чтение страницы: %w", err)
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

func (s *Store) SavePage(ctx context.Context, page domain.Page) (domain.Page, error) {
	var row scanner
	if page.ID == "" {
		row = s.pool.QueryRow(ctx, `
			INSERT INTO pages (
				slug, title, lead, body_html, parent_slug, in_menu, menu_order,
				published, meta_title, meta_description
			) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			RETURNING `+pageColumns,
			page.Slug, page.Title, page.Lead, page.BodyHTML, page.ParentSlug,
			page.InMenu, page.MenuOrder, page.Published, page.MetaTitle, page.MetaDesc,
		)
	} else {
		row = s.pool.QueryRow(ctx, `
			UPDATE pages SET
				slug=$2, title=$3, lead=$4, body_html=$5, parent_slug=$6,
				in_menu=$7, menu_order=$8, published=$9, meta_title=$10,
				meta_description=$11, updated_at=now()
			WHERE id=$1
			RETURNING `+pageColumns,
			page.ID, page.Slug, page.Title, page.Lead, page.BodyHTML, page.ParentSlug,
			page.InMenu, page.MenuOrder, page.Published, page.MetaTitle, page.MetaDesc,
		)
	}
	saved, err := scanPage(row)
	if err != nil {
		return domain.Page{}, mapError(err)
	}
	return saved, nil
}

func (s *Store) DeletePage(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM pages WHERE id = $1`, id)
	if err != nil {
		mapped := mapError(err)
		if errors.Is(mapped, domain.ErrValidation) {
			return domain.ValidationErrors{{
				Field:   "_form",
				Message: "Страница используется в разделе «Навигация». Сначала удалите или измените связанные пункты.",
			}}
		}
		return mapped
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

const newsColumns = `
	n.id, COALESCE(n.category_id::text, ''), COALESCE(c.slug, ''),
	COALESCE(c.name, ''), n.slug, n.title, n.excerpt, n.body_html,
	n.cover_url, n.published, n.published_at, n.created_at, n.updated_at`

func scanNews(row scanner) (domain.NewsItem, error) {
	var item domain.NewsItem
	err := row.Scan(
		&item.ID, &item.CategoryID, &item.CategorySlug, &item.CategoryName,
		&item.Slug, &item.Title, &item.Excerpt, &item.BodyHTML, &item.CoverURL,
		&item.Published, &item.PublishedAt, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (s *Store) ListNews(
	ctx context.Context,
	limit, offset int,
	category string,
	includeDraft bool,
) ([]domain.NewsItem, int, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	var total int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM news n LEFT JOIN news_categories c ON c.id = n.category_id
		WHERE (n.published OR $1) AND ($2 = '' OR c.slug = $2)`,
		includeDraft, category,
	).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("подсчёт новостей: %w", err)
	}

	rows, err := s.pool.Query(ctx, `
		SELECT `+newsColumns+`
		FROM news n LEFT JOIN news_categories c ON c.id = n.category_id
		WHERE (n.published OR $1) AND ($2 = '' OR c.slug = $2)
		ORDER BY n.published_at DESC, n.created_at DESC
		LIMIT $3 OFFSET $4`,
		includeDraft, category, limit, offset,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("список новостей: %w", err)
	}
	defer rows.Close()

	items := make([]domain.NewsItem, 0)
	for rows.Next() {
		item, err := scanNews(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("чтение новости: %w", err)
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (s *Store) NewsBySlug(ctx context.Context, slug string, includeDraft bool) (domain.NewsItem, error) {
	item, err := scanNews(s.pool.QueryRow(ctx, `
		SELECT `+newsColumns+`
		FROM news n LEFT JOIN news_categories c ON c.id = n.category_id
		WHERE n.slug = $1 AND (n.published OR $2)`, slug, includeDraft))
	if err != nil {
		return domain.NewsItem{}, mapError(err)
	}
	return item, nil
}

func (s *Store) NewsByID(ctx context.Context, id string) (domain.NewsItem, error) {
	item, err := scanNews(s.pool.QueryRow(ctx, `
		SELECT `+newsColumns+`
		FROM news n LEFT JOIN news_categories c ON c.id = n.category_id
		WHERE n.id = $1`, id))
	if err != nil {
		return domain.NewsItem{}, mapError(err)
	}
	return item, nil
}

func (s *Store) SaveNews(ctx context.Context, item domain.NewsItem) (domain.NewsItem, error) {
	var row scanner
	if item.ID == "" {
		row = s.pool.QueryRow(ctx, `
			WITH saved AS (
				INSERT INTO news (
					category_id, slug, title, excerpt, body_html, cover_url,
					published, published_at
				) VALUES (NULLIF($1, '')::uuid,$2,$3,$4,$5,$6,$7,$8)
				RETURNING *
			)
			SELECT `+newsColumns+`
			FROM saved n LEFT JOIN news_categories c ON c.id = n.category_id`,
			item.CategoryID, item.Slug, item.Title, item.Excerpt, item.BodyHTML,
			item.CoverURL, item.Published, item.PublishedAt,
		)
	} else {
		row = s.pool.QueryRow(ctx, `
			WITH saved AS (
				UPDATE news SET
					category_id=NULLIF($2, '')::uuid, slug=$3, title=$4, excerpt=$5,
					body_html=$6, cover_url=$7, published=$8, published_at=$9,
					updated_at=now()
				WHERE id=$1 RETURNING *
			)
			SELECT `+newsColumns+`
			FROM saved n LEFT JOIN news_categories c ON c.id = n.category_id`,
			item.ID, item.CategoryID, item.Slug, item.Title, item.Excerpt,
			item.BodyHTML, item.CoverURL, item.Published, item.PublishedAt,
		)
	}
	saved, err := scanNews(row)
	if err != nil {
		return domain.NewsItem{}, mapError(err)
	}
	return saved, nil
}

func (s *Store) DeleteNews(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM news WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) ListNewsCategories(ctx context.Context) ([]domain.NewsCategory, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, slug, name FROM news_categories ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("категории новостей: %w", err)
	}
	defer rows.Close()

	items := make([]domain.NewsCategory, 0)
	for rows.Next() {
		var item domain.NewsCategory
		if err := rows.Scan(&item.ID, &item.Slug, &item.Name); err != nil {
			return nil, fmt.Errorf("категория новостей: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ListFAQs(ctx context.Context, includeDraft bool) ([]domain.FAQ, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, question, answer, sort_order, published
		FROM faqs WHERE published OR $1 ORDER BY sort_order, question`, includeDraft)
	if err != nil {
		return nil, fmt.Errorf("частые вопросы: %w", err)
	}
	defer rows.Close()

	items := make([]domain.FAQ, 0)
	for rows.Next() {
		var item domain.FAQ
		if err := rows.Scan(&item.ID, &item.Question, &item.Answer, &item.SortOrder, &item.Published); err != nil {
			return nil, fmt.Errorf("частый вопрос: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ListDocuments(ctx context.Context, includeDraft bool) ([]domain.Document, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, title, description, file_url, file_type, file_size,
		       sort_order, published, updated_at
		FROM documents WHERE published OR $1 ORDER BY sort_order, title`, includeDraft)
	if err != nil {
		return nil, fmt.Errorf("документы: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Document, 0)
	for rows.Next() {
		var item domain.Document
		if err := rows.Scan(
			&item.ID, &item.Title, &item.Description, &item.FileURL, &item.FileType,
			&item.FileSize, &item.SortOrder, &item.Published, &item.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("документ: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ListOffices(ctx context.Context) ([]domain.Office, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, city, name, address, phone, email, working_time,
		       latitude, longitude, sort_order
		FROM offices ORDER BY sort_order, city, name`)
	if err != nil {
		return nil, fmt.Errorf("офисы: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Office, 0)
	for rows.Next() {
		var item domain.Office
		if err := rows.Scan(
			&item.ID, &item.City, &item.Name, &item.Address, &item.Phone,
			&item.Email, &item.WorkingTime, &item.Latitude, &item.Longitude,
			&item.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("офис: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ListCardProducts(ctx context.Context, city string) ([]domain.CardProduct, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, city, slug, name, audience, description, accent, image_url, sort_order, published
		FROM card_products
		WHERE published AND ($1 = '' OR city = $1)
		ORDER BY sort_order, name`, city)
	if err != nil {
		return nil, fmt.Errorf("виды карт: %w", err)
	}
	defer rows.Close()

	items := make([]domain.CardProduct, 0)
	for rows.Next() {
		var item domain.CardProduct
		if err := rows.Scan(
			&item.ID, &item.City, &item.Slug, &item.Name, &item.Audience,
			&item.Description, &item.Accent, &item.ImageURL, &item.SortOrder, &item.Published,
		); err != nil {
			return nil, fmt.Errorf("вид карты: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) ListTariffs(ctx context.Context, city string) ([]domain.Tariff, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, city, name, description, price_kopeks, period, sort_order, published
		FROM tariffs
		WHERE published AND ($1 = '' OR city = $1)
		ORDER BY sort_order, name`, city)
	if err != nil {
		return nil, fmt.Errorf("тарифы: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Tariff, 0)
	for rows.Next() {
		var item domain.Tariff
		if err := rows.Scan(
			&item.ID, &item.City, &item.Name, &item.Description, &item.PriceKopeks,
			&item.Period, &item.SortOrder, &item.Published,
		); err != nil {
			return nil, fmt.Errorf("тариф: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
