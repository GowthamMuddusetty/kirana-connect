package session

import (
	"context"
	"database/sql"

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
              VALUES (UUID_TO_BIN(?), UUID_TO_BIN(?), ?)`

	_, err := tx.ExecContext(
		ctx,
		query,
		session.ID,
		session.UserID,
		session.ExpiresAt,
	)

	return err
}

func (r *SessionRepository) GetByIDForUpdate(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
) (models.Session, error) {
	query := `SELECT BIN_TO_UUID(id), BIN_TO_UUID(user_id),
                revoked_at, revocation_reason, created_at, expires_at
              FROM sessions
              WHERE id = UUID_TO_BIN(?)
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
		return models.Session{}, err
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
			  	revocation_reason = ?
              WHERE id = UUID_TO_BIN(?)
              AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, sessionID)

	return err
}

func (r *SessionRepository) GetByID(
	ctx context.Context,
	sessionID string,
) (models.Session, error) {
	query := `SELECT BIN_TO_UUID(id),
                     BIN_TO_UUID(user_id),
                     revocation_reason,
                     revoked_at,
                     created_at,
                     expires_at
              FROM sessions
              WHERE id = UUID_TO_BIN(?)`

	var session models.Session

	err := r.db.QueryRowContext(ctx, query, sessionID).Scan(
		&session.ID,
		&session.UserID,
		&session.RevocationReason,
		&session.RevokedAt,
		&session.CreatedAt,
		&session.ExpiresAt,
	)

	return session, err
}
