package refreshtoken

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RefreshTokenRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *RefreshTokenRepository {
	return &RefreshTokenRepository{db: db}
}

func (r *RefreshTokenRepository) GetByHash(
	ctx context.Context,
	tokenHash [32]byte,
) (models.RefreshToken, error) {
	query := `SELECT id, user_id, session_id,
		revoked_at, revocation_reason,
		created_at, expires_at
		FROM refresh_tokens
		WHERE token_hash = $1`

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
		return models.RefreshToken{}, fmt.Errorf("failed to fetch refresh token: %w", err)
	}

	return token, nil
}

func (r *RefreshTokenRepository) RevokeForRotation(
	ctx context.Context,
	tx *sql.Tx,
	tokenHash [32]byte,
) (bool, error) {
	query := `UPDATE refresh_tokens
		SET revoked_at = clock_timestamp(),
			revocation_reason = $1
		WHERE token_hash = $2
		AND revoked_at IS NULL
		AND expires_at > clock_timestamp()`

	result, err := tx.ExecContext(
		ctx, query, models.RevocationReasonRotation, tokenHash[:],
	)
	if err != nil {
		return false, fmt.Errorf("failed to revoke refresh token for rotation: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("failed to get affected refresh token rows: %w", err)
	}

	if rows > 1 {
		return false, fmt.Errorf("unexpected number of revoked refresh tokens: %d", rows)
	}

	return rows == 1, nil
}

func (r *RefreshTokenRepository) CreateWithTx(
	ctx context.Context,
	tx *sql.Tx,
	token models.RefreshToken,
) error {
	query := `INSERT INTO refresh_tokens
		(user_id, session_id, token_hash, expires_at)
		VALUES ($1, $2, $3, $4)`

	_, err := tx.ExecContext(
		ctx,
		query,
		token.UserID,
		token.SessionID,
		token.TokenHash[:],
		token.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create refresh token: %w", err)
	}

	return nil
}

func (r *RefreshTokenRepository) RevokeSessionWithTx(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
	reason string,
) error {
	query := `UPDATE refresh_tokens
		SET revoked_at = clock_timestamp(),
			revocation_reason = $1
		WHERE session_id = $2
		AND revoked_at IS NULL`

	_, err := tx.ExecContext(ctx, query, reason, sessionID)
	if err != nil {
		return fmt.Errorf("failed to revoke session refresh tokens: %w", err)
	}

	return nil
}
