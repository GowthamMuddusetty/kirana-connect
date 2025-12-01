package service

import (
	"database/sql"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
	"github.com/GowthamMuddusetty/grocery_shop/internal/types"
)

type GroceryServiceInterface interface {
	AddGrocery(grocery_item types.GroceryItem, tx *sql.Tx) utils.HTTPResponse
	GetGroceryList(tx *sql.Tx) utils.HTTPResponse
	GetGroceryById(grocery_id string, tx *sql.Tx) utils.HTTPResponse
	UpdateGrocery(grocery_id string, payload map[string]interface{}, tx *sql.Tx) utils.HTTPResponse
}
