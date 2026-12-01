package grocerylist

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RepositoryInterface interface {
	Create(groceryItem dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error)
	List(ctx context.Context, userID string, tableName string, dbFields []string) ([]models.GroceryItem, error)
	GetByID(ctx context.Context, groceryID string, userID string, dbFields []string) (models.GroceryItem, error)
	Update(groceryID string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error
	RemoveGroceryItem(groceryID string, userID string, tx *sql.Tx) error
}
