package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

func (r *Postgres) SaveSession(ctx context.Context, token string, userID int64, expiresAt time.Time) error {
	tokenHash := sha256.Sum256([]byte(token))
	_, err := r.db.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, $3)
	`, hex.EncodeToString(tokenHash[:]), userID, expiresAt)
	return err
}

func (r *Postgres) UserByToken(ctx context.Context, token string) (int64, error) {
	tokenHash := sha256.Sum256([]byte(token))
	var userID int64
	err := r.db.QueryRow(ctx, `
		SELECT user_id
		FROM sessions
		WHERE token_hash = $1 AND expires_at > now()
	`, hex.EncodeToString(tokenHash[:])).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrNotFound
	}
	return userID, err
}
