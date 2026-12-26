package user

import (
	"context"
	"database/sql"
	"fmt"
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

// Keep transaction identity, but prevent testify from formatting live sql.Tx
// fields while database/sql finishes its background cleanup.
type txArg struct{ tx *sql.Tx }

func (txArg) String() string { return "SQL transaction" }

// MockUserRepository implements userrepo.RepositoryInterface
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Insert(ctx context.Context, payload dto.CreateUserRequest, tx *sql.Tx) (models.User, error) {
	args := m.Called(ctx, payload, txArg{tx})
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

func (m *MockUserRepository) UpdateUser(ctx context.Context, userID string, payload dto.UpdateUserRequest, tx *sql.Tx) error {
	args := m.Called(ctx, userID, payload, txArg{tx})
	return args.Error(0)
}

type mockSessionRepository struct{ mock.Mock }

func (m *mockSessionRepository) Create(ctx context.Context, tx *sql.Tx, session models.Session) error {
	return m.Called(ctx, txArg{tx}, session).Error(0)
}

func (m *mockSessionRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id string) (models.Session, error) {
	args := m.Called(ctx, txArg{tx}, id)
	return args.Get(0).(models.Session), args.Error(1)
}

func (m *mockSessionRepository) GetByID(ctx context.Context, id string) (models.Session, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(models.Session), args.Error(1)
}

func (m *mockSessionRepository) Revoke(ctx context.Context, tx *sql.Tx, id, reason string) error {
	return m.Called(ctx, txArg{tx}, id, reason).Error(0)
}

type mockRefreshTokenRepository struct{ mock.Mock }

func (m *mockRefreshTokenRepository) CreateWithTx(ctx context.Context, tx *sql.Tx, token models.RefreshToken) error {
	return m.Called(ctx, txArg{tx}, token).Error(0)
}

func (m *mockRefreshTokenRepository) GetByHash(ctx context.Context, hash [32]byte) (models.RefreshToken, error) {
	args := m.Called(ctx, hash)
	return args.Get(0).(models.RefreshToken), args.Error(1)
}

func (m *mockRefreshTokenRepository) RevokeForRotation(ctx context.Context, tx *sql.Tx, hash [32]byte) (bool, error) {
	args := m.Called(ctx, txArg{tx}, hash)
	return args.Bool(0), args.Error(1)
}

func (m *mockRefreshTokenRepository) RevokeSessionWithTx(ctx context.Context, tx *sql.Tx, id, reason string) error {
	return m.Called(ctx, txArg{tx}, id, reason).Error(0)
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
			sessionTx = args.Get(1).(txArg).tx
			createdSession = args.Get(2).(models.Session)
		}).Return(nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.Anything, mock.Anything).
		Run(func(args mock.Arguments) {
			tokenTx = args.Get(1).(txArg).tx
			createdToken = args.Get(2).(models.RefreshToken)
		}).Return(nil).Once()
	sqlMock.ExpectCommit()
	before := time.Now()
	loginResp, err := s.Login(context.Background(), payload)
	after := time.Now()

	require.NoError(t, err)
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
	_, err = s.Login(context.Background(), dto.LoginRequest{Email: user.Email, Password: password})
	after := time.Now()

	require.NoError(t, err)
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

	_, err := s.Login(context.Background(), payload)

	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)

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
		Return(models.User{}, apperrors.ErrUserNotFound)

	_, err := s.Login(context.Background(), payload)

	assert.ErrorIs(t, err, apperrors.ErrInvalidCredentials)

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
	mockRepo.On("Insert", mock.Anything, payload, mock.IsType(txArg{})).Return(expectedUser, nil).Once()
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
	mockRepo.On("Insert", mock.Anything, payload, mock.IsType(txArg{})).Return(models.User{}, internalError).Once()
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
	userRepo.AssertNotCalled(t, "Insert", mock.Anything, mock.Anything, mock.Anything)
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
	userRepo.On("Insert", mock.Anything, payload, mock.IsType(txArg{})).Return(models.User{}, nil).Once()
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
	resp, err := s.GetUserById(context.Background(), userID)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, dto.UserProfileResponse{
		Name:  expectedUser.Name,
		Email: expectedUser.Email,
		Phone: expectedUser.Phone,
	}, resp)
	mockRepo.AssertExpectations(t)
}

