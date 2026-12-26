package response

import (
	"net/http"
	"strconv"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/gin-gonic/gin"
)

// RateLimited stops request processing and returns a consistent
// HTTP 429 response with the recommended retry duration.
func RateLimited(c *gin.Context, retryAfter time.Duration) {
	// Round up fractional seconds to avoid retrying too early.
	seconds := retryAfter / time.Second

	if retryAfter%time.Second > 0 {
		seconds++
	}

	// Always return at least one second.
	seconds = max(seconds, 1)

	c.Header("Retry-After", strconv.FormatInt(int64(seconds), 10))
	c.Header("Cache-Control", "no-store")

	AbortWithError(
		c,
		http.StatusTooManyRequests,
		apperrors.CodeRateLimited,
		"Too many requests. Please wait before trying again.",
	)
}
