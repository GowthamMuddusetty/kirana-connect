package handler

import (
	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/logger"
	"github.com/GowthamMuddusetty/grocery_shop/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GroceryHandler struct {
	service grocery_service.GroceryServiceInterface
}

func NewGroceryHandler(service grocery_service.GroceryServiceInterface) *GroceryHandler {
	return &GroceryHandler{service: service}
}

func (h *GroceryHandler) AddGrocery(c *gin.Context) {
	logger.Logger.Info("Request: AddGrocery")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	userID := c.Query("user_id")
	if _, err := uuid.Parse(userID); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "missing or invalid user_id query parameter", Status: 400})
		return
	}

	var req dto.CreateGroceryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	resp := h.service.AddGrocery(req, userID, tx)
	infra.HandleTransaction(resp.Status, 201, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryList(c *gin.Context) {
	logger.Logger.Info("Request: GetGroceryList")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetGroceryList(tx)
	infra.HandleTransaction(resp.Status, 200, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryByID(c *gin.Context) {
	logger.Logger.Info("Request: GetGroceryByID")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid grocery ID", Status: 400})
		return
	}

	resp := h.service.GetGroceryById(id, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) UpdateGrocery(c *gin.Context) {
	logger.Logger.Info("Request: UpdateGrocery")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	var req dto.UpdateGroceryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	if req == (dto.UpdateGroceryRequest{}) {
		c.JSON(400, utils.HTTPResponse{Msg: "empty update payload", Status: 400})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid grocery ID", Status: 400})
		return
	}

	resp := h.service.UpdateGrocery(id, req, tx)

	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) DeleteGrocery(c *gin.Context) {
	logger.Logger.Info("Request: DeleteGrocery")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid grocery ID", Status: 400})
		return
	}

	resp := h.service.DeleteGrocery(id, tx)

	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}
