package handler

import (
	"net/http"

	"github.com/GowthamMuddusetty/grocery_shop/internal/dto"
	"github.com/GowthamMuddusetty/grocery_shop/internal/infra"
	grocery_service "github.com/GowthamMuddusetty/grocery_shop/internal/service/grocery_list"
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
	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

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

	var req dto.CreateGroceryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: err.Error(), Status: http.StatusBadRequest})
		return
	}

	resp := h.service.AddGrocery(req, userIDStr, tx)
	infra.HandleTransaction(resp.Status, http.StatusCreated, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryList(c *gin.Context) {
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

	resp := h.service.GetGroceryList(userIDStr, tx)
	infra.HandleTransaction(resp.Status, http.StatusOK, tx)

	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) GetGroceryByID(c *gin.Context) {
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

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "invalid grocery ID", Status: http.StatusBadRequest})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.GetGroceryById(id, userIDStr, tx)

	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) UpdateGrocery(c *gin.Context) {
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

	var req dto.UpdateGroceryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: err.Error(), Status: http.StatusBadRequest})
		return
	}

	if req == (dto.UpdateGroceryRequest{}) {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "empty update payload", Status: http.StatusBadRequest})
		return
	}

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "invalid grocery ID", Status: http.StatusBadRequest})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.UpdateGrocery(id, userIDStr, req, tx)

	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
	c.JSON(resp.Status, resp)
}

func (h *GroceryHandler) DeleteGrocery(c *gin.Context) {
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

	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		c.JSON(http.StatusBadRequest, utils.HTTPResponse{Msg: "invalid grocery ID", Status: http.StatusBadRequest})
		return
	}

	tx := infra.BeginTransaction(c)
	defer infra.Recover(c, tx)

	resp := h.service.DeleteGrocery(id, userIDStr, tx)

	infra.HandleTransaction(resp.Status, http.StatusOK, tx)
	c.JSON(resp.Status, resp)
}
