package grocerylist

import (
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type GroceryServiceInterface interface {
	AddGrocery(groceryItem dto.CreateGroceryRequest, userID string, tx *sql.Tx) utils.HTTPResponse
	GetGroceryList(tx *sql.Tx) utils.HTTPResponse
	GetGroceryById(groceryID string, tx *sql.Tx) utils.HTTPResponse
	UpdateGrocery(groceryID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) utils.HTTPResponse
	DeleteGrocery(groceryID string, tx *sql.Tx) utils.HTTPResponse
}
