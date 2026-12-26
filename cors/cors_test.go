package cors

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestExposeRequestID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	ApplyCORS(router, "http://localhost:5173")

	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://localhost:5173")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t,
		recorder.Header().Get("Access-Control-Expose-Headers"),
		"X-Request-Id",
	)
	require.Contains(t,
		recorder.Header().Get("Access-Control-Expose-Headers"),
		"Retry-After",
	)
}

func TestCredentialedPreflight(t *testing.T) {
	r := gin.New()
	ApplyCORS(r, "https://shop.example")
	for _, origin := range []string{"https://shop.example", "https://shop.example.invalid", "null"} {
		req := httptest.NewRequest("OPTIONS", "/api/v1/auth/browser/refresh", nil)
		req.Header.Set("Origin", origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		req.Header.Set("Access-Control-Request-Headers", "X-Kirana-CSRF")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if origin != "https://shop.example" {
			require.Equal(t, 403, w.Code)
			require.Empty(t, w.Header().Get("Access-Control-Allow-Origin"))
			continue
		}
		require.Equal(t, 204, w.Code)
		require.Equal(t, origin, w.Header().Get("Access-Control-Allow-Origin"))
		require.Equal(t, "true", w.Header().Get("Access-Control-Allow-Credentials"))
		require.Contains(t, w.Header().Get("Access-Control-Allow-Headers"), "X-Kirana-Csrf")
	}
}
