package grocerylist

import (
	"database/sql"
	"github.com/GowthamMuddusetty/grocery_shop/types"
)

type RepositoryInterface interface {
	Insert(grocery_item types.GroceryItem, tableName string, tx *sql.Tx) (types.GroceryItem, error)
	// BulkInsert(payloads []map[string]interface{},tableName string) error
	GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]types.GroceryItem, error)
	GetById(groceryId string, db_fields []string, tx *sql.Tx) (types.GroceryItem, error)
	UpdateGrocery(groceryId string, payload map[string]interface{}, tx *sql.Tx) error
}
