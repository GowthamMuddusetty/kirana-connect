package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestRequestIDMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestIDMiddleware())

	router.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, c.GetString("request_id"))
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	router.ServeHTTP(recorder, req)

	requestID := recorder.Header().Get("X-Request-ID")

	require.Equal(t, http.StatusOK, recorder.Code)
	require.NotEmpty(t, requestID)
	require.NoError(t, uuid.Validate(requestID))
	require.Equal(t, requestID, recorder.Body.String())
}

func TestRequestIDUniqueness(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestIDMiddleware())

	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	first := httptest.NewRecorder()
	second := httptest.NewRecorder()

	router.ServeHTTP(first,
		httptest.NewRequest(http.MethodGet, "/test", nil))

	router.ServeHTTP(second,
		httptest.NewRequest(http.MethodGet, "/test", nil))

	firstID := first.Header().Get("X-Request-ID")
	secondID := second.Header().Get("X-Request-ID")

	require.NoError(t, uuid.Validate(firstID))
	require.NoError(t, uuid.Validate(secondID))
	require.NotEqual(t, firstID, secondID)
}

func TestRequestIDOnErrors(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestIDMiddleware())

	router.GET("/unauthorized", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusUnauthorized)
	})

	router.GET("/error", func(c *gin.Context) {
		c.AbortWithStatus(http.StatusInternalServerError)
	})

	tests := []struct {
		path   string
		status int
	}{
		{"/unauthorized", 401},
		{"/not-found", 404},
		{"/error", 500},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)

			router.ServeHTTP(recorder, req)

			require.Equal(t, tt.status, recorder.Code)
			require.NoError(t, uuid.Validate(
				recorder.Header().Get("X-Request-ID"),
			))
		})
	}
}

func TestRequestIDIgnoresClientHeader(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(RequestIDMiddleware())

	router.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	clientID := uuid.NewString()

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Request-ID", clientID)

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	requestID := recorder.Header().Get("X-Request-ID")

	require.NoError(t, uuid.Validate(requestID))
	require.NotEqual(t, clientID, requestID)
}

func TestRequestIDLogCorrelation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zap.ErrorLevel)

	originalLogger := logger.Logger
	logger.Logger = zap.New(core).Sugar()

	t.Cleanup(func() {
		logger.Logger = originalLogger
	})

	router := gin.New()
	router.Use(RequestIDMiddleware())

	router.GET("/test", func(c *gin.Context) {
		logger.WithRequest(c).Error("test error")
		c.Status(http.StatusInternalServerError)
	})

	recorder := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)

	router.ServeHTTP(recorder, req)

	requestID := recorder.Header().Get("X-Request-ID")

	require.Equal(t, 500, recorder.Code)
	require.NoError(t, uuid.Validate(requestID))
	require.Equal(t, 1, logs.Len())
	require.Equal(t, requestID,
		logs.All()[0].ContextMap()["request_id"])
}
