package grocerylist

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type GroceryServiceInterface interface {
	AddGrocery(groceryItem dto.CreateGroceryRequest, userID string, tx *sql.Tx) utils.HTTPResponse
	GetGroceryList(ctx context.Context, userID string) utils.HTTPResponse
	GetGroceryById(ctx context.Context, groceryID string, userID string) utils.HTTPResponse
	UpdateGrocery(groceryID string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) utils.HTTPResponse
	DeleteGrocery(groceryID string, userID string, tx *sql.Tx) utils.HTTPResponse
}
