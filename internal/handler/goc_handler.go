package handler

import (
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/grocery_list"
	"github.com/GowthamMuddusetty/grocery_shop/internal/types"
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
	logger.Logger.Println("Request: AddGrocery")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	var item types.GroceryItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	resp := h.service.AddGrocery(item, tx)
	infra.HandleTransaction(resp.Status, 201, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryList(c *gin.Context) {
	logger.Logger.Println("Request: GetGroceryList")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetGroceryList(tx)
	infra.HandleTransaction(resp.Status, 200, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryByID(c *gin.Context) {
	logger.Logger.Println("Request: GetGroceryByID")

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
	logger.Logger.Println("Request: UpdateGrocery")

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: err.Error(), Status: 400})
		return
	}

	if len(payload) == 0 {
		c.JSON(400, utils.HTTPResponse{Msg: "empty update payload", Status: 400})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(400, utils.HTTPResponse{Msg: "invalid grocery ID", Status: 400})
		return
	}

	resp := h.service.UpdateGrocery(id, payload, tx)

	infra.HandleTransaction(resp.Status, 200, tx)
	c.JSON(resp.Status, resp)
}
