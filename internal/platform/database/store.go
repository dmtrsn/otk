package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/sotk/site/internal/core/domain"
)

type Store struct {
	pool *pgxpool.Pool
}

const userColumns = `
	id, login, email, password_hash, role, active, created_at, updated_at, deleted_at`

const userListSearchPredicate = `($1 = ''
		       OR strpos(lower(login), lower($1)) > 0
		       OR strpos(lower(email), lower($1)) > 0)`

const userListOrderAndPagination = `ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3`

const auditListFilterPredicate = `WHERE ($1::timestamptz IS NULL OR a.created_at >= $1)
	  AND ($2::timestamptz IS NULL OR a.created_at < $2)`

const auditListOrderAndPagination = `ORDER BY a.created_at %s, a.id %s
		LIMIT $3 OFFSET $4`

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	err := s.pool.QueryRow(ctx, `
		INSERT INTO users (login, email, password_hash, role, active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`,
		user.Login, user.Email, user.PasswordHash, user.Role, user.Active,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return domain.User{}, mapError(err)
	}
	return user, nil
}

func (s *Store) UserByLoginOrEmail(ctx context.Context, value string) (domain.User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE (lower(login) = lower($1) OR lower(email) = lower($1))
		  AND deleted_at IS NULL
		LIMIT 1`, value))
	if err != nil {
		return domain.User{}, mapError(err)
	}
	return user, nil
}

func (s *Store) UserByID(ctx context.Context, id string) (domain.User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `
		SELECT `+userColumns+`
		FROM users WHERE id = $1`, id))
	if err != nil {
		return domain.User{}, mapError(err)
	}
	return user, nil
}

func (s *Store) ListUsers(ctx context.Context, limit int) ([]domain.User, error) {
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("список пользователей: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("чтение пользователя: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *Store) CountUsers(ctx context.Context, filter domain.UserListFilter) (int, error) {
	var total int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM users
		WHERE `+userDeletionPredicate(filter.Deleted)+`
		  AND `+userListSearchPredicate,
		strings.TrimSpace(filter.Search),
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("подсчёт пользователей: %w", err)
	}
	return total, nil
}

func (s *Store) ListUsersPage(
	ctx context.Context,
	filter domain.UserListFilter,
	limit, offset int,
) ([]domain.User, error) {
	if limit <= 0 || limit > 20 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+userColumns+`
		FROM users
		WHERE `+userDeletionPredicate(filter.Deleted)+`
		  AND `+userListSearchPredicate+`
		`+userListOrderAndPagination,
		strings.TrimSpace(filter.Search), limit, offset,
	)
	if err != nil {
		return nil, fmt.Errorf("список пользователей: %w", err)
	}
	defer rows.Close()

	users := make([]domain.User, 0, limit)
	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("чтение пользователя: %w", err)
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func userDeletionPredicate(deleted bool) string {
	if deleted {
		return "deleted_at IS NOT NULL"
	}
	return "deleted_at IS NULL"
}

func (s *Store) SetUserActive(ctx context.Context, id string, active bool) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users SET active = $2, updated_at = now()
		WHERE id = $1 AND deleted_at IS NULL`, id, active)
	if err != nil {
		return fmt.Errorf("изменение пользователя: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) SoftDeleteUser(ctx context.Context, id string, deletedAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE users
		SET active = false, deleted_at = $2, updated_at = $2
		WHERE id = $1 AND deleted_at IS NULL`, id, deletedAt)
	if err != nil {
		return fmt.Errorf("удаление пользователя: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) EnsureAdmin(ctx context.Context, admin domain.User) error {
	var exists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE lower(login) = lower($1))`,
		admin.Login,
	).Scan(&exists); err != nil {
		return fmt.Errorf("проверка администратора: %w", err)
	}
	if exists {
		return nil
	}
	_, err := s.CreateUser(ctx, admin)
	if err != nil {
		return fmt.Errorf("создание администратора: %w", err)
	}
	return nil
}

func (s *Store) CreateSession(ctx context.Context, session domain.Session) error {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at, ip, user_agent, created_at)
		SELECT $1, u.id, $3, NULLIF($4, '')::inet, $5, $6
		FROM users u
		WHERE u.id = $2 AND u.active AND u.deleted_at IS NULL`,
		session.TokenHash, session.UserID, session.ExpiresAt,
		session.IP, session.UserAgent, session.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("создание сессии: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrUnauthorized
	}
	return nil
}

func (s *Store) UserBySession(ctx context.Context, tokenHash []byte, now time.Time) (domain.User, error) {
	user, err := scanUser(s.pool.QueryRow(ctx, `
		SELECT u.id, u.login, u.email, u.password_hash, u.role, u.active,
		       u.created_at, u.updated_at, u.deleted_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > $2
		  AND u.active AND u.deleted_at IS NULL`, tokenHash, now))
	if err != nil {
		return domain.User{}, mapError(err)
	}
	return user, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, tokenHash)
	if err != nil {
		return fmt.Errorf("удаление сессии: %w", err)
	}
	return nil
}

func (s *Store) DeleteUserSessions(ctx context.Context, userID string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	if err != nil {
		return fmt.Errorf("удаление сессий пользователя: %w", err)
	}
	return nil
}

