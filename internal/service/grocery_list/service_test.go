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

func (m *MockGroceryRepository) GetAll(tableName string, fields []string, tx *sql.Tx) ([]models.GroceryItem, error) {
	args := m.Called(tableName, fields, tx)
	return args.Get(0).([]models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) GetById(id string, fields []string, tx *sql.Tx) (models.GroceryItem, error) {
	args := m.Called(id, fields, tx)
	return args.Get(0).(models.GroceryItem), args.Error(1)
}

func (m *MockGroceryRepository) UpdateGrocery(id string, req dto.UpdateGroceryRequest, tx *sql.Tx) error {
	args := m.Called(id, req, tx)
	return args.Error(0)
}

func (m *MockGroceryRepository) DeleteGrocery(id string, tx *sql.Tx) error {
	args := m.Called(id, tx)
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
	item := models.GroceryItem{ID: id, ItemName: "Milk"}

	mockRepo.On("GetById", id, []string{}, mock.Anything).Return(item, nil)

	resp := service.GetGroceryById(id, nil)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, item, resp.Data)
}

func TestDeleteGrocery_Failure(t *testing.T) {
	mockRepo := new(MockGroceryRepository)
	service := &GroceryListService{GroceryRepo: mockRepo}

	id := "grocery-uuid"
	mockRepo.On("DeleteGrocery", id, mock.Anything).Return(fmt.Errorf("delete failed"))

	resp := service.DeleteGrocery(id, nil)

	assert.Equal(t, 500, resp.Status)
	assert.Contains(t, resp.Msg, "delete failed")
}
