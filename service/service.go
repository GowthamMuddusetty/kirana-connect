package service

import (
	"grocery/common"
	"grocery/repo"
)

type GroceryListService struct {
	Repository repo.RepositoryInterface
}

func (service *GroceryListService) AddGrocery(payload map[string]interface{}) common.HTTPResponse {
	err := service.Repository.Insert(payload)
	if err != nil {
		common.Logger.Fatalf("%v", err)
		return common.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return common.HTTPResponse{Msg: "list added successfully", Status: 201, Data: nil, TotalCount: 1}
}

func (service *GroceryListService) GetGroceryList() common.HTTPResponse {
	grocery_list, err := service.Repository.GetAll()
	if err != nil {
		common.Logger.Fatalf("%v", err)
		return common.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return common.HTTPResponse{Msg: "grocery list", Status: 200, Data: grocery_list, TotalCount: int64(len(grocery_list))}
}
