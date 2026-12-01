package user

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/jwt"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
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

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (models.User, error) {
	args := m.Called(ctx, email)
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

type mockSessionRepository struct{ mock.Mock }

func (m *mockSessionRepository) Create(ctx context.Context, tx *sql.Tx, session models.Session) error {
	return m.Called(ctx, tx, session).Error(0)
}

func (m *mockSessionRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id string) (models.Session, error) {
	args := m.Called(ctx, tx, id)
	return args.Get(0).(models.Session), args.Error(1)
}

func (m *mockSessionRepository) GetByID(ctx context.Context, id string) (models.Session, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Session), args.Error(1)
}

func (m *mockSessionRepository) Revoke(ctx context.Context, tx *sql.Tx, id, reason string) error {
	return m.Called(ctx, tx, id, reason).Error(0)
}

type mockRefreshTokenRepository struct{ mock.Mock }

func (m *mockRefreshTokenRepository) CreateWithTx(ctx context.Context, tx *sql.Tx, token models.RefreshToken) error {
	return m.Called(ctx, tx, token).Error(0)
}

func (m *mockRefreshTokenRepository) GetByHash(ctx context.Context, hash [32]byte) (models.RefreshToken, error) {
	args := m.Called(ctx, hash)
	return args.Get(0).(models.RefreshToken), args.Error(1)
}

func (m *mockRefreshTokenRepository) RevokeForRotation(ctx context.Context, tx *sql.Tx, hash [32]byte) (bool, error) {
	args := m.Called(ctx, tx, hash)
	return args.Bool(0), args.Error(1)
}

func (m *mockRefreshTokenRepository) RevokeSessionWithTx(ctx context.Context, tx *sql.Tx, id, reason string) error {
	return m.Called(ctx, tx, id, reason).Error(0)
}

func configureLoginTest(t *testing.T) {
	t.Helper()
	previous := config.Config
	t.Cleanup(func() { config.Config = previous })
	config.Config.JWTSecret = "test-secret-with-at-least-32-characters"
	config.Config.JWTAccessExpiry = "15m"
	config.Config.JWTRefreshExpiry = "24h"
	config.Config.SessionAbsoluteExpiry = "48h"
}

