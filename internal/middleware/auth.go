package middleware

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/models"
	sessionrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/session"
	userrepo "github.com/GowthamMuddusetty/kirana-connect/internal/repo/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/jwt"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AuthMiddleware(
	repo userrepo.RepositoryInterface,
	sessionRepo sessionrepo.SessionRepositoryInterface,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "missing authorization header",
			})
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid authorization header",
			})
			return
		}

		claims, err := jwt.ValidateAccessToken(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid token",
			})
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok || uuid.Validate(userID) != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid user ID",
			})
			return
		}

		sessionID, ok := claims["session_id"].(string)
		if !ok || uuid.Validate(sessionID) != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid session ID",
			})
			return
		}

		session, err := sessionRepo.GetByID(c.Request.Context(), sessionID)
		if err != nil {
			logger.Logger.Errorf("failed to fetch session: %v", err)
			if errors.Is(err, sql.ErrNoRows) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"message": "invalid session",
				})
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
			return
		}

		if session.RevokedAt != nil ||
			session.UserID != userID ||
			!session.ExpiresAt.After(time.Now()) {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"message": "invalid or expired session",
			})
			return
		}

		user, err := repo.GetById(c.Request.Context(), userID)
		if err != nil {
			logger.Logger.Errorf("failed to fetch user: %v", err)
			if errors.Is(err, apperrors.ErrUserNotFound) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
					"message": "user not found",
				})
				return
			}

			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"message": "internal server error",
			})
			return
		}

		if user.Status != models.UserStatusActive {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "your account is inactive",
			})
			return
		}

		c.Set("user_id", user.ID)
		c.Set("email", user.Email)

		c.Next()
	}
}
