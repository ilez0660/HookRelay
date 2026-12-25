package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"hookrelay/internal/domain"
)

const deliverySelect = `
	SELECT d.id, d.event_id, d.endpoint_id, ep.url, d.status, d.attempts,
	       d.next_attempt_at, d.last_http_status, d.last_error,
	       d.created_at, d.updated_at,
	       (SELECT max(a.created_at) FROM delivery_attempts a WHERE a.delivery_id = d.id)
	FROM deliveries d
	JOIN events ev ON ev.id = d.event_id
	JOIN endpoints ep ON ep.id = d.endpoint_id
`

func (r *Postgres) Deliveries(ctx context.Context, userID int64) ([]domain.Delivery, error) {
	rows, err := r.db.Query(ctx, deliverySelect+`
		WHERE ev.user_id = $1
		ORDER BY d.created_at DESC
		LIMIT 200
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	deliveries := make([]domain.Delivery, 0)
	for rows.Next() {
		var delivery domain.Delivery
		var lastAttemptAt *time.Time
		if err := scanDelivery(rows, &delivery, &lastAttemptAt); err != nil {
			return nil, err
		}
		delivery.LastAttemptAt = lastAttemptAt
		deliveries = append(deliveries, delivery)
	}
	return deliveries, rows.Err()
}

func (r *Postgres) Delivery(ctx context.Context, userID, deliveryID int64) (domain.Delivery, []domain.Attempt, error) {
	var delivery domain.Delivery
	var lastAttemptAt *time.Time
	err := scanDelivery(
		r.db.QueryRow(ctx, deliverySelect+`WHERE ev.user_id = $1 AND d.id = $2`, userID, deliveryID),
		&delivery,
		&lastAttemptAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Delivery{}, nil, ErrNotFound
	}
	if err != nil {
		return domain.Delivery{}, nil, err
	}
	delivery.LastAttemptAt = lastAttemptAt

	attempts, err := r.deliveryAttempts(ctx, deliveryID)
	if err != nil {
		return domain.Delivery{}, nil, err
	}
	return delivery, attempts, nil
}

func (r *Postgres) deliveryAttempts(ctx context.Context, deliveryID int64) ([]domain.Attempt, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, delivery_id, attempt_number, http_status, response_body, error, created_at
		FROM delivery_attempts
		WHERE delivery_id = $1
		ORDER BY created_at, id
	`, deliveryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := make([]domain.Attempt, 0)
	for rows.Next() {
		var attempt domain.Attempt
		if err := rows.Scan(
			&attempt.ID, &attempt.DeliveryID, &attempt.AttemptNumber,
			&attempt.HTTPStatus, &attempt.ResponseBody, &attempt.Error, &attempt.CreatedAt,
		); err != nil {
			return nil, err
		}
		attempts = append(attempts, attempt)
	}
	return attempts, rows.Err()
}

type deliveryScanner interface {
	Scan(dest ...any) error
}

func scanDelivery(row deliveryScanner, delivery *domain.Delivery, lastAttemptAt **time.Time) error {
	return row.Scan(
		&delivery.ID, &delivery.EventID, &delivery.EndpointID, &delivery.EndpointURL,
		&delivery.Status, &delivery.Attempts, &delivery.NextAttemptAt,
		&delivery.LastHTTPStatus, &delivery.LastError, &delivery.CreatedAt,
		&delivery.UpdatedAt, lastAttemptAt,
	)
}

func (r *Postgres) Retry(ctx context.Context, userID, deliveryID int64) error {
	result, err := r.db.Exec(ctx, `
		UPDATE deliveries d
		SET status = 'pending', attempts = 0, next_attempt_at = now(),
		    last_error = NULL, last_http_status = NULL, locked_at = NULL, updated_at = now()
		FROM events ev
		WHERE d.event_id = ev.id
		  AND ev.user_id = $1
		  AND d.id = $2
		  AND d.status IN ('failed', 'delivered')
	`, userID, deliveryID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
