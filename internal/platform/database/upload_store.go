package database

import (
	"context"
	"fmt"

	"github.com/sotk/site/internal/core/domain"
)

func (s *Store) SaveUpload(ctx context.Context, upload domain.Upload) (domain.Upload, error) {
	var uploader any
	if upload.UploaderID != "" {
		uploader = upload.UploaderID
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO uploads (url, title, original_name, mime_type, size_bytes, uploader_id, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, COALESCE(NULLIF($7, '0001-01-01'::timestamptz), now()))
		ON CONFLICT (url) DO UPDATE SET
			title = EXCLUDED.title,
			original_name = EXCLUDED.original_name,
			mime_type = EXCLUDED.mime_type,
			size_bytes = EXCLUDED.size_bytes,
			uploader_id = COALESCE(uploads.uploader_id, EXCLUDED.uploader_id)
		RETURNING id, url, title, original_name, mime_type, size_bytes,
			COALESCE(uploader_id::text, ''), created_at`,
		upload.URL, upload.Title, upload.Name, upload.MIMEType, upload.Size,
		uploader, upload.CreatedAt,
	).Scan(
		&upload.ID, &upload.URL, &upload.Title, &upload.Name, &upload.MIMEType,
		&upload.Size, &upload.UploaderID, &upload.CreatedAt,
	)
	if err != nil {
		return domain.Upload{}, mapError(err)
	}
	return upload, nil
}

func (s *Store) ListUploads(ctx context.Context) ([]domain.Upload, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.url, u.title, u.original_name, u.mime_type, u.size_bytes,
			COALESCE(u.uploader_id::text, ''), COALESCE(users.login, ''), u.created_at
		FROM uploads u
		LEFT JOIN users ON users.id = u.uploader_id
		ORDER BY u.created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("список файлов: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Upload, 0)
	for rows.Next() {
		var item domain.Upload
		if err := rows.Scan(
			&item.ID, &item.URL, &item.Title, &item.Name, &item.MIMEType, &item.Size,
			&item.UploaderID, &item.UploaderLogin, &item.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("файл: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
