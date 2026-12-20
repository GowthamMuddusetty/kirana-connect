package handler

import (
	"bytes"
	"context"
	"strings"

	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// Helper function to create a string pointer
func stringPtr(s string) *string {
	return &s
}

func intPtr(i int) *int {
	return &i
}

type MockGroceryService struct {
	mock.Mock
}

func (m *MockGroceryService) CreateGroceryItem(ctx context.Context, item dto.CreateGroceryRequest, userID string) error {
	return m.Called(ctx, item, userID).Error(0)
}
func (m *MockGroceryService) ListGroceryItems(ctx context.Context, userID string) ([]models.GroceryItem, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]models.GroceryItem), args.Error(1)
}
func (m *MockGroceryService) GetGroceryItemByID(ctx context.Context, id, userID string) (models.GroceryItem, error) {
	args := m.Called(ctx, id, userID)
	return args.Get(0).(models.GroceryItem), args.Error(1)
}
func (m *MockGroceryService) UpdateGroceryItem(ctx context.Context, id, userID string, req dto.UpdateGroceryRequest) error {
	return m.Called(ctx, id, userID, req).Error(0)
}
func (m *MockGroceryService) RemoveGroceryItem(ctx context.Context, id, userID string) error {
	return m.Called(ctx, id, userID).Error(0)
}

func TestGroceryHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validUserID := uuid.New().String()
	validItemID := uuid.New().String()

	tests := []struct {
		name           string
		method         string
		url            string
		payload        interface{}
		setupMock      func(m *MockGroceryService)
		expectedStatus int
		expectedBody   string
		unexpectedBody []string
	}{
		{
			name:    "Add Grocery - Success",
			method:  "POST",
			url:     "/api/v1/groceries",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService) {
				m.On("CreateGroceryItem", mock.Anything, mock.Anything, validUserID).Return(nil).Once()
			},
			expectedStatus: 201,
			expectedBody:   "created",
		},
		{
			name:    "Add Grocery - Commit Failure",
			method:  "POST",
			url:     "/api/v1/groceries",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService) {
				m.On("CreateGroceryItem", mock.Anything, mock.Anything, validUserID).Return(errors.New("database commit details")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database commit details", "created"},
		},
		{
			name:    "Add Grocery - Transaction Start Failure",
			method:  "POST",
			url:     "/api/v1/groceries",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService) {
				m.On("CreateGroceryItem", mock.Anything, mock.Anything, validUserID).Return(errors.New("database unavailable")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:    "Add Grocery - Rejects Whitespace Item Name",
			method:  "POST",
			url:     "/api/v1/groceries",
			payload: dto.CreateGroceryRequest{ItemName: " \t ", Quantity: 1, Category: "Dairy"},
			setupMock: func(m *MockGroceryService) {
			},
			expectedStatus: 400,
			expectedBody:   "item_name is required",
		},
		{
			name:   "Get Grocery List - Authenticated User",
			method: "GET",
			url:    "/api/v1/groceries?user_id=another-user",
			setupMock: func(m *MockGroceryService) {
				m.On("ListGroceryItems", mock.Anything, validUserID).Return([]models.GroceryItem{{ItemName: "own item", UserID: validUserID}}, nil).Once()
			},
			expectedStatus: 200,
			expectedBody:   "own item",
		},
		{
			name:   "Get Grocery By ID - Success",
			method: "GET",
			url:    "/api/v1/groceries/" + validItemID,
			setupMock: func(m *MockGroceryService) {
				m.On("GetGroceryItemByID", mock.Anything, validItemID, validUserID).Return(models.GroceryItem{ID: validItemID, UserID: validUserID}, nil).Once()
			},
			expectedStatus: 200,
			expectedBody:   "grocery item fetched successfully",
		},
		{
			name:    "Update Grocery - Rejects Nonpositive Quantity",
			method:  "PATCH",
			url:     "/api/v1/groceries/" + validItemID,
			payload: dto.UpdateGroceryRequest{Quantity: intPtr(0)},
			setupMock: func(m *MockGroceryService) {
			},
			expectedStatus: 400,
			expectedBody:   "quantity must be greater than 0",
		},
		{
			name:    "Update Grocery - Success",
			method:  "PATCH",
			url:     "/api/v1/groceries/" + validItemID,
			payload: dto.UpdateGroceryRequest{ItemName: stringPtr("Orange")},
			setupMock: func(m *MockGroceryService) {
				m.On("UpdateGroceryItem", mock.Anything, validItemID, validUserID, mock.Anything).Return(nil).Once()
			},
			expectedStatus: 200,
			expectedBody:   "updated",
		},
		{
			name:    "Update Grocery - Transaction Start Failure",
			method:  "PATCH",
			url:     "/api/v1/groceries/" + validItemID,
			payload: dto.UpdateGroceryRequest{ItemName: stringPtr("Orange")},
			setupMock: func(m *MockGroceryService) {
				m.On("UpdateGroceryItem", mock.Anything, validItemID, validUserID, mock.Anything).Return(errors.New("database unavailable")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:   "Delete Grocery - Service Failure",
			method: "DELETE",
			url:    "/api/v1/groceries/" + validItemID,
			setupMock: func(m *MockGroceryService) {
				m.On("RemoveGroceryItem", mock.Anything, validItemID, validUserID).Return(errors.New("failed to delete")).Once()
			},
			expectedStatus: 500,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"failed to delete"},
		},
		{
			name:   "Delete Grocery - Transaction Start Failure",
			method: "DELETE",
			url:    "/api/v1/groceries/" + validItemID,
			setupMock: func(m *MockGroceryService) {
				m.On("RemoveGroceryItem", mock.Anything, validItemID, validUserID).Return(errors.New("database unavailable")).Once()
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:   "Add Grocery - Normalizes Input",
			method: "POST",
			url:    "/api/v1/groceries",
			payload: dto.CreateGroceryRequest{
				ItemName: "  Milk  ",
				Category: "  Dairy  ",
				Quantity: 2,
				Price:    60,
			},
			setupMock: func(m *MockGroceryService) {
				m.On("CreateGroceryItem", mock.Anything,
					dto.CreateGroceryRequest{
						ItemName: "Milk",
						Category: "Dairy",
						Quantity: 2,
						Price:    60,
					}, validUserID).Return(nil).Once()
			},
			expectedStatus: 201,
			expectedBody:   "created",
		},
		{
			name:   "Update Grocery - Normalizes Input",
			method: "PATCH",
			url:    "/api/v1/groceries/" + validItemID,
			payload: dto.UpdateGroceryRequest{
				ItemName: stringPtr("  Milk  "),
				Category: stringPtr("  Dairy  "),
			},
			setupMock: func(m *MockGroceryService) {
				m.On("UpdateGroceryItem", mock.Anything,
					validItemID, validUserID,
					dto.UpdateGroceryRequest{
						ItemName: stringPtr("Milk"),
						Category: stringPtr("Dairy"),
					}).Return(nil).Once()
			},
			expectedStatus: 200,
			expectedBody:   "updated",
		},
		{
			name:           "Get Grocery - Invalid UUID",
			method:         "GET",
			url:            "/api/v1/groceries/invalid-id",
			setupMock:      func(m *MockGroceryService) {},
			expectedStatus: 400,
			expectedBody:   "invalid grocery ID",
		},
		{
			name:           "Update Grocery - Invalid UUID",
			method:         "PATCH",
			url:            "/api/v1/groceries/invalid-id",
			payload:        dto.UpdateGroceryRequest{ItemName: stringPtr("Milk")},
			setupMock:      func(m *MockGroceryService) {},
			expectedStatus: 400,
			expectedBody:   "invalid grocery ID",
		},
		{
			name:           "Delete Grocery - Invalid UUID",
			method:         "DELETE",
			url:            "/api/v1/groceries/invalid-id",
			setupMock:      func(m *MockGroceryService) {},
			expectedStatus: 400,
			expectedBody:   "invalid grocery ID",
		},
		{
			name:   "Get Grocery - Normalizes UUID",
			method: "GET",
			url:    "/api/v1/groceries/" + strings.ToUpper(validItemID),
			setupMock: func(m *MockGroceryService) {
				m.On("GetGroceryItemByID", mock.Anything,
					validItemID, validUserID).
					Return(models.GroceryItem{
						ID:     validItemID,
						UserID: validUserID,
					}, nil).Once()
			},
			expectedStatus: 200,
			expectedBody:   "grocery item fetched successfully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			ms := new(MockGroceryService)
			tt.setupMock(ms)
			h := &GroceryHandler{service: ms}
			r := gin.Default()

			g := r.Group("/api/v1/groceries")
			g.Use(mockAuthMiddleware(validUserID))
			{
				g.POST("", h.CreateGroceryItem)
				g.GET("", h.ListGroceryItems)
				g.GET("/:id", h.GetGroceryItemByID)
				g.PATCH("/:id", h.UpdateGroceryItem)
				g.DELETE("/:id", h.RemoveGroceryItem)
			}

			var body []byte
			if tt.payload != nil {
				body, _ = json.Marshal(tt.payload)
			}
			req, _ := http.NewRequest(tt.method, tt.url, bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
			for _, unexpected := range tt.unexpectedBody {
				assert.NotContains(t, w.Body.String(), unexpected)
			}
			ms.AssertExpectations(t)
		})
	}
}

func TestInvalidGroceryPatch(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ms := new(MockGroceryService)
	h := NewGroceryHandler(ms)

	r := gin.New()
	r.Use(mockAuthMiddleware(uuid.NewString()))
	r.PATCH("/api/v1/groceries/:id", h.UpdateGroceryItem)

	for _, body := range []string{
		`{}`,
		`{"quantity":`,
		`{"unknown_field":123}`,
		`{"quantity":2,"unknown_field":123}`,
	} {
		req := httptest.NewRequest(
			http.MethodPatch,
			"/api/v1/groceries/"+uuid.NewString(),
			bytes.NewBufferString(body),
		)
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "INVALID_REQUEST")
	}

	ms.AssertNotCalled(t, "UpdateGroceryItem",
		mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}
