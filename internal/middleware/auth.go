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
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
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
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeUnauthorized,
				"missing authorization header",
			)
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeUnauthorized,
				"invalid authorization header",
			)
			return
		}

		claims, err := jwt.ValidateAccessToken(tokenString)
		if err != nil {
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeUnauthorized,
				"invalid token",
			)
			return
		}

		userID, ok := claims["user_id"].(string)
		if !ok || uuid.Validate(userID) != nil {
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeInvalidToken,
				"invalid user ID",
			)
			return
		}

		sessionID, ok := claims["session_id"].(string)
		if !ok || uuid.Validate(sessionID) != nil {
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeInvalidSession,
				"invalid session ID",
			)
			return
		}

		session, err := sessionRepo.GetByID(c.Request.Context(), sessionID)
		if err != nil {
			logger.WithRequest(c).Errorf("failed to fetch session: %v", err)
			if errors.Is(err, sql.ErrNoRows) {
				response.AbortWithError(
					c,
					http.StatusUnauthorized,
					apperrors.CodeInvalidSession,
					"invalid session",
				)
				return
			}

			response.AbortWithError(
				c,
				http.StatusInternalServerError,
				apperrors.CodeInternalError,
				"internal server error",
			)
			return
		}

		if session.RevokedAt != nil ||
			session.UserID != userID ||
			!session.ExpiresAt.After(time.Now()) {
			response.AbortWithError(
				c,
				http.StatusUnauthorized,
				apperrors.CodeInvalidSession,
				"invalid or expired session",
			)
			return
		}

		user, err := repo.GetById(c.Request.Context(), userID)
		if err != nil {
			logger.WithRequest(c).Errorf("failed to fetch user: %v", err)
			if errors.Is(err, apperrors.ErrUserNotFound) {
				response.AbortWithError(
					c,
					http.StatusUnauthorized,
					apperrors.CodeUnauthorized,
					"user not found",
				)
				return
			}

			response.AbortWithError(
				c,
				http.StatusInternalServerError,
				apperrors.CodeInternalError,
				"internal server error",
			)
			return
		}

		if user.Status != models.UserStatusActive {
			response.AbortWithError(
				c,
				http.StatusForbidden,
				apperrors.CodeAccountInactive,
				"your account is inactive",
			)
			return
		}

		c.Set("user_id", user.ID)
		c.Set("email", user.Email)

		c.Next()
	}
}
