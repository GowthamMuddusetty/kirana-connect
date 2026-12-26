package handler

import (
	"net/http"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/ratelimit"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/gin-gonic/gin"
)

type authLimits struct {
	ip, subject *ratelimit.Limiter
}

// Each route owns two independent stores. A flood on one route cannot fill another.
func newAuthLimits(ipBurst int, ipInterval time.Duration, subjectBurst int, subjectInterval time.Duration) authLimits {
	newBucket := func(burst int, interval time.Duration) *ratelimit.Limiter {
		limit, err := ratelimit.New(ratelimit.Config{
			Burst: burst, RefillInterval: interval,
			MaxEntries: 10000, IdleTTL: 10 * time.Minute,
		})
		if err != nil {
			panic(err) // Only hard-coded policies are passed here.
		}
		return limit
	}
	return authLimits{ip: newBucket(ipBurst, ipInterval), subject: newBucket(subjectBurst, subjectInterval)}
}

// Charge malformed requests to the peer before reading any JSON.
func (l authLimits) allowIP(c *gin.Context) bool {
	if !allowAuth(c, l.ip, "ip", c.ClientIP()) {
		return false
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16<<10)
	return true
}

func (l authLimits) allowSubject(c *gin.Context, key string) bool {
	return allowAuth(c, l.subject, "subject", key)
}

func allowAuth(c *gin.Context, limit *ratelimit.Limiter, scope, key string) bool {
	ok, delay := limit.Allow(key)
	if !ok {
		response.RateLimited(c, delay)
		logger.WithRequest(c).Warnw("auth rate limited", "route", c.FullPath(),
			"scope", scope, "retry_after", c.Writer.Header().Get("Retry-After"))
	}
	return ok
}
