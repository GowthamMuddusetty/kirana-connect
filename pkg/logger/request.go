package logger

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func WithRequest(c *gin.Context) *zap.SugaredLogger {
	return Logger.With("request_id", c.GetString("request_id"))
}
