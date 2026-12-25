package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

type Job struct {
	ID, EventID, EndpointID int64
	EventType               string
	Payload                 []byte
	URL, Secret             string
	Attempts                int
}

func (r *Postgres) Claim(ctx context.Context) (*Job, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var job Job
	err = tx.QueryRow(ctx, `
		SELECT d.id, d.event_id, d.endpoint_id, ev.event_type, ev.payload,
		       ep.url, ep.secret, d.attempts
		FROM deliveries d
		JOIN events ev ON ev.id = d.event_id
		JOIN endpoints ep ON ep.id = d.endpoint_id
		WHERE d.status = 'pending' AND d.next_attempt_at <= now()
		ORDER BY d.next_attempt_at, d.created_at
		LIMIT 1
		FOR UPDATE OF d SKIP LOCKED
	`).Scan(
		&job.ID, &job.EventID, &job.EndpointID, &job.EventType,
		&job.Payload, &job.URL, &job.Secret, &job.Attempts,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE deliveries
		SET status = 'processing', locked_at = now(), updated_at = now()
		WHERE id = $1
	`, job.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &job, nil
}


func (r *Postgres) Complete(ctx context.Context, job Job, httpStatus int, responseBody, deliveryError string, success bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	attemptNumber := job.Attempts + 1
	var statusValue, errorValue, bodyValue any
	if httpStatus > 0 {
		statusValue = httpStatus
	}
	if deliveryError != "" {
		errorValue = deliveryError
	}
	if responseBody != "" {
		bodyValue = responseBody
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO delivery_attempts (delivery_id, attempt_number, http_status, response_body, error)
		VALUES ($1, $2, $3, $4, $5)
	`, job.ID, attemptNumber, statusValue, bodyValue, errorValue)
	if err != nil {
		return err
	}

	switch {
	case success:
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET status = 'delivered', attempts = $2, last_http_status = $3,
			    last_error = NULL, locked_at = NULL, updated_at = now()
			WHERE id = $1
		`, job.ID, attemptNumber, httpStatus)
	case attemptNumber >= 5:
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET status = 'failed', attempts = $2, last_http_status = $3,
			    last_error = $4, locked_at = NULL, updated_at = now()
			WHERE id = $1
		`, job.ID, attemptNumber, statusValue, errorValue)
	default:
		delay := time.Second * time.Duration(1<<(attemptNumber-1))
		_, err = tx.Exec(ctx, `
			UPDATE deliveries
			SET status = 'pending', attempts = $2,
			    next_attempt_at = now() + make_interval(secs => $3),
			    last_http_status = $4, last_error = $5,
			    locked_at = NULL, updated_at = now()
			WHERE id = $1
		`, job.ID, attemptNumber, delay.Seconds(), statusValue, errorValue)
	}
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *Postgres) RecoverStuck(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `
		UPDATE deliveries
		SET status = 'pending', locked_at = NULL, updated_at = now()
		WHERE status = 'processing'
		  AND locked_at < now() - interval '2 minutes'
	`)
	return err
}
