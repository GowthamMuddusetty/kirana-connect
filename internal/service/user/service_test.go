package user

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/GowthamMuddusetty/grocery_shop/internal/apperrors"
	"github.com/GowthamMuddusetty/grocery_shop/internal/config"
	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/models"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"
)

// MockUserRepository implements userrepo.RepositoryInterface
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Insert(payload dto.CreateUserRequest, tx *sql.Tx) (models.User, error) {
	args := m.Called(payload, tx)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) GetAll(ctx context.Context) ([]models.User, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.User), args.Error(1)
}

func (m *MockUserRepository) GetById(ctx context.Context, userID string) (models.User, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(email string, tx *sql.Tx) (models.User, error) {
	args := m.Called(email, tx)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) UpdateUser(userID string, payload dto.UpdateUserRequest, tx *sql.Tx) error {
	args := m.Called(userID, payload, tx)
	return args.Error(0)
}

func (m *MockUserRepository) DeleteUser(userID string, tx *sql.Tx) error {
	args := m.Called(userID, tx)
	return args.Error(0)
}

func TestLogin_Success(t *testing.T) {
	config.Config.JWTSecret = "test-secret"
	config.Config.JWTExpiry = "24h"

	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	password := "password123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := models.User{
		ID:           "uuid-123",
		Email:        "chintu@example.com",
		PasswordHash: string(hash),
	}

	payload := dto.LoginRequest{
		Email:    "chintu@example.com",
		Password: password,
	}

	mockRepo.
		On("GetByEmail", payload.Email, mock.Anything).
		Return(user, nil)

	resp := s.Login(payload, nil)

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, "login successful", resp.Msg)

	loginResp, ok := resp.Data.(dto.LoginResponse)
	assert.True(t, ok)
	assert.NotEmpty(t, loginResp.Token)

	mockRepo.AssertExpectations(t)
}

func TestLogin_InvalidPassword(t *testing.T) {
	config.Config.JWTSecret = "test-secret"
	config.Config.JWTExpiry = "24h"

	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	hash, _ := bcrypt.GenerateFromPassword([]byte("correct-password"), bcrypt.DefaultCost)

	user := models.User{
		ID:           "uuid-123",
		Email:        "chintu@example.com",
		PasswordHash: string(hash),
	}

	payload := dto.LoginRequest{
		Email:    "chintu@example.com",
		Password: "wrong-password",
	}

	mockRepo.
		On("GetByEmail", payload.Email, mock.Anything).
		Return(user, nil)

	resp := s.Login(payload, nil)

	assert.Equal(t, 401, resp.Status)
	assert.Equal(t, "invalid email or password", resp.Msg)

	mockRepo.AssertExpectations(t)
}

func TestLogin_UserNotFound(t *testing.T) {
	config.Config.JWTSecret = "test-secret"
	config.Config.JWTExpiry = "24h"

	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	payload := dto.LoginRequest{
		Email:    "chintu@example.com",
		Password: "password123",
	}

	mockRepo.
		On("GetByEmail", payload.Email, mock.Anything).
		Return(models.User{}, fmt.Errorf("user not found"))

	resp := s.Login(payload, nil)

	assert.Equal(t, 401, resp.Status)
	assert.Equal(t, "invalid email or password", resp.Msg)

	mockRepo.AssertExpectations(t)
}

func TestCreateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	payload := dto.CreateUserRequest{
		Name:     "Chintu",
		Email:    "chintu@example.com",
		Phone:    "1234567890",
		Password: "hashed_password",
	}

	expectedUser := models.User{
		ID:    "uuid-123",
		Name:  "Chintu",
		Email: "chintu@example.com",
	}

	// Setup expectation
	mockRepo.On("Insert", payload, mock.Anything).Return(expectedUser, nil)

	// Execute
	resp := s.CreateUser(payload, nil)

	// Assert
	assert.Equal(t, 201, resp.Status)
	assert.Equal(t, "user created successfully", resp.Msg)
	assert.Equal(t, expectedUser, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestCreateUser_UnexpectedFailureDoesNotExposeDetails(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	payload := dto.CreateUserRequest{
		Name:  "Chintu",
		Email: "chintu@example.com",
	}
	internalError := "db connection error"

	// Setup expectation: simulate a database error
	mockRepo.On("Insert", payload, mock.Anything).Return(models.User{}, fmt.Errorf("%s", internalError))

	// Execute
	resp := s.CreateUser(payload, nil)

	// Assert
	assert.Equal(t, 500, resp.Status)
	assert.Equal(t, internalServerErrorMessage, resp.Msg)
	assert.NotContains(t, resp.Msg, internalError)
	assert.Nil(t, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestGetUserById_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := "uuid-123"
	expectedUser := models.User{
		ID:    userID,
		Name:  "Chintu",
		Email: "chintu@example.com",
	}

	// Setup expectation
	mockRepo.On("GetById", mock.Anything, userID).Return(expectedUser, nil)

	// Execute
	resp := s.GetUserById(context.Background(), userID)

	// Assert
	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, expectedUser, resp.Data)
	mockRepo.AssertExpectations(t)
}

func TestGetUserById_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := uuid.New().String()

	mockRepo.On("GetById", mock.Anything, userID).
		Return(models.User{}, fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, userID))

	resp := s.GetUserById(context.Background(), userID)

	assert.Equal(t, http.StatusNotFound, resp.Status)
	assert.Equal(t, apperrors.ErrUserNotFound.Error(), resp.Msg)
	assert.Nil(t, resp.Data)
	assert.EqualValues(t, 0, resp.TotalCount)

	mockRepo.AssertExpectations(t)
}

func TestUpdateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := "uuid-123"
	newName := "Chintu Updated"
	payload := dto.UpdateUserRequest{
		Name: &newName,
	}

	// Setup expectation
	mockRepo.On("UpdateUser", userID, payload, mock.Anything).Return(nil)

	// Execute
	resp := s.UpdateUser(userID, payload, nil)

	// Assert
	assert.Equal(t, 200, resp.Status)
	assert.Contains(t, resp.Msg, "updated successfully")
	mockRepo.AssertExpectations(t)
}

func TestDeleteUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := "uuid-123"

	// Setup expectation
	mockRepo.On("DeleteUser", userID, mock.Anything).Return(nil)

	// Execute
	resp := s.DeleteUser(userID, nil)

	// Assert
	assert.Equal(t, 200, resp.Status)
	assert.Contains(t, resp.Msg, "deleted successfully")
	mockRepo.AssertExpectations(t)
}
