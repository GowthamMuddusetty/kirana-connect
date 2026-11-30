package user

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RepositoryInterface interface {
	Insert(payload dto.CreateUserRequest, tx *sql.Tx) (models.User, error)
	GetAll(ctx context.Context) ([]models.User, error)
	GetById(ctx context.Context, userID string) (models.User, error)
	GetByEmail(ctx context.Context, email string) (models.User, error)
	UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) error
	DeleteUser(userID string, tx *sql.Tx) error
}
