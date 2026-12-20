package middleware

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/jwt"
	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const testAuthSecret = "test-auth-middleware-secret-32-bytes!"

type stubUserRepo struct {
	getByID func(ctx context.Context, userID string) (models.User, error)
}

func (s *stubUserRepo) Insert(context.Context, dto.CreateUserRequest, *sql.Tx) (models.User, error) {
	panic("unexpected call")
}
func (s *stubUserRepo) GetAll(context.Context) ([]models.User, error) {
	panic("unexpected call")
}
func (s *stubUserRepo) GetById(ctx context.Context, userID string) (models.User, error) {
	return s.getByID(ctx, userID)
}
func (s *stubUserRepo) GetByEmail(context.Context, string) (models.User, error) {
	panic("unexpected call")
}
func (s *stubUserRepo) UpdateUser(context.Context, string, dto.UpdateUserRequest, *sql.Tx) error {
	panic("unexpected call")
}

type stubSessionRepo struct {
	getByID func(ctx context.Context, sessionID string) (models.Session, error)
}

func (s *stubSessionRepo) Create(context.Context, *sql.Tx, models.Session) error {
	panic("unexpected call")
}
func (s *stubSessionRepo) GetByIDForUpdate(context.Context, *sql.Tx, string) (models.Session, error) {
	panic("unexpected call")
}
func (s *stubSessionRepo) Revoke(context.Context, *sql.Tx, string, string) error {
	panic("unexpected call")
}
func (s *stubSessionRepo) GetByID(ctx context.Context, sessionID string) (models.Session, error) {
	return s.getByID(ctx, sessionID)
}

func setupAuthTestConfig(t *testing.T) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	prev := config.Config
	config.Config.JWTSecret = testAuthSecret
	config.Config.JWTAccessExpiry = "15m"
	t.Cleanup(func() {
		config.Config = prev
	})
}

