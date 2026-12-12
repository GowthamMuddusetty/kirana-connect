package grocerylist

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type RepositoryInterface interface {
	Create(ctx context.Context, groceryItem dto.CreateGroceryRequest, userID string, tx *sql.Tx) (models.GroceryItem, error)
	List(ctx context.Context, userID string) ([]models.GroceryItem, error)
	GetByID(ctx context.Context, groceryID string, userID string) (models.GroceryItem, error)
	Update(ctx context.Context, groceryID string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error
	RemoveGroceryItem(ctx context.Context, groceryID string, userID string, tx *sql.Tx) error
}
