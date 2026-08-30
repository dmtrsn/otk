package database

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/sotk/site/internal/core/domain"
)

const feedbackColumns = `
	f.id, f.name, f.email, f.phone, f.topic, f.message, f.status,
	COALESCE(f.assigned_to::text, ''), COALESCE(u.login, ''),
	f.created_at, f.updated_at`

func (s *Store) CreateFeedback(ctx context.Context, feedback domain.Feedback) (domain.Feedback, error) {
	if feedback.Status == "" {
		feedback.Status = domain.FeedbackNew
	}
	err := s.pool.QueryRow(ctx, `
		INSERT INTO feedback (name, email, phone, topic, message, status)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, created_at, updated_at`,
		feedback.Name, feedback.Email, feedback.Phone, feedback.Topic,
		feedback.Message, feedback.Status,
	).Scan(&feedback.ID, &feedback.CreatedAt, &feedback.UpdatedAt)
	if err != nil {
		return domain.Feedback{}, mapError(err)
	}
	return feedback, nil
}

func (s *Store) ListFeedback(ctx context.Context, filter domain.FeedbackFilter) ([]domain.Feedback, error) {
	limit := filter.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	status := string(filter.Status)
	assignee := strings.TrimSpace(filter.AssignedTo)
	rows, err := s.pool.Query(ctx, `
		SELECT `+feedbackColumns+`
		FROM feedback f
		LEFT JOIN users u ON u.id = f.assigned_to
		WHERE ($1 = '' OR f.status = $1)
		  AND ($2 = '' OR f.assigned_to = $2::uuid)
		  AND (NOT $4 OR f.status IN ('new', 'in_progress'))
		ORDER BY
		  CASE f.status
		    WHEN 'new' THEN 0
		    WHEN 'in_progress' THEN 1
		    ELSE 2
		  END,
		  f.created_at DESC
		LIMIT $3`, status, assignee, limit, filter.OpenOnly)
	if err != nil {
		return nil, fmt.Errorf("список обращений: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Feedback, 0)
	for rows.Next() {
		item, err := scanFeedback(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CountFeedback(ctx context.Context, assigneeID string) (domain.FeedbackCounts, error) {
	var counts domain.FeedbackCounts
	err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*)::int,
		       COUNT(*) FILTER (WHERE status = 'new')::int,
		       COUNT(*) FILTER (WHERE status = 'in_progress')::int,
		       COUNT(*) FILTER (WHERE status = 'closed')::int,
		       COUNT(*) FILTER (WHERE status = 'in_progress' AND assigned_to = NULLIF($1, '')::uuid)::int
		FROM feedback`, strings.TrimSpace(assigneeID),
	).Scan(&counts.Total, &counts.New, &counts.InProgress, &counts.Closed, &counts.Mine)
	if err != nil {
		return domain.FeedbackCounts{}, fmt.Errorf("счётчики обращений: %w", err)
	}
	return counts, nil
}

func (s *Store) FeedbackByID(ctx context.Context, id string) (domain.Feedback, error) {
	item, err := scanFeedback(s.pool.QueryRow(ctx, `
		SELECT `+feedbackColumns+`
		FROM feedback f
		LEFT JOIN users u ON u.id = f.assigned_to
		WHERE f.id = $1`, id))
	if err != nil {
		return domain.Feedback{}, mapError(err)
	}
	return item, nil
}

func (s *Store) UpdateFeedback(
	ctx context.Context,
	id string,
	status domain.FeedbackStatus,
	assignedToID string,
	updatedAt time.Time,
) error {
	var assigned any
	if strings.TrimSpace(assignedToID) == "" {
		assigned = nil
	} else {
		assigned = assignedToID
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE feedback
		SET status = $2, assigned_to = $3, updated_at = $4
		WHERE id = $1`, id, status, assigned, updatedAt)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func scanFeedback(row scanner) (domain.Feedback, error) {
	var item domain.Feedback
	err := row.Scan(
		&item.ID, &item.Name, &item.Email, &item.Phone, &item.Topic,
		&item.Message, &item.Status, &item.AssignedToID, &item.AssignedToLogin,
		&item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return domain.Feedback{}, fmt.Errorf("обращение: %w", err)
	}
	return item, nil
}

const cardColumns = `
	id, user_id, encrypted_number, number_fingerprint, masked_number,
	name, city, balance_kopeks, created_at,
	COALESCE(last_synced_at, 'epoch'::timestamptz)`

func scanCard(row scanner) (domain.TransportCard, error) {
	var card domain.TransportCard
	err := row.Scan(
		&card.ID, &card.UserID, &card.EncryptedNumber, &card.NumberFingerprint,
		&card.MaskedNumber, &card.Name, &card.City, &card.BalanceKopeks,
		&card.CreatedAt, &card.LastSyncedAt,
	)
	if err != nil {
		return domain.TransportCard{}, err
	}
	return card, nil
}

func (s *Store) CreateCard(ctx context.Context, card domain.TransportCard) (domain.TransportCard, error) {
	saved, err := scanCard(s.pool.QueryRow(ctx, `
		INSERT INTO transport_cards (
			user_id, encrypted_number, number_fingerprint, masked_number,
			name, city, balance_kopeks, last_synced_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+cardColumns,
		card.UserID, card.EncryptedNumber, card.NumberFingerprint, card.MaskedNumber,
		card.Name, card.City, card.BalanceKopeks, card.LastSyncedAt,
	))
	if err != nil {
		return domain.TransportCard{}, mapError(err)
	}
	return saved, nil
}

func (s *Store) CardsByUser(ctx context.Context, userID string) ([]domain.TransportCard, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT `+cardColumns+`
		FROM transport_cards
		WHERE user_id = $1 AND deleted_at IS NULL
		ORDER BY created_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("карты пользователя: %w", err)
	}
	defer rows.Close()
	items := make([]domain.TransportCard, 0)
	for rows.Next() {
		item, err := scanCard(rows)
		if err != nil {
			return nil, fmt.Errorf("карта пользователя: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) CardByID(ctx context.Context, id string) (domain.TransportCard, error) {
	card, err := scanCard(s.pool.QueryRow(ctx, `
		SELECT `+cardColumns+`
		FROM transport_cards
		WHERE id = $1 AND deleted_at IS NULL`, id))
	if err != nil {
		return domain.TransportCard{}, mapError(err)
	}
	return card, nil
}

func (s *Store) DeleteCard(ctx context.Context, id, userID string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE transport_cards
		SET deleted_at = now()
		WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`, id, userID)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) UpdateCardSnapshot(ctx context.Context, id string, balanceKopeks int64, syncedAt time.Time) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE transport_cards
		SET balance_kopeks = $2, last_synced_at = $3
		WHERE id = $1 AND deleted_at IS NULL`, id, balanceKopeks, syncedAt)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

const paymentColumns = `
	id, user_id, card_id, amount_kopeks, status, provider,
	provider_payment_id, payment_url, failure_reason,
	paid_at, created_at, updated_at`

func scanPayment(row scanner) (domain.Payment, error) {
	var payment domain.Payment
	err := row.Scan(
		&payment.ID, &payment.UserID, &payment.CardID, &payment.AmountKopeks,
		&payment.Status, &payment.Provider, &payment.ProviderPaymentID,
		&payment.PaymentURL, &payment.FailureReason, &payment.PaidAt,
		&payment.CreatedAt, &payment.UpdatedAt,
	)
	if err != nil {
		return domain.Payment{}, err
	}
	return payment, nil
}

func (s *Store) CreatePayment(ctx context.Context, payment domain.Payment) (domain.Payment, error) {
	saved, err := scanPayment(s.pool.QueryRow(ctx, `
		INSERT INTO payments (
			user_id, card_id, amount_kopeks, status, provider,
			provider_payment_id, payment_url, failure_reason
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		RETURNING `+paymentColumns,
		payment.UserID, payment.CardID, payment.AmountKopeks, payment.Status,
		payment.Provider, payment.ProviderPaymentID, payment.PaymentURL,
		payment.FailureReason,
	))
	if err != nil {
		return domain.Payment{}, mapError(err)
	}
	return saved, nil
}

func (s *Store) PaymentByID(ctx context.Context, id string) (domain.Payment, error) {
	payment, err := scanPayment(s.pool.QueryRow(ctx, `
		SELECT `+paymentColumns+` FROM payments WHERE id = $1`, id))
	if err != nil {
		return domain.Payment{}, mapError(err)
	}
	return payment, nil
}

func (s *Store) PaymentsByUser(ctx context.Context, userID string, limit int) ([]domain.Payment, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT `+paymentColumns+`
		FROM payments WHERE user_id = $1
		ORDER BY created_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("платежи пользователя: %w", err)
	}
	defer rows.Close()

	items := make([]domain.Payment, 0)
	for rows.Next() {
		item, err := scanPayment(rows)
		if err != nil {
			return nil, fmt.Errorf("платёж пользователя: %w", err)
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) SetPaymentProvider(ctx context.Context, id, providerID, paymentURL string) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE payments
		SET provider_payment_id=$2, payment_url=$3, updated_at=now()
		WHERE id=$1`, id, providerID, paymentURL)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (s *Store) SetPaymentStatus(
	ctx context.Context,
	id string,
	status domain.PaymentStatus,
	reason string,
	paidAt *time.Time,
) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE payments
		SET status=$2, failure_reason=$3, paid_at=$4, updated_at=now()
		WHERE id=$1`, id, status, reason, paidAt)
	if err != nil {
		return fmt.Errorf("статус платежа: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