func TestLogin_Success(t *testing.T) {
	configureLoginTest(t)

	mockRepo := new(MockUserRepository)
	sessionRepo := new(mockSessionRepository)
	refreshRepo := new(mockRefreshTokenRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := NewUserService(mockRepo, refreshRepo, sessionRepo, infra.NewTransactionManager(db))

	password := "password123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := models.User{
		ID:           "uuid-123",
		Email:        "chintu@example.com",
		PasswordHash: string(hash),
		Status:       models.UserStatusActive,
	}

	payload := dto.LoginRequest{
		Email:    "chintu@example.com",
		Password: password,
	}

	mockRepo.
		On("GetByEmail", mock.Anything, payload.Email).
		Return(user, nil)

	var createdSession models.Session
	var createdToken models.RefreshToken
	var sessionTx, tokenTx *sql.Tx
	sqlMock.ExpectBegin()
	sessionRepo.On("Create", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			sessionTx = args.Get(1).(*sql.Tx)
			createdSession = args.Get(2).(models.Session)
		}).Return(nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			tokenTx = args.Get(1).(*sql.Tx)
			createdToken = args.Get(2).(models.RefreshToken)
		}).Return(nil).Once()
	sqlMock.ExpectCommit()
	before := time.Now()
	resp := s.Login(context.Background(), payload)
	after := time.Now()

	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, "login successful", resp.Msg)

	loginResp, ok := resp.Data.(dto.LoginResponse)
	require.True(t, ok)
	assert.NotEmpty(t, loginResp.AccessToken)
	assert.NotEmpty(t, loginResp.RefreshToken)
	claims, err := jwt.ValidateAccessToken(loginResp.AccessToken)
	require.NoError(t, err)
	assert.Equal(t, user.ID, claims["user_id"])
	assert.Equal(t, user.Email, claims["email"])
	assert.NotEmpty(t, createdSession.ID)
	assert.Equal(t, user.ID, createdSession.UserID)
	assert.False(t, createdSession.ExpiresAt.Before(before.Add(48*time.Hour)))
	assert.False(t, createdSession.ExpiresAt.After(after.Add(48*time.Hour)))
	assert.Equal(t, createdSession.ID, createdToken.SessionID)
	assert.Equal(t, user.ID, createdToken.UserID)
	assert.Equal(t, jwt.HashRefreshToken(loginResp.RefreshToken), createdToken.TokenHash)
	assert.False(t, createdToken.ExpiresAt.Before(before.Add(24*time.Hour)))
	assert.False(t, createdToken.ExpiresAt.After(after.Add(24*time.Hour)))
	assert.NotNil(t, sessionTx)
	assert.Same(t, sessionTx, tokenTx)

	mockRepo.AssertExpectations(t)
	sessionRepo.AssertExpectations(t)
	refreshRepo.AssertExpectations(t)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestLogin_RefreshTokenExpiryIsCappedBySession(t *testing.T) {
	configureLoginTest(t)
	config.Config.SessionAbsoluteExpiry = "2h"

	userRepo := new(MockUserRepository)
	sessionRepo := new(mockSessionRepository)
	refreshRepo := new(mockRefreshTokenRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := NewUserService(userRepo, refreshRepo, sessionRepo, infra.NewTransactionManager(db))

	password := "password123"
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	require.NoError(t, err)
	user := models.User{
		ID:           "uuid-123",
		Email:        "chintu@example.com",
		PasswordHash: string(hash),
		Status:       models.UserStatusActive,
	}
	userRepo.On("GetByEmail", mock.Anything, user.Email).Return(user, nil).Once()

	var createdSession models.Session
	var createdToken models.RefreshToken
	sqlMock.ExpectBegin()
	sessionRepo.On("Create", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { createdSession = args.Get(2).(models.Session) }).
		Return(nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) { createdToken = args.Get(2).(models.RefreshToken) }).
		Return(nil).Once()
	sqlMock.ExpectCommit()

	before := time.Now()
	resp := s.Login(context.Background(), dto.LoginRequest{Email: user.Email, Password: password})
	after := time.Now()

	require.Equal(t, http.StatusOK, resp.Status)
	assert.False(t, createdSession.ExpiresAt.Before(before.Add(2*time.Hour)))
	assert.False(t, createdSession.ExpiresAt.After(after.Add(2*time.Hour)))
	assert.Equal(t, createdSession.ExpiresAt, createdToken.ExpiresAt)
	assert.Equal(t, createdSession.ID, createdToken.SessionID)
	userRepo.AssertExpectations(t)
	sessionRepo.AssertExpectations(t)
	refreshRepo.AssertExpectations(t)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestLogin_InvalidPassword(t *testing.T) {
	configureLoginTest(t)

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
		On("GetByEmail", mock.Anything, payload.Email).
		Return(user, nil)

	resp := s.Login(context.Background(), payload)

	assert.Equal(t, 401, resp.Status)
	assert.Equal(t, "invalid email or password", resp.Msg)

	mockRepo.AssertExpectations(t)
}

func TestLogin_UserNotFound(t *testing.T) {
	configureLoginTest(t)

	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	payload := dto.LoginRequest{
		Email:    "chintu@example.com",
		Password: "password123",
	}

	mockRepo.
		On("GetByEmail", mock.Anything, payload.Email).
		Return(models.User{}, fmt.Errorf("user not found"))

	resp := s.Login(context.Background(), payload)

	assert.Equal(t, 401, resp.Status)
	assert.Equal(t, "invalid email or password", resp.Msg)

	mockRepo.AssertExpectations(t)
}

func TestCreateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &UserService{UserRepo: mockRepo, txManager: infra.NewTransactionManager(db)}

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

	sqlMock.ExpectBegin()
	mockRepo.On("Insert", payload, mock.AnythingOfType("*sql.Tx")).Return(expectedUser, nil).Once()
	sqlMock.ExpectCommit()

	err = s.Register(context.Background(), payload)

	require.NoError(t, err)
	mockRepo.AssertExpectations(t)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestCreateUser_UnexpectedFailureRollsBackAndReturnsError(t *testing.T) {
	mockRepo := new(MockUserRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &UserService{UserRepo: mockRepo, txManager: infra.NewTransactionManager(db)}

	payload := dto.CreateUserRequest{
		Name:  "Chintu",
		Email: "chintu@example.com",
	}
	internalError := fmt.Errorf("db connection error")

	sqlMock.ExpectBegin()
	mockRepo.On("Insert", payload, mock.AnythingOfType("*sql.Tx")).Return(models.User{}, internalError).Once()
	sqlMock.ExpectRollback()

	err = s.Register(context.Background(), payload)

	assert.ErrorIs(t, err, internalError)
	mockRepo.AssertExpectations(t)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRegister_TransactionBeginFailure(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	userRepo := new(MockUserRepository)
	s := &UserService{UserRepo: userRepo, txManager: infra.NewTransactionManager(db)}
	beginErr := fmt.Errorf("cannot begin transaction")
	sqlMock.ExpectBegin().WillReturnError(beginErr)

	err = s.Register(context.Background(), dto.CreateUserRequest{})

	assert.ErrorIs(t, err, beginErr)
	userRepo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRegister_TransactionCommitFailure(t *testing.T) {
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	userRepo := new(MockUserRepository)
	s := &UserService{UserRepo: userRepo, txManager: infra.NewTransactionManager(db)}
	payload := dto.CreateUserRequest{Email: "chintu@example.com"}
	commitErr := fmt.Errorf("cannot commit transaction")
	sqlMock.ExpectBegin()
	userRepo.On("Insert", payload, mock.AnythingOfType("*sql.Tx")).Return(models.User{}, nil).Once()
	sqlMock.ExpectCommit().WillReturnError(commitErr)

	err = s.Register(context.Background(), payload)

	assert.ErrorIs(t, err, commitErr)
	userRepo.AssertExpectations(t)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestGetUserById_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := "uuid-123"
	expectedUser := models.User{
		ID:    userID,
		Name:  "Chintu",
		Email: "chintu@example.com",
		Phone: "1234567890",
	}

	// Setup expectation
	mockRepo.On("GetById", mock.Anything, userID).Return(expectedUser, nil)

	// Execute
	resp := s.GetUserById(context.Background(), userID)

	// Assert
	assert.Equal(t, 200, resp.Status)
	assert.Equal(t, dto.UserProfileResponse{
		Name:  expectedUser.Name,
		Email: expectedUser.Email,
		Phone: expectedUser.Phone,
	}, resp.Data)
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
