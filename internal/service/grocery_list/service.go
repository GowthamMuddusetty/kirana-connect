package grocerylist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/GowthamMuddusetty/grocery_shop/internal/apperrors"
	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	grocerylist "github.com/GowthamMuddusetty/grocery_shop/internal/repo/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
)

type GroceryListService struct {
	GroceryRepo grocerylist.RepositoryInterface
}

func (service *GroceryListService) AddGrocery(groceryItem dto.CreateGroceryRequest, userID string, tx *sql.Tx) utils.HTTPResponse {
	newItem, err := service.GroceryRepo.Insert(groceryItem, utils.GROCERY, userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to add grocery: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "grocery created successfully", Status: 201, Data: newItem, TotalCount: 1}
}

func (service *GroceryListService) GetGroceryList(ctx context.Context, userID string) utils.HTTPResponse {
	groceryList, err := service.GroceryRepo.GetAll(ctx, userID, utils.GROCERY, nil)
	if err != nil {
		logger.Logger.Errorf("failed to get grocery list: %v", err)
		return utils.HTTPResponse{Msg: err.Error(), Status: 500, Data: nil, TotalCount: 0}
	}
	return utils.HTTPResponse{Msg: "grocery list", Status: 200, Data: groceryList, TotalCount: int64(len(groceryList))}
}

func (service *GroceryListService) GetGroceryById(ctx context.Context, groceryID string, userID string) utils.HTTPResponse {
	groceryItem, err := service.GroceryRepo.GetById(ctx, groceryID, userID, []string{})
	if err != nil {
		logger.Logger.Errorf("failed to get grocery by ID: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     404,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        err.Error(),
			Status:     500,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        "grocery item",
		Status:     200,
		Data:       groceryItem,
		TotalCount: 1,
	}
}

func (service *GroceryListService) UpdateGrocery(groceryID string, userID string, req dto.UpdateGroceryRequest, tx *sql.Tx) utils.HTTPResponse {
	err := service.GroceryRepo.UpdateGrocery(groceryID, userID, req, tx)
	if err != nil {
		logger.Logger.Errorf("failed to update grocery: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     404,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        err.Error(),
			Status:     500,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("Update successful for ID: %s", groceryID),
		Status:     200,
		Data:       nil,
		TotalCount: 1,
	}
}

func (service *GroceryListService) DeleteGrocery(groceryID string, userID string, tx *sql.Tx) utils.HTTPResponse {
	err := service.GroceryRepo.DeleteGrocery(groceryID, userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to delete grocery: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     404,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        err.Error(),
			Status:     500,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("Deleted successfully for ID: %s", groceryID),
		Status:     200,
		Data:       nil,
		TotalCount: 0,
	}
}
