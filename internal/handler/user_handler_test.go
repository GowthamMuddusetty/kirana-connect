package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func mockAuthMiddleware(userID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	}
}

type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Login(ctx context.Context, payload dto.LoginRequest) (dto.LoginResponse, error) {
	args := m.Called(ctx, payload)
	return args.Get(0).(dto.LoginResponse), args.Error(1)
}

func (m *MockUserService) Register(ctx context.Context, p dto.CreateUserRequest) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockUserService) Refresh(ctx context.Context, p dto.RefreshTokenRequest) (dto.LoginResponse, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(dto.LoginResponse), args.Error(1)
}

func (m *MockUserService) Logout(ctx context.Context, p dto.LogoutRequest) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}
func (m *MockUserService) GetAllUsers(ctx context.Context) ([]models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.User), args.Error(1)
}
func (m *MockUserService) GetUserById(ctx context.Context, id string) (dto.UserProfileResponse, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(dto.UserProfileResponse), args.Error(1)
}
func (m *MockUserService) UpdateUser(ctx context.Context, id string, p dto.UpdateUserRequest) error {
	args := m.Called(ctx, id, p)
	return args.Error(0)
}

func TestUserHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)
	validID := uuid.New().String()
	updatedName := "Updated"

	tests := []struct {
		name           string
		method         string
		url            string
		payload        interface{}
		setupMock      func(m *MockUserService)
		expectedStatus int
		expectedBody   string
		unexpectedBody []string
	}{
		{
			name:   "Create User - Success",
			method: "POST",
			url:    "/auth/register",
			payload: dto.CreateUserRequest{
				Name: "John", Email: "john@example.com", Phone: "1234567890", Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Register", mock.Anything, mock.Anything).Return(nil)
			},
			expectedStatus: 201,
			expectedBody:   "success",
		},
		{
			name:   "Create User - Service Commit Failure",
			method: "POST",
			url:    "/auth/register",
			payload: dto.CreateUserRequest{
				Name: "John", Email: "john@example.com", Phone: "1234567890", Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Register", mock.Anything, mock.Anything).Return(errors.New("database commit details"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database commit details", "created"},
		},
		{
			name:   "Create User - Service Transaction Start Failure",
			method: "POST",
			url:    "/auth/register",
			payload: dto.CreateUserRequest{
				Name: "John", Email: "john@example.com", Phone: "1234567890", Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Register", mock.Anything, mock.Anything).Return(errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:           "Create User - Validation Error",
			method:         "POST",
			url:            "/auth/register",
			payload:        dto.CreateUserRequest{Name: "John"}, // Missing required fields
			setupMock:      func(m *MockUserService) {},
			expectedStatus: 400,
			expectedBody:   "required",
		},
		{
			name:           "Create User - Rejects Whitespace Name",
			method:         "POST",
			url:            "/auth/register",
			payload:        dto.CreateUserRequest{Name: " \t ", Email: "john@example.com", Phone: "1234567890", Password: "password123"},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: 400,
			expectedBody:   "name must not be blank",
		},
		{
			name:   "Get All Users - Success",
			method: "GET",
			url:    "/user/list",
			setupMock: func(m *MockUserService) {
				m.On("GetAllUsers", mock.Anything).Return([]models.User{}, nil)
			},
			expectedStatus: 200,
			expectedBody:   "users",
		},
		{
			name:   "Get User By ID - Success",
			method: "GET",
			url:    "/user/me",
			setupMock: func(m *MockUserService) {
				m.On("GetUserById", mock.Anything, validID).Return(dto.UserProfileResponse{}, nil)
			},
			expectedStatus: 200,
			expectedBody:   "user profile fetched successfully",
		},
		{
			name:    "Update User - Rejects Invalid Email",
			method:  "PATCH",
			url:     "/user/me",
			payload: dto.UpdateUserRequest{Email: stringPtr("not-an-email")},
			setupMock: func(m *MockUserService) {
			},
			expectedStatus: 400,
			expectedBody:   "email must be a valid email address",
		},
		{
			name:    "Update User - Success",
			method:  "PATCH",
			url:     "/user/me",
			payload: dto.UpdateUserRequest{Name: &updatedName},
			setupMock: func(m *MockUserService) {
				m.On("UpdateUser", mock.Anything, validID, mock.Anything).Return(nil)
			},
			expectedStatus: 200,
			expectedBody:   "updated",
		},
		{
			name:    "Update User - Service Transaction Start Failure",
			method:  "PATCH",
			url:     "/user/me",
			payload: dto.UpdateUserRequest{Name: &updatedName},
			setupMock: func(m *MockUserService) {
				m.On("UpdateUser", mock.Anything, validID, mock.Anything).Return(errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: []string{"database unavailable"},
		},
		{
			name:   "Create User - Duplicate Email",
			method: "POST",
			url:    "/auth/register",
			payload: dto.CreateUserRequest{
				Name:     "John",
				Email:    "john@example.com",
				Phone:    "1234567890",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Register", mock.Anything, mock.Anything).
					Return(errors.Join(
						apperrors.ErrEmailAlreadyExists,
						errors.New("users_email_key"),
					))
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   "email already exists",
			unexpectedBody: []string{"users_email_key"},
		},
		{
			name:   "Create User - Duplicate Phone",
			method: "POST",
			url:    "/auth/register",
			payload: dto.CreateUserRequest{
				Name:     "John",
				Email:    "john@example.com",
				Phone:    "1234567890",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Register", mock.Anything, mock.Anything).
					Return(errors.Join(
						apperrors.ErrPhoneAlreadyExists,
						errors.New("users_phone_key"),
					))
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   "phone number already exists",
			unexpectedBody: []string{"users_phone_key"},
		},
		{
			name:   "Update User - Duplicate Email",
			method: "PATCH",
			url:    "/user/me",
			payload: dto.UpdateUserRequest{
				Email: stringPtr("existing@example.com"),
			},
			setupMock: func(m *MockUserService) {
				m.On("UpdateUser", mock.Anything, validID, mock.Anything).
					Return(errors.Join(
						apperrors.ErrEmailAlreadyExists,
						errors.New("users_email_key"),
					))
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   "email already exists",
			unexpectedBody: []string{"users_email_key"},
		},
		{
			name:   "Update User - Duplicate Phone",
			method: "PATCH",
			url:    "/user/me",
			payload: dto.UpdateUserRequest{
				Phone: stringPtr("1234567890"),
			},
			setupMock: func(m *MockUserService) {
				m.On("UpdateUser", mock.Anything, validID, mock.Anything).
					Return(errors.Join(
						apperrors.ErrPhoneAlreadyExists,
						errors.New("users_phone_key"),
					))
			},
			expectedStatus: http.StatusConflict,
			expectedBody:   "phone number already exists",
			unexpectedBody: []string{"users_phone_key"},
		},
		{
			name:    "Update User - User Not Found",
			method:  "PATCH",
			url:     "/user/me",
			payload: dto.UpdateUserRequest{Name: &updatedName},
			setupMock: func(m *MockUserService) {
				m.On("UpdateUser", mock.Anything, validID, mock.Anything).
					Return(apperrors.ErrUserNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody:   "user not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			ms := new(MockUserService)
			tt.setupMock(ms)

			h := &UserHandler{service: ms}

			r := gin.Default()
			r.POST("/auth/register", h.Register)

			user := r.Group("/user")
			user.Use(mockAuthMiddleware(validID))
			{
				user.GET("/list", h.GetAllUsers)
				user.GET("/me", h.GetUserByID)
				user.PATCH("/me", h.UpdateUser)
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
		})
	}
}

func TestLoginHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		payload        interface{}
		setupMock      func(m *MockUserService)
		expectedStatus int
		expectedBody   string
		unexpectedBody string
	}{
		{
			name: "Login - Success",
			payload: dto.LoginRequest{
				Email:    "john@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Login", mock.Anything, mock.Anything).
					Return(dto.LoginResponse{
						AccessToken:  "dummy-jwt-token",
						RefreshToken: "dummy-refresh-token",
					}, nil)
			},
			expectedStatus: 200,
			expectedBody:   "login successful",
		},
		{
			name: "Login - Service Failure",
			payload: dto.LoginRequest{
				Email:    "john@example.com",
				Password: "password123",
			},
			setupMock: func(m *MockUserService) {
				m.On("Login", mock.Anything, mock.Anything).Return(dto.LoginResponse{}, errors.New("database unavailable"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   "internal server error",
			unexpectedBody: "database unavailable",
		},
		{
			name: "Login - Invalid Request",
			payload: dto.LoginRequest{
				Email: "john@example.com",
			},
			setupMock: func(m *MockUserService) {
			},
			expectedStatus: 400,
			expectedBody:   "required",
		},
		{
			name: "Login - Rejects Invalid Email",
			payload: dto.LoginRequest{
				Email:    "not-an-email",
				Password: "password123",
			},
			setupMock:      func(m *MockUserService) {},
			expectedStatus: 400,
			expectedBody:   "email must be a valid email address",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			ms := new(MockUserService)
			tt.setupMock(ms)

			h := &UserHandler{service: ms}

			r := gin.Default()
			r.POST("/auth/login", h.Login)

			body, _ := json.Marshal(tt.payload)

			req, _ := http.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Contains(t, w.Body.String(), tt.expectedBody)
			if tt.name == "Login - Success" {
				assert.Contains(t, w.Body.String(), `"access_token":"dummy-jwt-token"`)
				assert.Contains(t, w.Body.String(), `"refresh_token":"dummy-refresh-token"`)
			}
			if tt.unexpectedBody != "" {
				assert.NotContains(t, w.Body.String(), tt.unexpectedBody)
			}

			ms.AssertExpectations(t)
		})
	}
}
