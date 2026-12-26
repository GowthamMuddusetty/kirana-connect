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
	ApplyCORS(router)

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
