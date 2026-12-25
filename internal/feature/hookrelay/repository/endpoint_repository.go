package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"hookrelay/internal/domain"
)

func (r *Postgres) CreateEndpoint(ctx context.Context, endpoint domain.Endpoint) (domain.Endpoint, error) {
	err := r.db.QueryRow(ctx, `
		INSERT INTO endpoints (user_id, url, secret, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at
	`, endpoint.UserID, endpoint.URL, endpoint.Secret, endpoint.Description).
		Scan(&endpoint.ID, &endpoint.CreatedAt)
	return endpoint, err
}

func (r *Postgres) Endpoints(ctx context.Context, userID int64) ([]domain.Endpoint, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, url, secret, description, is_active, created_at
		FROM endpoints
		WHERE user_id = $1
		ORDER BY id DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	endpoints := make([]domain.Endpoint, 0)
	for rows.Next() {
		var endpoint domain.Endpoint
		if err := rows.Scan(
			&endpoint.ID, &endpoint.UserID, &endpoint.URL, &endpoint.Secret,
			&endpoint.Description, &endpoint.IsActive, &endpoint.CreatedAt,
		); err != nil {
			return nil, err
		}
		endpoints = append(endpoints, endpoint)
	}
	return endpoints, rows.Err()
}

func (r *Postgres) Endpoint(ctx context.Context, userID, endpointID int64) (domain.Endpoint, error) {
	var endpoint domain.Endpoint
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, url, secret, description, is_active, created_at
		FROM endpoints
		WHERE user_id = $1 AND id = $2
	`, userID, endpointID).Scan(
		&endpoint.ID, &endpoint.UserID, &endpoint.URL, &endpoint.Secret,
		&endpoint.Description, &endpoint.IsActive, &endpoint.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Endpoint{}, ErrNotFound
	}
	return endpoint, err
}

func (r *Postgres) DeleteEndpoint(ctx context.Context, userID, endpointID int64) error {
	result, err := r.db.Exec(ctx, `
		DELETE FROM endpoints
		WHERE user_id = $1 AND id = $2
	`, userID, endpointID)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