func makeRawAccessToken(t *testing.T, claims gojwt.MapClaims) string {
	t.Helper()
	tok := gojwt.NewWithClaims(gojwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString([]byte(testAuthSecret))
	if err != nil {
		t.Fatalf("failed to sign token: %v", err)
	}
	return signed
}

type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func performAuthRequest(
	userRepo *stubUserRepo,
	sessionRepo *stubSessionRepo,
	authHeader string,
) (*httptest.ResponseRecorder, bool, string, string) {
	r := gin.New()
	called := false
	var gotUserID, gotEmail string

	r.GET("/protected", AuthMiddleware(userRepo, sessionRepo), func(c *gin.Context) {
		called = true
		gotUserID = c.GetString("user_id")
		gotEmail = c.GetString("email")
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w, called, gotUserID, gotEmail
}

func assertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if w.Code != wantStatus {
		t.Fatalf("expected status %d, got %d (body: %s)", wantStatus, w.Code, w.Body.String())
	}
	var env errorEnvelope
	if err := json.Unmarshal(w.Body.Bytes(), &env); err != nil {
		t.Fatalf("failed to decode error JSON: %v (body: %s)", err, w.Body.String())
	}
	if env.Error.Code != wantCode {
		t.Fatalf("expected error code %q, got %q (body: %s)", wantCode, env.Error.Code, w.Body.String())
	}
}

func TestAuthMiddleware_Success(t *testing.T) {
	setupAuthTestConfig(t)
	userID := uuid.NewString()
	sessionID := uuid.NewString()

	tok, err := jwt.GenerateAccessToken(userID, "stale@example.com", sessionID)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	userRepo := &stubUserRepo{
		getByID: func(_ context.Context, id string) (models.User, error) {
			if id != userID {
				t.Fatalf("unexpected user ID: %s", id)
			}
			return models.User{
				ID:     userID,
				Email:  "current@example.com",
				Status: models.UserStatusActive,
			}, nil
		},
	}
	sessionRepo := &stubSessionRepo{
		getByID: func(_ context.Context, id string) (models.Session, error) {
			if id != sessionID {
				t.Fatalf("unexpected session ID: %s", id)
			}
			return models.Session{
				ID:        sessionID,
				UserID:    userID,
				ExpiresAt: time.Now().Add(time.Hour),
			}, nil
		},
	}

	w, called, gotUserID, gotEmail := performAuthRequest(userRepo, sessionRepo, "Bearer "+tok)
	if w.Code != http.StatusOK || !called {
		t.Fatalf("expected 200 and handler called, got %d called=%v", w.Code, called)
	}
	if gotUserID != userID || gotEmail != "current@example.com" {
		t.Fatalf("expected DB identity (%s, current@example.com), got (%s, %s)", userID, gotUserID, gotEmail)
	}
}

func TestAuthMiddleware_Failures(t *testing.T) {
	setupAuthTestConfig(t)
	userID := uuid.NewString()
	otherUserID := uuid.NewString()
	sessionID := uuid.NewString()
	now := time.Now()
	revokedAt := now.Add(-time.Minute)

	validTok, err := jwt.GenerateAccessToken(userID, "user@example.com", sessionID)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	badUserClaimTok := makeRawAccessToken(t, gojwt.MapClaims{
		"user_id": "not-a-uuid", "session_id": sessionID, "email": "user@example.com",
		"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})
	missingUserClaimTok := makeRawAccessToken(t, gojwt.MapClaims{
		"session_id": sessionID, "email": "user@example.com",
		"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})
	badSessionClaimTok := makeRawAccessToken(t, gojwt.MapClaims{
		"user_id": userID, "session_id": "not-a-uuid", "email": "user@example.com",
		"type": "access", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(),
	})

	tests := []struct {
		name        string
		authHeader  string
		sessionResp models.Session
		sessionErr  error
		userResp    models.User
		userErr     error
		wantStatus  int
		wantCode    string
	}{
		{
			name:       "missing authorization header",
			authHeader: "",
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeUnauthorized,
		},
		{
			name:       "non-bearer scheme",
			authHeader: "Basic abc123",
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeUnauthorized,
		},
		{
			name:       "empty bearer token",
			authHeader: "Bearer ",
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeUnauthorized,
		},
		{
			name:       "invalid jwt",
			authHeader: "Bearer invalid.jwt.token",
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeUnauthorized,
		},
		{
			name:       "invalid user_id claim",
			authHeader: "Bearer " + badUserClaimTok,
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidToken,
		},
		{
			name:       "missing user_id claim",
			authHeader: "Bearer " + missingUserClaimTok,
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidToken,
		},
		{
			name:       "invalid session_id claim",
			authHeader: "Bearer " + badSessionClaimTok,
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidSession,
		},
		{
			name:       "session not found",
			authHeader: "Bearer " + validTok,
			sessionErr: sql.ErrNoRows,
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidSession,
		},
		{
			name:       "session db error",
			authHeader: "Bearer " + validTok,
			sessionErr: errors.New("db down"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   apperrors.CodeInternalError,
		},
		{
			name:       "revoked session",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: userID,
				ExpiresAt: now.Add(time.Hour), RevokedAt: &revokedAt,
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidSession,
		},
		{
			name:       "wrong session owner",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: otherUserID,
				ExpiresAt: now.Add(time.Hour),
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidSession,
		},
		{
			name:       "expired session",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: userID,
				ExpiresAt: now.Add(-time.Second),
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeInvalidSession,
		},
		{
			name:       "user not found",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: userID,
				ExpiresAt: now.Add(time.Hour),
			},
			userErr:    apperrors.ErrUserNotFound,
			wantStatus: http.StatusUnauthorized,
			wantCode:   apperrors.CodeUnauthorized,
		},
		{
			name:       "user db error",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: userID,
				ExpiresAt: now.Add(time.Hour),
			},
			userErr:    errors.New("db down"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   apperrors.CodeInternalError,
		},
		{
			name:       "inactive user account",
			authHeader: "Bearer " + validTok,
			sessionResp: models.Session{
				ID: sessionID, UserID: userID,
				ExpiresAt: now.Add(time.Hour),
			},
			userResp: models.User{
				ID: userID, Email: "user@example.com", Status: models.UserStatusInactive,
			},
			wantStatus: http.StatusForbidden,
			wantCode:   apperrors.CodeAccountInactive,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sessionRepo := &stubSessionRepo{
				getByID: func(context.Context, string) (models.Session, error) {
					return tc.sessionResp, tc.sessionErr
				},
			}
			userRepo := &stubUserRepo{
				getByID: func(context.Context, string) (models.User, error) {
					return tc.userResp, tc.userErr
				},
			}

			w, called, _, _ := performAuthRequest(userRepo, sessionRepo, tc.authHeader)
			if called {
				t.Fatalf("expected handler NOT to be called")
			}
			assertErrorResponse(t, w, tc.wantStatus, tc.wantCode)
		})
	}
}
