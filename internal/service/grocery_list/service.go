package grocerylist

import (
	"context"
	"database/sql"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	grocerylist "github.com/GowthamMuddusetty/kirana-connect/internal/repo/grocery_list"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
)

const internalServerErrorMessage = "internal server error"

type GroceryListService struct {
	GroceryRepo grocerylist.RepositoryInterface
	txManager   *infra.TransactionManager
}

func NewGroceryListService(
	repo grocerylist.RepositoryInterface,
	txManager *infra.TransactionManager,
) GroceryServiceInterface {
	return &GroceryListService{
		GroceryRepo: repo,
		txManager:   txManager,
	}
}
func (service *GroceryListService) CreateGroceryItem(
	ctx context.Context,
	groceryItem dto.CreateGroceryRequest,
	userID string,
) error {
	return service.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		_, err := service.GroceryRepo.Create(
			groceryItem, utils.GROCERY, userID, tx,
		)
		return err
	})
}

func (service *GroceryListService) ListGroceryItems(
	ctx context.Context,
	userID string,
) ([]models.GroceryItem, error) {
	return service.GroceryRepo.List(
		ctx, userID, utils.GROCERY, nil,
	)
}

func (service *GroceryListService) GetGroceryItemByID(
	ctx context.Context,
	groceryID string,
	userID string,
) (models.GroceryItem, error) {
	return service.GroceryRepo.GetByID(
		ctx, groceryID, userID, nil,
	)
}

func (service *GroceryListService) UpdateGroceryItem(
	ctx context.Context,
	groceryID string,
	userID string,
	req dto.UpdateGroceryRequest,
) error {
	return service.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		return service.GroceryRepo.Update(
			groceryID, userID, req, tx,
		)
	})
}

func (service *GroceryListService) RemoveGroceryItem(
	ctx context.Context,
	groceryID string,
	userID string,
) error {
	return service.txManager.WithinTransaction(ctx, func(tx *sql.Tx) error {
		return service.GroceryRepo.RemoveGroceryItem(
			groceryID, userID, tx,
		)
	})
}
