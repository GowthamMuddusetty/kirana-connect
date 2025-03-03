package service

import (
	"database/sql"
	"grocery/common"
	"grocery/model"
)

type GroceryServiceInterface interface {
	AddGrocery(grocery_item model.GroceryItem, tx *sql.Tx) common.HTTPResponse
	GetGroceryList(tx *sql.Tx) common.HTTPResponse
	GetGroceryById(grocery_id string,tx *sql.Tx) common.HTTPResponse
}
