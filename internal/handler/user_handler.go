package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	user_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/user"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service                  user_service.UserServiceInterface
	login, register, refresh authLimits
}

func NewUserHandler(service user_service.UserServiceInterface) *UserHandler {
	return &UserHandler{
		service:  service,
		login:    newAuthLimits(20, 3*time.Second, 5, 12*time.Second),
		register: newAuthLimits(5, time.Minute, 3, 2*time.Minute),
		refresh:  newAuthLimits(60, time.Second, 5, 12*time.Second),
	}
}

func (h *UserHandler) Login(c *gin.Context) {
	if !h.login.allowIP(c) {
		return
	}
	var req dto.LoginRequest

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}
	if !h.login.allowSubject(c, req.Email) {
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
			logger.WithRequest(c).Error("failed to login")
			respondWithInternalServerError(c)
		}
		return
	}

	sendTokens(c, "login successful", tokens)
}

func (h *UserHandler) Register(c *gin.Context) {
	if !h.register.allowIP(c) {
		return
	}
	var req dto.CreateUserRequest

	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}
	if !h.register.allowSubject(c, req.Email) {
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
			logger.WithRequest(c).Error("failed to register user")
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
	if !h.refresh.allowIP(c) {
		return
	}
	var req dto.RefreshTokenRequest
	browser := c.GetString(browserKey) != ""
	if browser {
		token, ok := browserToken(c)
		if !ok {
			return
		}
		if token == "" {
			response.AbortWithError(c, 401, apperrors.CodeInvalidToken, "invalid or expired refresh token")
			return
		}
		req.RefreshToken = token
	} else if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}
	if !h.refresh.allowSubject(c, req.RefreshToken) {
		return
	}

	tokens, err := h.service.Refresh(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, apperrors.ErrInvalidRefreshToken) {
			if browser {
				setRefreshCookie(c, "", time.Time{})
			}
			response.Error(c, http.StatusUnauthorized,
				apperrors.CodeInvalidToken,
				"invalid or expired refresh token")
			return
		}

		logger.WithRequest(c).Error("failed to refresh token")
		respondWithInternalServerError(c)
		return
	}

	sendTokens(c, "tokens refreshed successfully", tokens)
}

func (h *UserHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	browser := c.GetString(browserKey) != ""
	if browser {
		token, ok := browserToken(c)
		if !ok {
			return
		}
		req.RefreshToken = token
	} else if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if req.RefreshToken != "" {
		if err := h.service.Logout(c.Request.Context(), req); err != nil {
			logger.WithRequest(c).Error("failed to logout")
			respondWithInternalServerError(c)
			return
		}

	}
	if browser {
		setRefreshCookie(c, "", time.Time{})
	}
	response.Success(c, http.StatusOK, "logged out successfully", nil, nil)
}
