package handler

import (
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
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{
			Status: 400,
			Msg:    err.Error(),
		})
		return
	}

	resp := h.service.Login(req, tx)

	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	resp := h.service.CreateUser(req, tx)
	infra.HandleTransaction(resp.Status, 201, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) GetAllUsers(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetAllUsers(tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, utils.HTTPResponse{
			Status: 401,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr := userID.(string)

	resp := h.service.GetUserById(userIDStr, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, utils.HTTPResponse{
			Status: 401,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr := userID.(string)

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	if req == (dto.UpdateUserRequest{}) {
		c.JSON(400, utils.HTTPResponse{Msg: "empty update payload", Status: 400})
		return
	}

	resp := h.service.UpdateUser(userIDStr, req, tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(401, utils.HTTPResponse{
			Status: 401,
			Msg:    "unauthorized",
		})
		return
	}

	userIDStr := userID.(string)

	resp := h.service.DeleteUser(userIDStr, tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}