func TestGetUserById_NotFound(t *testing.T) {
	mockRepo := new(MockUserRepository)
	s := &UserService{UserRepo: mockRepo}

	userID := uuid.New().String()

	mockRepo.On("GetById", mock.Anything, userID).
		Return(models.User{}, fmt.Errorf("%w: %s", apperrors.ErrUserNotFound, userID))

	_, err := s.GetUserById(context.Background(), userID)

	assert.ErrorIs(t, err, apperrors.ErrUserNotFound)

	mockRepo.AssertExpectations(t)
}

func TestUpdateUser_Success(t *testing.T) {
	mockRepo := new(MockUserRepository)
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	s := &UserService{UserRepo: mockRepo, txManager: infra.NewTransactionManager(db)}

	userID := "uuid-123"
	newName := "Chintu Updated"
	payload := dto.UpdateUserRequest{
		Name: &newName,
	}

	// Setup expectation
	sqlMock.ExpectBegin()
	mockRepo.On("UpdateUser", mock.Anything, userID, payload, mock.IsType(txArg{})).Return(nil).Once()
	sqlMock.ExpectCommit()

	// Execute
	err = s.UpdateUser(context.Background(), userID, payload)

	// Assert
	require.NoError(t, err)
	require.NoError(t, sqlMock.ExpectationsWereMet())
	mockRepo.AssertExpectations(t)
}

func newMockUserService(t *testing.T) (*UserService, *MockUserRepository, *mockSessionRepository, *mockRefreshTokenRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, sqlMock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	userRepo := new(MockUserRepository)
	sessionRepo := new(mockSessionRepository)
	refreshRepo := new(mockRefreshTokenRepository)
	svc := NewUserService(userRepo, refreshRepo, sessionRepo, infra.NewTransactionManager(db))
	return svc, userRepo, sessionRepo, refreshRepo, sqlMock
}

func activeUserWithPassword(t *testing.T, id, email, password string) models.User {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	require.NoError(t, err)
	return models.User{
		ID:           id,
		Email:        email,
		PasswordHash: string(hash),
		Status:       models.UserStatusActive,
	}
}

func TestLogin_InactiveAccount(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, _ := newMockUserService(t)

	u := activeUserWithPassword(t, uuid.NewString(), "inactive@example.com", "ValidPass123!")
	u.Status = models.UserStatusInactive
	userRepo.On("GetByEmail", mock.Anything, u.Email).Return(u, nil).Once()

	resp, err := svc.Login(context.Background(), dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	assert.ErrorIs(t, err, apperrors.ErrAccountInactive)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
	sessionRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "CreateWithTx", mock.Anything, mock.Anything, mock.Anything)
}

