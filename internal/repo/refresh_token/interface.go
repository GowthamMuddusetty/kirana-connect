package refreshtoken

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RefreshTokenRepositoryInterface interface {
	CreateWithTx(ctx context.Context, tx *sql.Tx, token models.RefreshToken) error
	GetByHash(ctx context.Context, tokenHash [32]byte) (models.RefreshToken, error)
	RevokeForRotation(ctx context.Context, tx *sql.Tx, tokenHash [32]byte) (bool, error)
	RevokeSessionWithTx(ctx context.Context, tx *sql.Tx, sessionID string, reason string) error
}
