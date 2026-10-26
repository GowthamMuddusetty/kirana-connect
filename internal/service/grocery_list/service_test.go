package grocerylist

import (
	"database/sql"
	"fmt"
	"testing"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/models"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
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

func (m *MockGroceryRepository) GetAll(userID string, tableName string, fields []string, tx *sql.Tx) ([]models.GroceryItem, error) {
	args := m.Called(userID, tableName, fields, tx)
	return args.Get(0).([]models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) GetById(id string, userID string, fields []string, tx *sql.Tx) (models.GroceryItem, error) {
	args := m.Called(id, userID, fields, tx)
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

	mockRepo.On("GetById", id, userID, []string{}, mock.Anything).
		Return(item, nil)

	resp := service.GetGroceryById(id, userID, nil)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, item, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestGetGroceryList_UsesAuthenticatedUser(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}
	userID := "user-uuid"
	items := []models.GroceryItem{{ID: "grocery-uuid", UserID: userID, ItemName: "Milk"}}

	mockRepo.On("GetAll", userID, utils.GROCERY, []string(nil), mock.Anything).Return(items, nil)

	resp := service.GetGroceryList(userID, nil)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, items, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestDeleteGrocery_Failure(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}

	id := "grocery-uuid"
	userID := "user-uuid"

	mockRepo.On("DeleteGrocery", id, userID, mock.Anything).
		Return(fmt.Errorf("delete failed"))

	resp := service.DeleteGrocery(id, userID, nil)

	assert.Equal(t, 500, resp.Status)
	assert.Contains(t, resp.Msg, "delete failed")
	mockRepo.AssertExpectations(t)
}
