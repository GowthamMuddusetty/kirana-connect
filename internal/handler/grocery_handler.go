package handler

import (
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/infra"
	grocery_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/grocery_list"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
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
		respondWithBindingError(c, err)
		return
	}

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.AddGrocery(req, userIDStr, tx)
	if err := infra.HandleTransaction(resp.Status, http.StatusCreated, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}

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

	resp := h.service.GetGroceryList(c.Request.Context(), userIDStr)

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

	resp := h.service.GetGroceryById(c.Request.Context(), id, userIDStr)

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
		respondWithBindingError(c, err)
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

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.UpdateGrocery(id, userIDStr, req, tx)

	if err := infra.HandleTransaction(resp.Status, http.StatusOK, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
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

	tx, err := infra.BeginTransaction(c)
	if err != nil {
		respondWithTransactionError(c, err)
		return
	}
	defer infra.Recover(c, tx)

	resp := h.service.DeleteGrocery(id, userIDStr, tx)

	if err := infra.HandleTransaction(resp.Status, http.StatusOK, tx); err != nil {
		respondWithTransactionCompletionError(c, err)
		return
	}
	c.JSON(resp.Status, resp)
}