func (s *Store) PruneSessions(ctx context.Context, before time.Time) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= $1`, before)
	if err != nil {
		return fmt.Errorf("очистка сессий: %w", err)
	}
	return nil
}

func (s *Store) AppendAudit(ctx context.Context, entry domain.AuditEntry) error {
	metadata, err := json.Marshal(entry.Metadata)
	if err != nil {
		return fmt.Errorf("кодирование аудита: %w", err)
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO audit_log (actor_id, action, entity, entity_id, metadata, ip, created_at)
		VALUES (NULLIF($1, '')::uuid, $2, $3, $4, $5, NULLIF($6, '')::inet, $7)`,
		entry.ActorID, entry.Action, entry.Entity, entry.EntityID, metadata, entry.IP, entry.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("запись аудита: %w", err)
	}
	return nil
}

func (s *Store) ListAudit(ctx context.Context, limit int) ([]domain.AuditEntry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, COALESCE(a.actor_id::text, ''), COALESCE(u.login, ''),
		       a.action, a.entity, a.entity_id, a.metadata,
		       COALESCE(host(a.ip), ''), a.created_at
		FROM audit_log a
		LEFT JOIN users u ON u.id = a.actor_id
		ORDER BY a.created_at DESC, a.id DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("чтение аудита: %w", err)
	}
	defer rows.Close()
	return scanAuditRows(rows)
}

func (s *Store) CountAudit(ctx context.Context, filter domain.AuditListFilter) (int, error) {
	var total int
	from, to := auditFilterBounds(filter)
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM audit_log a `+auditListFilterPredicate, from, to).Scan(&total); err != nil {
		return 0, fmt.Errorf("подсчёт аудита: %w", err)
	}
	return total, nil
}

func (s *Store) ListAuditPage(ctx context.Context, filter domain.AuditListFilter, limit, offset int) ([]domain.AuditEntry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	order := "DESC"
	if filter.Ascending {
		order = "ASC"
	}
	from, to := auditFilterBounds(filter)
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, COALESCE(a.actor_id::text, ''), COALESCE(u.login, ''),
		       a.action, a.entity, a.entity_id, a.metadata,
		       COALESCE(host(a.ip), ''), a.created_at
		FROM audit_log a
		LEFT JOIN users u ON u.id = a.actor_id
		`+auditListFilterPredicate+`
		`+fmt.Sprintf(auditListOrderAndPagination, order, order), from, to, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("чтение страницы аудита: %w", err)
	}
	defer rows.Close()
	return scanAuditRows(rows)
}

func auditFilterBounds(filter domain.AuditListFilter) (any, any) {
	var from, to any
	if !filter.From.IsZero() {
		from = filter.From
	}
	if !filter.To.IsZero() {
		to = filter.To
	}
	return from, to
}

func (s *Store) ListAuditByActor(ctx context.Context, actorID string, limit int, action string, ascending bool) ([]domain.AuditEntry, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	order := "DESC"
	if ascending {
		order = "ASC"
	}
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, COALESCE(a.actor_id::text, ''), COALESCE(u.login, ''),
		       a.action, a.entity, a.entity_id, a.metadata,
		       COALESCE(host(a.ip), ''), a.created_at
		FROM audit_log a
		LEFT JOIN users u ON u.id = a.actor_id
		WHERE a.actor_id = $1::uuid
		  AND ($2 = '' OR a.action = $2)
		ORDER BY a.created_at `+order+`
		LIMIT $3`, actorID, action, limit)
	if err != nil {
		return nil, fmt.Errorf("чтение аудита пользователя: %w", err)
	}
	defer rows.Close()
	return scanAuditRows(rows)
}

func (s *Store) ListAuditActionsByActor(ctx context.Context, actorID string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT action
		FROM audit_log
		WHERE actor_id = $1::uuid
		ORDER BY action`, actorID)
	if err != nil {
		return nil, fmt.Errorf("чтение типов действий: %w", err)
	}
	defer rows.Close()
	actions := make([]string, 0)
	for rows.Next() {
		var action string
		if err := rows.Scan(&action); err != nil {
			return nil, fmt.Errorf("тип действия: %w", err)
		}
		actions = append(actions, action)
	}
	return actions, rows.Err()
}

func (s *Store) AuditSummaryByActor(ctx context.Context, actorID string) (domain.UserAuditSummary, error) {
	var summary domain.UserAuditSummary
	var lastAction, lastLogin *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int,
		       COUNT(*) FILTER (WHERE action = 'login')::int,
		       MAX(created_at),
		       MAX(created_at) FILTER (WHERE action = 'login')
		FROM audit_log
		WHERE actor_id = $1::uuid`, actorID,
	).Scan(&summary.TotalActions, &summary.LoginCount, &lastAction, &lastLogin)
	if err != nil {
		return domain.UserAuditSummary{}, fmt.Errorf("сводка аудита: %w", err)
	}
	if lastAction != nil {
		summary.LastActionAt = *lastAction
	}
	if lastLogin != nil {
		summary.LastLoginAt = *lastLogin
	}
	return summary, nil
}

func scanAuditRows(rows pgx.Rows) ([]domain.AuditEntry, error) {
	entries := make([]domain.AuditEntry, 0)
	for rows.Next() {
		var entry domain.AuditEntry
		var metadata []byte
		if err := rows.Scan(
			&entry.ID, &entry.ActorID, &entry.ActorLogin, &entry.Action, &entry.Entity,
			&entry.EntityID, &metadata, &entry.IP, &entry.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("строка аудита: %w", err)
		}
		_ = json.Unmarshal(metadata, &entry.Metadata)
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func scanUser(row scanner) (domain.User, error) {
	var user domain.User
	err := row.Scan(
		&user.ID, &user.Login, &user.Email, &user.PasswordHash, &user.Role,
		&user.Active, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	return user, err
}

func mapError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) {
		switch postgresError.Code {
		case "23505":
			return domain.ErrConflict
		case "23503", "23514":
			return domain.ErrValidation
		}
	}
	return err
}
