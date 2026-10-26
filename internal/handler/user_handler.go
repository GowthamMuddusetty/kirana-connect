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
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{
			Status: http.StatusBadRequest,
			Msg:    err.Error(),
		})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.Login(req, tx)

	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: err.Error(), Status: http.StatusBadRequest})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.CreateUser(req, tx)
	infra.HandleTransaction(resp.Status, http.StatusCreated, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetAllUsers(tx)
	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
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

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetUserById(userIDStr, tx)
	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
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
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: err.Error(), Status: http.StatusBadRequest})
		return
	}

	if req == (dto.UpdateUserRequest{}) {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "empty update payload", Status: http.StatusBadRequest})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.UpdateUser(userIDStr, req, tx)
	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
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

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.DeleteUser(userIDStr, tx)
	infra.HandleTransaction(resp.Status, http.StatusNoContent, tx)
	c.JSON(resp.Status, resp)
}