func TestLogin_SessionCreateFailureRollsBackAndReturnsNoTokens(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	u := activeUserWithPassword(t, uuid.NewString(), "user@example.com", "ValidPass123!")
	userRepo.On("GetByEmail", mock.Anything, u.Email).Return(u, nil).Once()
	sqlMock.ExpectBegin()
	sessionRepo.On("Create", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.Session")).
		Return(fmt.Errorf("session insert failed")).Once()
	sqlMock.ExpectRollback()

	resp, err := svc.Login(context.Background(), dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.Error(t, err)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
	refreshRepo.AssertNotCalled(t, "CreateWithTx", mock.Anything, mock.Anything, mock.Anything)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestLogin_RefreshCreateFailureRollsBackAndReturnsNoTokens(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	u := activeUserWithPassword(t, uuid.NewString(), "user@example.com", "ValidPass123!")
	userRepo.On("GetByEmail", mock.Anything, u.Email).Return(u, nil).Once()
	sqlMock.ExpectBegin()
	sessionRepo.On("Create", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.Session")).
		Return(nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.RefreshToken")).
		Return(fmt.Errorf("refresh insert failed")).Once()
	sqlMock.ExpectRollback()

	resp, err := svc.Login(context.Background(), dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.Error(t, err)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestLogin_CommitFailureReturnsNoTokens(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	u := activeUserWithPassword(t, uuid.NewString(), "user@example.com", "ValidPass123!")
	userRepo.On("GetByEmail", mock.Anything, u.Email).Return(u, nil).Once()
	sqlMock.ExpectBegin()
	sessionRepo.On("Create", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.Session")).
		Return(nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.RefreshToken")).
		Return(nil).Once()
	sqlMock.ExpectCommit().WillReturnError(fmt.Errorf("commit failed"))

	resp, err := svc.Login(context.Background(), dto.LoginRequest{Email: u.Email, Password: "ValidPass123!"})
	require.Error(t, err)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRefresh_SuccessAndCapsExpiryAtSession(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	userID := uuid.NewString()
	sessionID := uuid.NewString()
	rawRefresh := "old-refresh-token"
	oldHash := jwt.HashRefreshToken(rawRefresh)
	sessionExpiresAt := time.Now().Add(2 * time.Hour).Truncate(time.Second)

	refreshRepo.On("GetByHash", mock.Anything, oldHash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: oldHash,
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()
	userRepo.On("GetById", mock.Anything, userID).Return(models.User{
		ID: userID, Email: "user@example.com", Status: models.UserStatusActive,
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).Return(models.Session{
		ID: sessionID, UserID: userID, ExpiresAt: sessionExpiresAt,
	}, nil).Once()
	refreshRepo.On("RevokeForRotation", mock.Anything, mock.IsType(txArg{}), oldHash).Return(true, nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.IsType(txArg{}), mock.MatchedBy(func(tok models.RefreshToken) bool {
		return tok.UserID == userID &&
			tok.SessionID == sessionID &&
			tok.TokenHash != oldHash &&
			tok.ExpiresAt.Equal(sessionExpiresAt)
	})).Return(nil).Once()
	sqlMock.ExpectCommit()

	resp, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: rawRefresh})
	require.NoError(t, err)
	assert.NotEmpty(t, resp.AccessToken)
	assert.NotEmpty(t, resp.RefreshToken)
	assert.NotEqual(t, rawRefresh, resp.RefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRefresh_UnknownToken(t *testing.T) {
	configureLoginTest(t)
	svc, _, _, refreshRepo, _ := newMockUserService(t)

	raw := "unknown-token"
	refreshRepo.On("GetByHash", mock.Anything, jwt.HashRefreshToken(raw)).
		Return(models.RefreshToken{}, sql.ErrNoRows).Once()

	resp, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
}

func TestRefresh_ExpiredTokenDoesNotRevokeSession(t *testing.T) {
	configureLoginTest(t)
	svc, _, sessionRepo, refreshRepo, _ := newMockUserService(t)

	raw := "expired-token"
	hash := jwt.HashRefreshToken(raw)
	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: uuid.NewString(), SessionID: uuid.NewString(), TokenHash: hash,
		ExpiresAt: time.Now().Add(-time.Minute),
	}, nil).Once()

	_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	sessionRepo.AssertNotCalled(t, "Revoke", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "RevokeSessionWithTx", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestRefresh_RevokedForLogoutDoesNotCompromiseSession(t *testing.T) {
	configureLoginTest(t)
	svc, _, sessionRepo, refreshRepo, _ := newMockUserService(t)

	raw := "logged-out-token"
	hash := jwt.HashRefreshToken(raw)
	revokedAt := time.Now().Add(-time.Minute)
	reason := models.RevocationReasonLogout

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: uuid.NewString(), SessionID: uuid.NewString(), TokenHash: hash,
		ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &revokedAt, RevocationReason: &reason,
	}, nil).Once()

	_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	sessionRepo.AssertNotCalled(t, "Revoke", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
	refreshRepo.AssertNotCalled(t, "RevokeSessionWithTx", mock.Anything, mock.Anything, mock.Anything, mock.Anything)
}

func TestRefresh_RevokedForRotationTriggersCompromise(t *testing.T) {
	configureLoginTest(t)
	svc, _, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	sessionID := uuid.NewString()
	userID := uuid.NewString()
	raw := "rotated-token"
	hash := jwt.HashRefreshToken(raw)
	revokedAt := time.Now().Add(-time.Minute)
	reason := models.RevocationReasonRotation

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: hash,
		ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &revokedAt, RevocationReason: &reason,
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
		Return(models.Session{ID: sessionID, UserID: userID}, nil).Once()
	sessionRepo.On("Revoke", mock.Anything, mock.IsType(txArg{}), sessionID, models.SessionRevocationReasonCompromised).
		Return(nil).Once()
	refreshRepo.On("RevokeSessionWithTx", mock.Anything, mock.IsType(txArg{}), sessionID, models.RevocationReasonCompromised).
		Return(nil).Once()
	sqlMock.ExpectCommit()

	_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRefresh_InactiveUser(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, _ := newMockUserService(t)

	userID := uuid.NewString()
	raw := "active-token-inactive-user"
	hash := jwt.HashRefreshToken(raw)

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: uuid.NewString(), TokenHash: hash,
		ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()
	userRepo.On("GetById", mock.Anything, userID).Return(models.User{
		ID: userID, Status: models.UserStatusInactive,
	}, nil).Once()

	_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	sessionRepo.AssertNotCalled(t, "GetByIDForUpdate", mock.Anything, mock.Anything, mock.Anything)
}

func TestRefresh_InvalidSessionStatesRejected(t *testing.T) {
	revokedAt := time.Now().Add(-time.Minute)
	cases := []struct {
		name    string
		session func(sessionID, userID string) models.Session
	}{
		{
			name: "wrong owner",
			session: func(sessionID, _ string) models.Session {
				return models.Session{ID: sessionID, UserID: uuid.NewString(), ExpiresAt: time.Now().Add(time.Hour)}
			},
		},
		{
			name: "revoked session",
			session: func(sessionID, userID string) models.Session {
				return models.Session{ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &revokedAt}
			},
		},
		{
			name: "expired session",
			session: func(sessionID, userID string) models.Session {
				return models.Session{ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(-time.Second)}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			configureLoginTest(t)
			svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

			userID := uuid.NewString()
			sessionID := uuid.NewString()
			raw := "refresh-token"
			hash := jwt.HashRefreshToken(raw)
			activeToken := models.RefreshToken{
				UserID: userID, SessionID: sessionID, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour),
			}

			refreshRepo.On("GetByHash", mock.Anything, hash).Return(activeToken, nil).Twice()
			userRepo.On("GetById", mock.Anything, userID).Return(models.User{
				ID: userID, Email: "u@example.com", Status: models.UserStatusActive,
			}, nil).Once()

			sqlMock.ExpectBegin()
			sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
				Return(tc.session(sessionID, userID), nil).Once()
			sqlMock.ExpectRollback()

			_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
			assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
			refreshRepo.AssertNotCalled(t, "CreateWithTx", mock.Anything, mock.Anything, mock.Anything)
			require.NoError(t, sqlMock.ExpectationsWereMet())
		})
	}
}

func TestRefresh_RevokeForRotationFalseRechecksAndCompromises(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	userID := uuid.NewString()
	sessionID := uuid.NewString()
	raw := "raced-token"
	hash := jwt.HashRefreshToken(raw)
	revokedAt := time.Now().Add(-time.Second)
	reason := models.RevocationReasonRotation

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()
	userRepo.On("GetById", mock.Anything, userID).Return(models.User{
		ID: userID, Email: "u@example.com", Status: models.UserStatusActive,
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
		Return(models.Session{ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}, nil).Once()
	refreshRepo.On("RevokeForRotation", mock.Anything, mock.IsType(txArg{}), hash).Return(false, nil).Once()
	sqlMock.ExpectRollback()

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: hash,
		ExpiresAt: time.Now().Add(time.Hour), RevokedAt: &revokedAt, RevocationReason: &reason,
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
		Return(models.Session{ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}, nil).Once()
	sessionRepo.On("Revoke", mock.Anything, mock.IsType(txArg{}), sessionID, models.SessionRevocationReasonCompromised).
		Return(nil).Once()
	refreshRepo.On("RevokeSessionWithTx", mock.Anything, mock.IsType(txArg{}), sessionID, models.RevocationReasonCompromised).
		Return(nil).Once()
	sqlMock.ExpectCommit()

	_, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	assert.ErrorIs(t, err, apperrors.ErrInvalidRefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestRefresh_CreateReplacementFailureRollsBack(t *testing.T) {
	configureLoginTest(t)
	svc, userRepo, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	userID := uuid.NewString()
	sessionID := uuid.NewString()
	raw := "refresh-token"
	hash := jwt.HashRefreshToken(raw)

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()
	userRepo.On("GetById", mock.Anything, userID).Return(models.User{
		ID: userID, Email: "u@example.com", Status: models.UserStatusActive,
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
		Return(models.Session{ID: sessionID, UserID: userID, ExpiresAt: time.Now().Add(time.Hour)}, nil).Once()
	refreshRepo.On("RevokeForRotation", mock.Anything, mock.IsType(txArg{}), hash).Return(true, nil).Once()
	refreshRepo.On("CreateWithTx", mock.Anything, mock.IsType(txArg{}), mock.AnythingOfType("models.RefreshToken")).
		Return(fmt.Errorf("insert failed")).Once()
	sqlMock.ExpectRollback()

	resp, err := svc.Refresh(context.Background(), dto.RefreshTokenRequest{RefreshToken: raw})
	require.Error(t, err)
	assert.Empty(t, resp.AccessToken)
	assert.Empty(t, resp.RefreshToken)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}

func TestLogout_UnknownTokenIsIdempotent(t *testing.T) {
	configureLoginTest(t)
	svc, _, sessionRepo, refreshRepo, _ := newMockUserService(t)

	raw := "missing-token"
	refreshRepo.On("GetByHash", mock.Anything, jwt.HashRefreshToken(raw)).
		Return(models.RefreshToken{}, sql.ErrNoRows).Once()

	err := svc.Logout(context.Background(), dto.LogoutRequest{RefreshToken: raw})
	require.NoError(t, err)
	sessionRepo.AssertNotCalled(t, "GetByIDForUpdate", mock.Anything, mock.Anything, mock.Anything)
}

func TestLogout_RevokesSessionAndTokens(t *testing.T) {
	configureLoginTest(t)
	svc, _, sessionRepo, refreshRepo, sqlMock := newMockUserService(t)

	userID := uuid.NewString()
	sessionID := uuid.NewString()
	raw := "active-refresh"
	hash := jwt.HashRefreshToken(raw)

	refreshRepo.On("GetByHash", mock.Anything, hash).Return(models.RefreshToken{
		UserID: userID, SessionID: sessionID, TokenHash: hash, ExpiresAt: time.Now().Add(time.Hour),
	}, nil).Once()

	sqlMock.ExpectBegin()
	sessionRepo.On("GetByIDForUpdate", mock.Anything, mock.IsType(txArg{}), sessionID).
		Return(models.Session{ID: sessionID, UserID: userID}, nil).Once()
	sessionRepo.On("Revoke", mock.Anything, mock.IsType(txArg{}), sessionID, models.SessionRevocationReasonLogout).
		Return(nil).Once()
	refreshRepo.On("RevokeSessionWithTx", mock.Anything, mock.IsType(txArg{}), sessionID, models.RevocationReasonLogout).
		Return(nil).Once()
	sqlMock.ExpectCommit()

	err := svc.Logout(context.Background(), dto.LogoutRequest{RefreshToken: raw})
	require.NoError(t, err)
	require.NoError(t, sqlMock.ExpectationsWereMet())
}
