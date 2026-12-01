package refreshtoken

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) GetByHash(ctx context.Context, tokenHash [32]byte) (models.RefreshToken, error) {
	query := `SELECT BIN_TO_UUID(id),
                 BIN_TO_UUID(user_id),
                 BIN_TO_UUID(session_id),
                 revoked_at, revocation_reason, 
				 created_at, expires_at
          FROM refresh_tokens
          WHERE token_hash = ?`

	token := models.RefreshToken{
		TokenHash: tokenHash,
	}

	err := r.db.QueryRowContext(ctx, query, tokenHash[:]).Scan(
		&token.ID,
		&token.UserID,
		&token.SessionID,
		&token.RevokedAt,
		&token.RevocationReason,
		&token.CreatedAt,
		&token.ExpiresAt,
	)

	if err != nil {
		return models.RefreshToken{}, err
	}

	return token, nil
}

func (r *RefreshTokenRepository) RevokeForRotation(ctx context.Context, tx *sql.Tx, tokenHash [32]byte) (bool, error) {
	query := `UPDATE refresh_tokens
              SET revoked_at = CURRENT_TIMESTAMP,
			  	revocation_reason = ?
              WHERE token_hash = ?
              AND revoked_at IS NULL
              AND expires_at > CURRENT_TIMESTAMP`

	result, err := tx.ExecContext(ctx, query, models.RevocationReasonRotation, tokenHash[:])
	if err != nil {
		return false, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, err
	}

	return rows == 1, nil
}

func (r *RefreshTokenRepository) CreateWithTx(ctx context.Context, tx *sql.Tx, token models.RefreshToken) error {
	query := `INSERT INTO refresh_tokens
              (user_id, session_id, token_hash, expires_at)
              VALUES (UUID_TO_BIN(?), UUID_TO_BIN(?), ?, ?)`

	_, err := tx.ExecContext(
		ctx,
		query,
		token.UserID,
		token.SessionID,
		token.TokenHash[:],
		token.ExpiresAt,
	)

	return err
}

func (r *RefreshTokenRepository) RevokeSessionWithTx(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	reason string,
) error {
	query := `UPDATE refresh_tokens
              SET revoked_at = CURRENT_TIMESTAMP,
                  revocation_reason = ?
              WHERE session_id = UUID_TO_BIN(?)
              AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, sessionID)

	return err
}
