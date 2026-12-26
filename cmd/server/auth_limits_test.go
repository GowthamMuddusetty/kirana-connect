package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/handler"
	"github.com/GowthamMuddusetty/kirana-connect/internal/middleware"
	"github.com/GowthamMuddusetty/kirana-connect/internal/service/user"
	"github.com/stretchr/testify/require"
)

type authStub struct {
	user.UserServiceInterface
	calls int
}

func (s *authStub) Login(context.Context, dto.LoginRequest) (dto.LoginResponse, error) {
	s.calls++
	return dto.LoginResponse{}, apperrors.ErrInvalidCredentials
}
func (s *authStub) Register(context.Context, dto.CreateUserRequest) error {
	s.calls++
	return nil
}
func (s *authStub) Refresh(context.Context, dto.RefreshTokenRequest) (dto.LoginResponse, error) {
	s.calls++
	return dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken
}
func (s *authStub) Logout(context.Context, dto.LogoutRequest) error {
	s.calls++
	return nil
}

func authClient(t *testing.T, svc *authStub) func(string, string, int) *httptest.ResponseRecorder {
	t.Helper()
	r, err := newRouter()
	require.NoError(t, err)
	r.Use(middleware.RequestIDMiddleware())
	handler.SetupRoutes(r, handler.NewGroceryHandler(nil), handler.NewUserHandler(svc), nil, nil)
	seq := 0
	return func(route, body string, peer int) *httptest.ResponseRecorder {
		seq++
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/"+route, strings.NewReader(body))
		req.RemoteAddr = fmt.Sprintf("192.0.2.%d:%d", peer, 4000+seq)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", fmt.Sprintf("203.0.113.%d", seq))
		req.Header.Set("X-Real-IP", fmt.Sprintf("198.51.100.%d", seq))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
}

func TestAuthLimits(t *testing.T) {
	for _, tc := range []struct {
		route, body, variant, other   string
		ipBurst, subjectBurst, status int
	}{
		{"login", `{"email":"a@example.com","password":"password123"}`, `{"email":" A@Example.com ","password":"changed"}`, `{"email":"b@example.com","password":"password123"}`, 20, 5, 401},
		{"register", `{"email":"a@example.com","name":"John","phone":"1234567890","password":"password123"}`, `{"email":" A@Example.com ","name":"John","phone":"1234567891","password":"password123"}`, `{"email":"b@example.com","name":"John","phone":"1234567892","password":"password123"}`, 5, 3, 201},
		{"refresh", `{"refresh_token":"token-a"}`, `{"refresh_token":"token-a"}`, `{"refresh_token":"token-b"}`, 60, 5, 401},
	} {
		t.Run(tc.route+"/subject", func(t *testing.T) {
			svc := new(authStub)
			post := authClient(t, svc)
			for i := 1; i <= tc.subjectBurst; i++ {
				require.Equal(t, tc.status, post(tc.route, tc.body, i).Code)
			}
			w := post(tc.route, tc.variant, 90)
			require.Equal(t, 429, w.Code)
			require.Equal(t, tc.subjectBurst, svc.calls)
			require.NotEmpty(t, w.Header().Get("X-Request-ID"))
			seconds, err := strconv.Atoi(w.Header().Get("Retry-After"))
			require.NoError(t, err)
			require.Positive(t, seconds)
			require.Contains(t, w.Body.String(), "RATE_LIMITED")
			require.Equal(t, tc.status, post(tc.route, tc.other, 90).Code)
		})
		t.Run(tc.route+"/peer", func(t *testing.T) {
			svc := new(authStub)
			post := authClient(t, svc)
			for i := 0; i < tc.ipBurst; i++ {
				require.Equal(t, 400, post(tc.route, "{", 1).Code)
			}
			require.Equal(t, 429, post(tc.route, tc.body, 1).Code)
			require.Zero(t, svc.calls)
			require.Equal(t, tc.status, post(tc.route, tc.body, 2).Code)
			require.Equal(t, 200, post("logout", `{"refresh_token":"token-a"}`, 1).Code)
			other := "login"
			if tc.route == "login" {
				other = "register"
			}
			require.Equal(t, 400, post(other, "{", 1).Code)
		})
	}
}

func TestAuthBodyLimit(t *testing.T) {
	svc := new(authStub)
	post := authClient(t, svc)
	body := `{"refresh_token":"` + strings.Repeat("x", 16<<10) + `"}`
	require.Equal(t, 400, post("refresh", body, 1).Code)
	require.Zero(t, svc.calls)
}
