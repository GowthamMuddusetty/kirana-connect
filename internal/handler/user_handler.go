package handler

import (
	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	user_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/user"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
	service user_service.UserServiceInterface
}

func NewUserHandler(service user_service.UserServiceInterface) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	logger.Logger.Info("Request: CreateUser")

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
	logger.Logger.Info("Request: GetAllUsers")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetAllUsers(tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) GetUserByID(c *gin.Context) {
	logger.Logger.Info("Request: GetUserByID")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid user ID", Status: 400})
		return
	}

	resp := h.service.GetUserById(id, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) UpdateUser(c *gin.Context) {
	logger.Logger.Info("Request: UpdateUser")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid user ID", Status: 400})
		return
	}

	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	if req == (dto.UpdateUserRequest{}) {
		c.JSON(400, utils.HTTPResponse{Msg: "empty update payload", Status: 400})
		return
	}

	resp := h.service.UpdateUser(id, req, tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *UserHandler) DeleteUser(c *gin.Context) {
	logger.Logger.Info("Request: DeleteUser")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid user ID", Status: 400})
		return
	}

	resp := h.service.DeleteUser(id, tx)
	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}
