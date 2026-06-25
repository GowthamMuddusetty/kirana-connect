package grocerylist

import (
	"database/sql"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/models"
)

type RepositoryInterface interface {
	Insert(grocery_item dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error)
	// BulkInsert(payloads []map[string]interface{},tableName string) error
	GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]models.GroceryItem, error)
	GetById(groceryId string, db_fields []string, tx *sql.Tx) (models.GroceryItem, error)
	UpdateGrocery(groceryId string, payload dto.UpdateGroceryRequest, tx *sql.Tx) error
	DeleteGrocery(groceryId string, tx *sql.Tx) error
}
