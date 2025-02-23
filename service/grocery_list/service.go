package service

import (
	"database/sql"
	"grocery/common"
	"grocery/model"
	"grocery/repo"
)

type GroceryListService struct {
	Repository repo.RepositoryInterface
}

func (service *GroceryListService) AddGrocery(grocery_item model.GroceryItem, tx *sql.Tx) common.HTTPResponse {
	err := service.Repository.Insert(grocery_item, common.GROCERY, tx)
	if err != nil {
		common.Logger.Fatalf("%v", err)
		return common.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return common.HTTPResponse{Msg: "list added successfully", Status: 201, Data: nil, TotalCount: 1}
}

func (service *GroceryListService) GetGroceryList(tx *sql.Tx) common.HTTPResponse {
	grocery_list, err := service.Repository.GetAll(common.GROCERY, []string{"id", "item_name", "quantity", "category", "added_date"}, tx)
	if err != nil {
		common.Logger.Fatalf("%v", err)
		return common.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return common.HTTPResponse{Msg: "grocery list", Status: 200, Data: grocery_list, TotalCount: int64(len(grocery_list))}
}
