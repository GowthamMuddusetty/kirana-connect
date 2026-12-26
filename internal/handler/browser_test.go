package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/config"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

const browserLoginBody = `{"email":"test@example.com","password":"password123"}`

func browserClient(t *testing.T, origin string, svc *MockUserService) func(string, string, string, string, string) *httptest.ResponseRecorder {
	prev := config.Config.BrowserOrigin
	config.Config.BrowserOrigin = origin
	t.Cleanup(func() { config.Config.BrowserOrigin = prev })
	r := gin.New()
	SetupRoutes(r, NewGroceryHandler(nil), NewUserHandler(svc), nil, nil)
	return func(path, body, source, csrf, cookie string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("POST", "/api/v1/auth/"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if source != "" {
			req.Header.Set("Origin", source)
		}
		if csrf != "" {
			req.Header.Set("X-Kirana-CSRF", csrf)
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w
	}
}

func TestBrowserSession(t *testing.T) {
	for _, origin := range []string{"https://shop.example", "http://localhost:5173"} {
		t.Run(origin, func(t *testing.T) {
			svc := new(MockUserService)
			post := browserClient(t, origin, svc)
			expiry := time.Now().Add(time.Hour).Truncate(time.Second)
			tokens := dto.LoginResponse{AccessToken: "access", RefreshToken: "first", RefreshExpiresAt: expiry}
			svc.On("Login", mock.Anything, mock.Anything).Return(tokens, nil).Once()
			tokens.RefreshToken = "second"
			svc.On("Refresh", mock.Anything, dto.RefreshTokenRequest{RefreshToken: "first"}).Return(tokens, nil).Once()
			svc.On("Logout", mock.Anything, dto.LogoutRequest{RefreshToken: "second"}).Return(nil).Once()
			for _, step := range []struct{ op, body, cookie, want string }{
				{"login", browserLoginBody, "", "first"}, {"refresh", "", "kc_refresh=first", "second"}, {"logout", "", "kc_refresh=second", ""},
			} {
				w := post("browser/"+step.op, step.body, origin, "1", step.cookie)
				require.Equal(t, 200, w.Code)
				require.Equal(t, "no-store", w.Header().Get("Cache-Control"))
				cookies := w.Result().Cookies()
				require.Len(t, cookies, 1)
				c := cookies[0]
				require.Equal(t, "kc_refresh", c.Name)
				require.Equal(t, step.want, c.Value)
				require.True(t, c.HttpOnly)
				require.Equal(t, origin == "https://shop.example", c.Secure)
				require.Equal(t, http.SameSiteStrictMode, c.SameSite)
				require.Empty(t, c.Domain)
				require.Equal(t, browserPath, c.Path)
				if step.op == "logout" {
					require.Negative(t, c.MaxAge)
					continue
				}
				require.True(t, c.Expires.Equal(expiry))
				require.Contains(t, w.Body.String(), `"access_token":"access"`)
				require.NotContains(t, w.Body.String(), "refresh_token")
				require.NotContains(t, w.Body.String(), step.want)
			}
			svc.AssertExpectations(t)
		})
	}
}

func TestBrowserRejectsUnsafeRequests(t *testing.T) {
	const origin = "https://shop.example"
	svc := new(MockUserService)
	post := browserClient(t, origin, svc)
	for _, op := range []string{"login", "refresh", "logout"} {
		for _, pair := range [][2]string{{"", "1"}, {"https://wrong.example", "1"}, {origin, ""}, {origin, "0"}} {
			require.Equal(t, 403, post("browser/"+op, "", pair[0], pair[1], "kc_refresh=first").Code)
		}
	}
	require.Equal(t, 401, post("browser/refresh", "", origin, "1", "").Code)
	require.Equal(t, 400, post("browser/refresh", "{}", origin, "1", "kc_refresh=first").Code)
	require.Equal(t, 400, post("browser/logout", "", origin, "1", "kc_refresh=a; kc_refresh=b").Code)
	require.Equal(t, 200, post("browser/logout", "", origin, "1", "").Code)
	svc.On("Refresh", mock.Anything, mock.Anything).Return(dto.LoginResponse{}, apperrors.ErrInvalidRefreshToken).Once()
	w := post("browser/refresh", "", origin, "1", "kc_refresh=old")
	require.Equal(t, 401, w.Code)
	require.Len(t, w.Result().Cookies(), 1)
	require.Negative(t, w.Result().Cookies()[0].MaxAge)
	svc.AssertExpectations(t)
	disabled := browserClient(t, "", svc)
	require.Equal(t, 403, disabled("browser/login", browserLoginBody, origin, "1", "").Code)
}

func TestBrowserAndJSONShareLimit(t *testing.T) {
	const origin = "https://shop.example"
	svc := new(MockUserService)
	post := browserClient(t, origin, svc)
	svc.On("Login", mock.Anything, mock.Anything).Return(dto.LoginResponse{AccessToken: "access", RefreshToken: "legacy"}, nil).Times(5)
	for i := 0; i < 5; i++ {
		w := post("login", browserLoginBody, "", "", "")
		require.Equal(t, 200, w.Code)
		require.Contains(t, w.Body.String(), `"refresh_token":"legacy"`)
		require.Empty(t, w.Result().Cookies())
	}
	w := post("browser/login", browserLoginBody, origin, "1", "")
	require.Equal(t, 429, w.Code)
	require.NotEmpty(t, w.Header().Get("Retry-After"))
	svc.AssertExpectations(t)
}
