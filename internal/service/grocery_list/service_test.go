package grocerylist

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockGroceryRepository implements grocerylist.RepositoryInterface
type MockGroceryRepository struct {
	mock.Mock
}

func (m *MockGroceryRepository) Insert(item dto.CreateGroceryRequest, tableName string, userID string, tx *sql.Tx) (models.GroceryItem, error) {
	args := m.Called(item, tableName, userID, tx)
	return args.Get(0).(models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) GetAll(ctx context.Context, userID string, tableName string, fields []string) ([]models.GroceryItem, error) {
	args := m.Called(ctx, userID, tableName, fields)
	return args.Get(0).([]models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) GetById(ctx context.Context, id string, userID string, fields []string) (models.GroceryItem, error) {
	args := m.Called(ctx, id, userID, fields)
	return args.Get(0).(models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) UpdateGrocery(id string, userID string, req dto.UpdateGroceryRequest, tx *sql.Tx) error {
	args := m.Called(id, userID, req, tx)
	return args.Error(0)
}

func (m *MockGroceryRepository) DeleteGrocery(id string, userID string, tx *sql.Tx) error {
	args := m.Called(id, userID, tx)
	return args.Error(0)
}

func TestAddGrocery_Success(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}

	payload := dto.CreateGroceryRequest{ItemName: "Milk", Quantity: 2, Category: "Dairy", Price: 50}
	userID := "user-uuid-123"
	expectedItem := models.GroceryItem{ID: "grocery-uuid", ItemName: "Milk", UserID: userID}

	mockRepo.On("Insert", payload, utils.GROCERY, userID, mock.Anything).Return(expectedItem, nil)

	resp := service.AddGrocery(payload, userID, nil)

	assert.Equal(t, 201, resp.Status)
	assert.Equal(t, "grocery created successfully", resp.Msg)
	mockRepo.AssertExpectations(t)
}

func TestGetGroceryById_Success(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}

	id := "grocery-uuid"
	userID := "user-uuid"
	item := models.GroceryItem{
		ID:       id,
		ItemName: "Milk",
		UserID:   userID,
	}

	mockRepo.On("GetById", mock.Anything, id, userID, []string{}).
		Return(item, nil)

	resp := service.GetGroceryById(context.Background(), id, userID)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, item, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestGetGroceryList_UsesAuthenticatedUser(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}
	userID := "user-uuid"
	items := []models.GroceryItem{{ID: "grocery-uuid", UserID: userID, ItemName: "Milk"}}

	mockRepo.On("GetAll", mock.Anything, userID, utils.GROCERY, []string(nil)).Return(items, nil)

	resp := service.GetGroceryList(context.Background(), userID)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, items, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestGroceryNotFoundErrorsReturnNotFound(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*MockGroceryRepository)
		call  func(*GroceryListService) utils.HTTPResponse
	}{
		{
			name: "Get",
			setup: func(repo *MockGroceryRepository) {
				repo.On("GetById", mock.Anything, "grocery-uuid", "user-uuid", []string{}).
					Return(models.GroceryItem{}, fmt.Errorf("repository lookup: %w", apperrors.ErrGroceryItemNotFound))
			},
			call: func(service *GroceryListService) utils.HTTPResponse {
				return service.GetGroceryById(context.Background(), "grocery-uuid", "user-uuid")
			},
		},
		{
			name: "Update",
			setup: func(repo *MockGroceryRepository) {
				repo.On("UpdateGrocery", "grocery-uuid", "user-uuid", dto.UpdateGroceryRequest{Price: new(int)}, mock.Anything).
					Return(fmt.Errorf("repository update: %w", apperrors.ErrGroceryItemNotFound))
			},
			call: func(service *GroceryListService) utils.HTTPResponse {
				return service.UpdateGrocery("grocery-uuid", "user-uuid", dto.UpdateGroceryRequest{Price: new(int)}, nil)
			},
		},
		{
			name: "Delete",
			setup: func(repo *MockGroceryRepository) {
				repo.On("DeleteGrocery", "grocery-uuid", "user-uuid", mock.Anything).
					Return(fmt.Errorf("repository delete: %w", apperrors.ErrGroceryItemNotFound))
			},
			call: func(service *GroceryListService) utils.HTTPResponse {
				return service.DeleteGrocery("grocery-uuid", "user-uuid", nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := new(MockGroceryRepository)
			tt.setup(repo)

			resp := tt.call(&GroceryListService{GroceryRepo: repo})

			assert.Equal(t, 404, resp.Status)
			assert.Equal(t, apperrors.ErrGroceryItemNotFound.Error(), resp.Msg)
			repo.AssertExpectations(t)
		})
	}
}

func TestDeleteGrocery_UnexpectedFailureDoesNotExposeDetails(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}

	id := "grocery-uuid"
	userID := "user-uuid"
	internalError := "database connection details"

	mockRepo.On("DeleteGrocery", id, userID, mock.Anything).
		Return(fmt.Errorf("%s", internalError))

	resp := service.DeleteGrocery(id, userID, nil)

	assert.Equal(t, 500, resp.Status)
	assert.Equal(t, internalServerErrorMessage, resp.Msg)
	assert.NotContains(t, resp.Msg, internalError)
	mockRepo.AssertExpectations(t)
}
