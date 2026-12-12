package session

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type SessionRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(
	ctx context.Context,
	tx *sql.Tx,
	session models.Session,
) error {
	query := `INSERT INTO sessions (id, user_id, expires_at)
		VALUES ($1, $2, $3)`

	_, err := tx.ExecContext(
		ctx,
		query,
		session.ID,
		session.UserID,
		session.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	return nil
}

func (r *SessionRepository) GetByIDForUpdate(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
) (models.Session, error) {
	query := `SELECT id, user_id, revoked_at,
		revocation_reason, created_at, expires_at
		FROM sessions
		WHERE id = $1
		FOR UPDATE`

	var session models.Session

	err := tx.QueryRowContext(ctx, query, sessionID).Scan(
		&session.ID,
		&session.UserID,
		&session.RevokedAt,
		&session.RevocationReason,
		&session.CreatedAt,
		&session.ExpiresAt,
	)

	if err != nil {
		return models.Session{}, fmt.Errorf("failed to lock session: %w", err)
	}

	return session, nil
}

func (r *SessionRepository) Revoke(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	reason string,
) error {
	query := `UPDATE sessions
		SET revoked_at = CURRENT_TIMESTAMP,
			revocation_reason = $1
		WHERE id = $2
		AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, sessionID)
	if err != nil {
		return fmt.Errorf("failed to revoke session: %w", err)
	}

	return nil
}

func (r *SessionRepository) GetByID(
	ctx context.Context,
	sessionID string,
) (models.Session, error) {
	query := `SELECT id, user_id, revoked_at,
		revocation_reason, created_at, expires_at
		FROM sessions
		WHERE id = $1`

	var session models.Session

	err := r.db.QueryRowContext(ctx, query, sessionID).Scan(
		&session.ID,
		&session.UserID,
		&session.RevokedAt,
		&session.RevocationReason,
		&session.CreatedAt,
		&session.ExpiresAt,
	)

	if err != nil {
		return models.Session{}, fmt.Errorf("failed to fetch session: %w", err)
	}

	return session, nil
}
