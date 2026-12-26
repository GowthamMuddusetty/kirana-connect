package handler

import (
	"net/http"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	"github.com/gin-gonic/gin"
)

const (
	browserPath   = "/api/v1/auth/browser"
	refreshCookie = "kc_refresh"
	browserKey    = "browserAuth"
)

// Require an explicit browser origin and a non-simple header even for login.
// Only server-side route registration can select the cookie transport.
func browserGuard(origin string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		r := c.Request
		if origin == "" || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin ||
			len(r.Header.Values("X-Kirana-CSRF")) != 1 || r.Header.Get("X-Kirana-CSRF") != "1" {
			response.AbortWithError(c, 403, apperrors.CodeForbidden, "browser request rejected")
			return
		}
		c.Set(browserKey, origin)
		c.Next()
	}
}

func setRefreshCookie(c *gin.Context, value string, expiry time.Time) {
	cookie := &http.Cookie{Name: refreshCookie, Value: value, Path: browserPath,
		HttpOnly: true, Secure: c.GetString(browserKey) != "http://localhost:5173",
		SameSite: http.SameSiteStrictMode, Expires: expiry.UTC()}
	if value == "" {
		cookie.MaxAge = -1
		cookie.Expires = time.Unix(1, 0).UTC()
	}
	http.SetCookie(c.Writer, cookie)
}

func sendTokens(c *gin.Context, message string, tokens dto.LoginResponse) {
	c.Header("Cache-Control", "no-store")
	if c.GetString(browserKey) == "" {
		response.Success(c, http.StatusOK, message, tokens, nil)
		return
	}
	setRefreshCookie(c, tokens.RefreshToken, tokens.RefreshExpiresAt)
	response.Success(c, http.StatusOK, message, gin.H{"access_token": tokens.AccessToken}, nil)
}

// Browser clients send no payload. Reject mixed transports and ambiguous cookies.
func browserToken(c *gin.Context) (string, bool) {
	if c.Request.ContentLength != 0 || len(c.Request.TransferEncoding) > 0 {
		response.AbortWithError(c, 400, apperrors.CodeInvalidRequest, "request body must be empty")
		return "", false
	}
	cookies := c.Request.CookiesNamed(refreshCookie)
	if len(cookies) > 1 {
		response.AbortWithError(c, 400, apperrors.CodeInvalidRequest, "ambiguous refresh cookie")
		return "", false
	}
	if len(cookies) == 0 {
		return "", true
	}
	return cookies[0].Value, true
}
