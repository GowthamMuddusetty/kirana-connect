package session

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/models"
)

type RepositoryInterface interface {
	Create(ctx context.Context, tx *sql.Tx, session models.Session) error
	GetByIDForUpdate(ctx context.Context, tx *sql.Tx, sessionID string) (models.Session, error)
	Revoke(ctx context.Context, tx *sql.Tx, sessionID string, reason string) error
}
