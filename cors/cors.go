package cors

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Apply CORS middleware to the given router
func ApplyCORS(router *gin.Engine, origin string) {
	router.Use(cors.New(cors.Config{
		AllowOriginFunc:  func(value string) bool { return origin != "" && value == origin },
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Kirana-CSRF"},
		ExposeHeaders:    []string{"X-Request-ID", "Retry-After"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}
