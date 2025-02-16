package service

import (
	"database/sql"
)

type GroceryServiceInterface interface {
	AddGrocery(payload map[string]interface{}, tx *sql.Tx)
	GetGroceryList(tx *sql.Tx)
}
