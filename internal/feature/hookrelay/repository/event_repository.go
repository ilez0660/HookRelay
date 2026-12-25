package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"hookrelay/internal/domain"
)

func (r *Postgres) CreateEvent(ctx context.Context, userID int64, eventType string, payload json.RawMessage) (domain.Event, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return domain.Event{}, err
	}
	defer tx.Rollback(ctx)

	var event domain.Event
	err = tx.QueryRow(ctx, `
		INSERT INTO events (user_id, event_type, payload)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, userID, eventType, payload).Scan(&event.ID, &event.CreatedAt)
	if err != nil {
		return domain.Event{}, err
	}

	event.UserID = userID
	event.EventType = eventType
	event.Payload = payload

	_, err = tx.Exec(ctx, `
		INSERT INTO deliveries (event_id, endpoint_id)
		SELECT $1, id
		FROM endpoints
		WHERE user_id = $2 AND is_active = true
	`, event.ID, userID)
	if err != nil {
		return domain.Event{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.Event{}, err
	}
	return event, nil
}

func (r *Postgres) Event(ctx context.Context, userID, eventID int64) (domain.Event, error) {
	var event domain.Event
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, event_type, payload, created_at
		FROM events
		WHERE user_id = $1 AND id = $2
	`, userID, eventID).Scan(
		&event.ID, &event.UserID, &event.EventType, &event.Payload, &event.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Event{}, ErrNotFound
	}
	return event, err
}
