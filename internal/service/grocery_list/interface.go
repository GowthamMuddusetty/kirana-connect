package grocerylist

import (
	"context"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
)

type GroceryServiceInterface interface {
	CreateGroceryItem(ctx context.Context, groceryItem dto.CreateGroceryRequest, userID string) error
	ListGroceryItems(ctx context.Context, userID string) ([]models.GroceryItem, error)
	GetGroceryItemByID(ctx context.Context, groceryID string, userID string) (models.GroceryItem, error)
	UpdateGroceryItem(ctx context.Context, groceryID string, userID string, payload dto.UpdateGroceryRequest) error
	RemoveGroceryItem(ctx context.Context, groceryID string, userID string) error
}
