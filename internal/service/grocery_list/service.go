package grocerylist

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
)

const internalServerErrorMessage = "internal server error"

type GroceryListService struct {
	GroceryRepo grocerylist.RepositoryInterface
}

func NewGroceryListService(repo grocerylist.RepositoryInterface) GroceryServiceInterface {
	return &GroceryListService{GroceryRepo: repo}
}

func (service *GroceryListService) AddGrocery(
	groceryItem dto.CreateGroceryRequest,
	userID string,
	tx *sql.Tx,
) utils.HTTPResponse {
	newItem, err := service.GroceryRepo.Insert(groceryItem, utils.GROCERY, userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to add grocery: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        "grocery created successfully",
		Status:     http.StatusCreated,
		Data:       newItem,
		TotalCount: 1,
	}
}

func (service *GroceryListService) GetGroceryList(
	ctx context.Context,
	userID string,
) utils.HTTPResponse {
	groceryItems, err := service.GroceryRepo.GetAll(ctx, userID, utils.GROCERY, nil)
	if err != nil {
		logger.Logger.Errorf("failed to get grocery list: %v", err)
		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        "grocery list",
		Status:     http.StatusOK,
		Data:       groceryItems,
		TotalCount: int64(len(groceryItems)),
	}
}

func (service *GroceryListService) GetGroceryById(
	ctx context.Context,
	groceryID string,
	userID string,
) utils.HTTPResponse {
	groceryItem, err := service.GroceryRepo.GetById(ctx, groceryID, userID, []string{})
	if err != nil {
		logger.Logger.Errorf("failed to get grocery by ID: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     http.StatusNotFound,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        "grocery item",
		Status:     http.StatusOK,
		Data:       groceryItem,
		TotalCount: 1,
	}
}

func (service *GroceryListService) UpdateGrocery(
	groceryID string,
	userID string,
	req dto.UpdateGroceryRequest,
	tx *sql.Tx,
) utils.HTTPResponse {
	err := service.GroceryRepo.UpdateGrocery(groceryID, userID, req, tx)
	if err != nil {
		logger.Logger.Errorf("failed to update grocery: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     http.StatusNotFound,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("Update successful for ID: %s", groceryID),
		Status:     http.StatusOK,
		Data:       nil,
		TotalCount: 1,
	}
}

func (service *GroceryListService) DeleteGrocery(
	groceryID string,
	userID string,
	tx *sql.Tx,
) utils.HTTPResponse {
	err := service.GroceryRepo.DeleteGrocery(groceryID, userID, tx)
	if err != nil {
		logger.Logger.Errorf("failed to delete grocery: %v", err)

		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			return utils.HTTPResponse{
				Msg:        apperrors.ErrGroceryItemNotFound.Error(),
				Status:     http.StatusNotFound,
				Data:       nil,
				TotalCount: 0,
			}
		}

		return utils.HTTPResponse{
			Msg:        internalServerErrorMessage,
			Status:     http.StatusInternalServerError,
			Data:       nil,
			TotalCount: 0,
		}
	}

	return utils.HTTPResponse{
		Msg:        fmt.Sprintf("Deleted successfully for ID: %s", groceryID),
		Status:     http.StatusOK,
		Data:       nil,
		TotalCount: 0,
	}
}
