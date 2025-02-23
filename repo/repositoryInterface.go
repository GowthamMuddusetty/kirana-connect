package repo

import (
	"database/sql"
	"grocery/model"
)

type RepositoryInterface interface {
	Insert(grocery_item model.GroceryItem, tableName string, tx *sql.Tx) error
	// BulkInsert(payloads []map[string]interface{},tableName string) error
	GetAll(tableName string, db_fields []string, tx *sql.Tx) ([]model.GroceryItem, error)
}
