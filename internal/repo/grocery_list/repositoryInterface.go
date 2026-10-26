package grocerylist

import (
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/models"
)

type RepositoryInterface interface {
	Insert(groceryItem dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error)
	GetAll(userID string, tableName string, dbFields []string, tx *sql.Tx) ([]models.GroceryItem, error)
	GetById(groceryID string, userID string, dbFields []string, tx *sql.Tx) (models.GroceryItem, error)
	UpdateGrocery(groceryID string, userID string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error
	DeleteGrocery(groceryID string, userID string, tx *sql.Tx) error
}
