package handler

import (
	"net/http"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	user_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/user"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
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

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.Login(req, tx)

	if err := infra.HandleTransaction(resp.Status, http.StatusOK, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.CreateUser(req, tx)
	if err := infra.HandleTransaction(resp.Status, http.StatusCreated, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
	c.JSON(resp.Status, resp)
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
