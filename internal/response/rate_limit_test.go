package response_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/middleware"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRateLimited(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name          string
		retryAfter    time.Duration
		expectedRetry string
	}{
		{
			name:          "whole seconds",
			retryAfter:    12 * time.Second,
			expectedRetry: "12",
		},
		{
			name:          "fractional seconds round up",
			retryAfter:    2700 * time.Millisecond,
			expectedRetry: "3",
		},
		{
			name:          "less than one second",
			retryAfter:    500 * time.Millisecond,
			expectedRetry: "1",
		},
		{
			name:          "zero duration",
			retryAfter:    0,
			expectedRetry: "1",
		},
		{
			name:          "negative duration",
			retryAfter:    -5 * time.Second,
			expectedRetry: "1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(middleware.RequestIDMiddleware())

			handlerExecuted := false

			router.POST("/test",
				func(c *gin.Context) {
					response.RateLimited(c, tt.retryAfter)
				},
				func(c *gin.Context) {
					handlerExecuted = true
					c.Status(http.StatusOK)
				},
			)

			req := httptest.NewRequest(
				http.MethodPost,
				"/test",
				nil,
			)

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			// Verify HTTP status.
			require.Equal(t, http.StatusTooManyRequests, recorder.Code)

			// Verify response headers.
			require.Equal(t, tt.expectedRetry,
				recorder.Header().Get("Retry-After"))

			require.Equal(t, "no-store",
				recorder.Header().Get("Cache-Control"))

			require.NotEmpty(t,
				recorder.Header().Get("X-Request-ID"))

			// Verify the existing API error response structure.
			require.JSONEq(t, `{
                "error": {
                    "code": "RATE_LIMITED",
                    "message": "Too many requests. Please wait before trying again."
                }
            }`, recorder.Body.String())

			// Ensure the next handler never executes.
			require.False(t, handlerExecuted)
		})
	}
}
