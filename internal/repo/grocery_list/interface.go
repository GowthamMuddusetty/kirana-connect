package grocerylist

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RepositoryInterface interface {
	Insert(groceryItem dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error)
	GetAll(ctx context.Context, userID string, tableName string, dbFields []string) ([]models.GroceryItem, error)
	GetById(ctx context.Context, groceryID string, userID string, dbFields []string) (models.GroceryItem, error)
	UpdateGrocery(groceryID string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error
	DeleteGrocery(groceryID string, userID string, tx *sql.Tx) error
}
