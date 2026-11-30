package handler

import (
	"errors"
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	user_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service user_service.UserServiceInterface
}

func NewUserHandler(service user_service.UserServiceInterface) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) Login(c *gin.Context) {
	var req dto.LoginRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	resp := h.service.Login(c.Request.Context(), req)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) Register(c *gin.Context) {
	var req dto.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if err := h.service.Register(c.Request.Context(), req); err != nil {
		logger.Logger.Errorf("failed to register user: %v", err)
		respondWithInternalServerError(c)
		return
	}

	c.JSON(http.StatusCreated, utils.HTTPResponse{
		Msg:    "user registered successfully",
		Status: http.StatusCreated,
	})
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	resp := h.service.GetAllUsers(c.Request.Context())
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	resp := h.service.GetUserById(c.Request.Context(), userIDStr)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if req == (dto.UpdateUserRequest{}) {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "empty update payload", Status: http.StatusBadRequest})
		return
	}

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.UpdateUser(userIDStr, req, tx)
	if err := infra.HandleTransaction(resp.Status, http.StatusOK, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr, ok := userID.(string)
	if !ok || userIDStr == "" {
		c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
			Status: http.StatusUnauthorized,
			Msg:    "unauthorized",
		})
		return
	}

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.DeleteUser(userIDStr, tx)
	if err := infra.HandleTransaction(resp.Status, http.StatusOK, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	tokens, err := h.service.Refresh(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidRefreshToken) {
			c.JSON(http.StatusUnauthorized, utils.HTTPResponse{
				Status: http.StatusUnauthorized,
				Msg:    "invalid or expired refresh token",
			})
			return
		}

		logger.Logger.Errorf("failed to refresh token: %v", err)
		respondWithInternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, utils.HTTPResponse{
		Status: http.StatusOK,
		Msg:    "tokens refreshed successfully",
		Data:   tokens,
	})
}

func (h *UserHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if err := h.service.Logout(c.Request.Context(), req); err != nil {
		logger.Logger.Errorf("failed to logout: %v", err)
		respondWithInternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, utils.HTTPResponse{
		Status: http.StatusOK,
		Msg:    "logged out successfully",
	})
}
