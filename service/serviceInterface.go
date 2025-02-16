package service

import "grocery/common"

type GroceryServiceInterface interface {
	AddGrocery(payload map[string]interface{}) common.HTTPResponse
	GetGroceryList() common.HTTPResponse
}
