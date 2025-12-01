package service

import (
	"database/sql"
	"fmt"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
	grocerylist "github.com/GowthamMuddusetty/grocery_shop/internal/repo/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/internal/types"
)

type GroceryListService struct {
	GroceryRepo grocerylist.RepositoryInterface
}

func (service *GroceryListService) AddGrocery(grocery_item types.GroceryItem, tx *sql.Tx) utils.HTTPResponse {
	newItem, err := service.GroceryRepo.Insert(grocery_item, utils.GROCERY, tx)
	if err != nil {
		// common.Logger.Fatalf("%v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "grocery created successfully", Status: 201, Data: newItem, TotalCount: 1}
}

func (service *GroceryListService) GetGroceryList(tx *sql.Tx) utils.HTTPResponse {
	grocery_list, err := service.GroceryRepo.GetAll(utils.GROCERY, nil, tx)
	if err != nil {
		// utils.Logger.Fatalf("%v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "grocery list", Status: 200, Data: grocery_list, TotalCount: int64(len(grocery_list))}
}

func (service *GroceryListService) GetGroceryById(grocery_id string, tx *sql.Tx) utils.HTTPResponse {
	grocery_item, err := service.GroceryRepo.GetById(grocery_id, []string{}, tx)
	if err != nil {
		// utils.Logger.Fatalf("%v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "grocery item", Status: 200, Data: grocery_item, TotalCount: 1}
}

func (service *GroceryListService) UpdateGrocery(grocery_id string, payload map[string]interface{}, tx *sql.Tx) utils.HTTPResponse {
	err := service.GroceryRepo.UpdateGrocery(grocery_id, payload, tx)
	if err != nil {
		// utils.Logger.Fatalf("%v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}

	return utils.HTTPResponse{Msg: fmt.Sprintf("Update successful for ID: %s", grocery_id), Status: 200, Data: nil, TotalCount: 1}
}
