package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/database"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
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

func (m *MockGroceryService) AddGrocery(item dto.CreateGroceryRequest, userID string, tx *sql.Tx) utils.HTTPResponse {
	args := m.Called(item, userID, tx)
	return args.Get(0).(utils.HTTPResponse)
}

func (m *MockGroceryService) GetGroceryList(ctx context.Context, userID string) utils.HTTPResponse {
	args := m.Called(ctx, userID)
	return args.Get(0).(utils.HTTPResponse)
}

func (m *MockGroceryService) GetGroceryById(ctx context.Context, id string, userID string) utils.HTTPResponse {
	args := m.Called(ctx, id, userID)
	return args.Get(0).(utils.HTTPResponse)
}

func (m *MockGroceryService) UpdateGrocery(id string, userID string, req dto.UpdateGroceryRequest, tx *sql.Tx) utils.HTTPResponse {
	args := m.Called(id, userID, req, tx)
	return args.Get(0).(utils.HTTPResponse)
}

func (m *MockGroceryService) DeleteGrocery(id string, userID string, tx *sql.Tx) utils.HTTPResponse {
	args := m.Called(id, userID, tx)
	return args.Get(0).(utils.HTTPResponse)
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
		setupMock      func(m *MockGroceryService, md sqlmock.Sqlmock)
		expectedStatus int
		expectedBody   string
		unexpectedBody []string
	}{
		{
			name:    "Add Grocery - Success",
			method:  "POST",
			url:     "/grocery/add",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin()
				md.ExpectCommit()
				m.On("AddGrocery", mock.Anything, validUserID, mock.Anything).Return(utils.HTTPResponse{Status: 201, Msg: "created"})
			},
			expectedStatus: 201,
			expectedBody:   "created",
		},
		{
			name:    "Add Grocery - Commit Failure",
			method:  "POST",
			url:     "/grocery/add",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin()
				md.ExpectCommit().WillReturnError(errors.New("database commit details"))
				m.On("AddGrocery", mock.Anything, validUserID, mock.Anything).Return(utils.HTTPResponse{Status: http.StatusCreated, Msg: "created"})
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database commit details", "created"},
		},
		{
			name:    "Add Grocery - Transaction Start Failure",
			method:  "POST",
			url:     "/grocery/add",
			payload: dto.CreateGroceryRequest{ItemName: "Apple", Quantity: 5, Category: "Fruit", Price: 10},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin().WillReturnError(errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:    "Add Grocery - Rejects Whitespace Item Name",
			method:  "POST",
			url:     "/grocery/add",
			payload: dto.CreateGroceryRequest{ItemName: " \t ", Quantity: 1, Category: "Dairy"},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
			},
			expectedStatus: 400,
			expectedBody:   "item_name must not be blank",
		},
		{
			name:   "Get Grocery List - Authenticated User",
			method: "GET",
			url:    "/grocery/list?user_id=another-user",
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				m.On("GetGroceryList", mock.Anything, validUserID).Return(utils.HTTPResponse{
					Status: 200,
					Msg:    "own grocery list",
					Data:   []string{"own item"},
				})
			},
			expectedStatus: 200,
			expectedBody:   "own grocery list",
		},
		{
			name:   "Get Grocery By ID - Success",
			method: "GET",
			url:    "/grocery/" + validItemID,
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				m.On("GetGroceryById", mock.Anything, validItemID, validUserID).Return(utils.HTTPResponse{Status: 200, Msg: "found"})
			},
			expectedStatus: 200,
			expectedBody:   "found",
		},
		{
			name:    "Update Grocery - Rejects Nonpositive Quantity",
			method:  "PATCH",
			url:     "/grocery/" + validItemID,
			payload: dto.UpdateGroceryRequest{Quantity: intPtr(0)},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
			},
			expectedStatus: 400,
			expectedBody:   "quantity must be greater than 0",
		},
		{
			name:    "Update Grocery - Success",
			method:  "PATCH",
			url:     "/grocery/" + validItemID,
			payload: dto.UpdateGroceryRequest{ItemName: stringPtr("Orange")},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin()
				md.ExpectCommit()
				m.On("UpdateGrocery", validItemID, validUserID, mock.Anything, mock.Anything).Return(utils.HTTPResponse{Status: 200, Msg: "updated"})
			},
			expectedStatus: 200,
			expectedBody:   "updated",
		},
		{
			name:    "Update Grocery - Transaction Start Failure",
			method:  "PATCH",
			url:     "/grocery/" + validItemID,
			payload: dto.UpdateGroceryRequest{ItemName: stringPtr("Orange")},
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin().WillReturnError(errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:   "Delete Grocery - Service Failure",
			method: "DELETE",
			url:    "/grocery/" + validItemID,
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin()
				md.ExpectRollback()
				m.On("DeleteGrocery", validItemID, validUserID, mock.Anything).Return(utils.HTTPResponse{Status: 500, Msg: "failed to delete"})
			},
			expectedStatus: 500,
			expectedBody:   "failed to delete",
		},
		{
			name:   "Delete Grocery - Transaction Start Failure",
			method: "DELETE",
			url:    "/grocery/" + validItemID,
			setupMock: func(m *MockGroceryService, md sqlmock.Sqlmock) {
				md.ExpectBegin().WillReturnError(errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mockDB, _ := sqlmock.New()
			database.SetClient(db)
			defer func() { _ = db.Close() }()

			ms := new(MockGroceryService)
			tt.setupMock(ms, mockDB)
			h := &GroceryHandler{service: ms}
			r := gin.Default()

			g := r.Group("/grocery")
			g.Use(mockAuthMiddleware(validUserID))
			{
				g.POST("/add", h.AddGrocery)
				g.GET("/list", h.GetGroceryList)
				g.GET("/:id", h.GetGroceryByID)
				g.PATCH("/:id", h.UpdateGrocery)
				g.DELETE("/:id", h.DeleteGrocery)
			}

			var body []byte
			if tt.payload != nil {
				body, _ = json.Marshal(tt.payload)
			}
			req, _ := http.NewRequest(tt.method, tt.url, bytes.NewBuffer(body))
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
			for _, unexpected := range tt.unexpectedBody {
				assert.NotContains(t, w.Body.String(), unexpected)
			}
			ms.AssertExpectations(t)
			assert.NoError(t, mockDB.ExpectationsWereMet())
		})
	}
}
