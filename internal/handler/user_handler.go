package handler

import (
	"errors"
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	user_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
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

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	tokens, err := h.service.Login(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.ErrInvalidCredentials):
			response.Error(c, http.StatusUnauthorized,
				apperrors.CodeInvalidCredentials, "invalid email or password")

		case errors.Is(err, apperrors.ErrAccountInactive):
			response.Error(c, http.StatusForbidden,
				apperrors.CodeAccountInactive, "your account is inactive")

		default:
			logger.WithRequest(c).Errorf("failed to login: %v", err)
			respondWithInternalServerError(c)
		}
		return
	}

	response.Success(c, http.StatusOK, "login successful", tokens, nil)
}

func (h *UserHandler) Register(c *gin.Context) {
	var req dto.CreateUserRequest

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if err := h.service.Register(c.Request.Context(), req); err != nil {
		switch {
		case errors.Is(err, apperrors.ErrEmailAlreadyExists):
			response.Error(c, http.StatusConflict,
				apperrors.CodeConflict, "email already exists")

		case errors.Is(err, apperrors.ErrPhoneAlreadyExists):
			response.Error(c, http.StatusConflict,
				apperrors.CodeConflict, "phone number already exists")

		default:
			logger.WithRequest(c).Errorf("failed to register user: %v", err)
			respondWithInternalServerError(c)
		}

		return
	}

	response.Success(c, http.StatusCreated,
		"user registered successfully", nil, nil)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	users, err := h.service.GetAllUsers(c.Request.Context())
	if err != nil {
		logger.WithRequest(c).Errorf("failed to get users: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK,
		"users fetched successfully", users,
		&response.Meta{
			TotalCount: int64(len(users)),
		})
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	user, err := h.service.GetUserById(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, apperrors.ErrUserNotFound) {
			response.Error(c, http.StatusNotFound,
				apperrors.CodeUserNotFound, "user not found")
			return
		}

		logger.WithRequest(c).Errorf("failed to get user: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK, "user profile fetched successfully", user, nil)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	var req dto.UpdateUserRequest
	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if req == (dto.UpdateUserRequest{}) {
		response.Error(c, http.StatusBadRequest, apperrors.CodeInvalidRequest, "empty update payload")
		return
	}

	if err := h.service.UpdateUser(c.Request.Context(), userID, req); err != nil {
		switch {
		case errors.Is(err, apperrors.ErrEmailAlreadyExists):
			response.Error(c, http.StatusConflict,
				apperrors.CodeConflict, "email already exists")

		case errors.Is(err, apperrors.ErrPhoneAlreadyExists):
			response.Error(c, http.StatusConflict,
				apperrors.CodeConflict, "phone number already exists")

		case errors.Is(err, apperrors.ErrUserNotFound):
			response.Error(c, http.StatusNotFound,
				apperrors.CodeUserNotFound, "user not found")

		default:
			logger.WithRequest(c).Errorf("failed to update user: %v", err)
			respondWithInternalServerError(c)
		}

		return
	}

	response.Success(c, http.StatusOK, "user updated successfully", nil, nil)
}

func (h *UserHandler) Refresh(c *gin.Context) {
	var req dto.RefreshTokenRequest

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	tokens, err := h.service.Refresh(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidRefreshToken) {
			response.Error(c, http.StatusUnauthorized,
				apperrors.CodeInvalidToken,
				"invalid or expired refresh token")
			return
		}

		logger.WithRequest(c).Errorf("failed to refresh token: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK, "tokens refreshed successfully", tokens, nil)
}

func (h *UserHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if err := h.service.Logout(c.Request.Context(), req); err != nil {
		logger.WithRequest(c).Errorf("failed to logout: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK, "logged out successfully", nil, nil)
}
