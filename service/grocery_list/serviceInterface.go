package service

import (
	"database/sql"
	"github.com/GowthamMuddusetty/grocery_shop/common"
	"github.com/GowthamMuddusetty/grocery_shop/types"
)

type GroceryServiceInterface interface {
	AddGrocery(grocery_item types.GroceryItem, tx *sql.Tx) common.HTTPResponse
	GetGroceryList(tx *sql.Tx) common.HTTPResponse
	GetGroceryById(grocery_id string, tx *sql.Tx) common.HTTPResponse
	UpdateGrocery(grocery_id string, payload map[string]interface{}, tx *sql.Tx) common.HTTPResponse
}
