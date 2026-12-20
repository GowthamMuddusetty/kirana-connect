package handler

import (
	"errors"
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	grocery_service "github.com/GowthamMuddusetty/kirana-connect/internal/service/grocery_list"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type GroceryHandler struct {
	service grocery_service.GroceryServiceInterface
}

func NewGroceryHandler(service grocery_service.GroceryServiceInterface) *GroceryHandler {
	return &GroceryHandler{service: service}
}

func (h *GroceryHandler) CreateGroceryItem(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	var req dto.CreateGroceryRequest
	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if err := h.service.CreateGroceryItem(c.Request.Context(), req, userID); err != nil {
		logger.WithRequest(c).Errorf("failed to create grocery item: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusCreated, "grocery item created successfully", nil, nil)
}

func (h *GroceryHandler) ListGroceryItems(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	items, err := h.service.ListGroceryItems(c.Request.Context(), userID)
	if err != nil {
		logger.WithRequest(c).Errorf("failed to get grocery list: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK,
		"grocery items list fetched successfully", items,
		&response.Meta{
			TotalCount: int64(len(items)),
		})
}

func (h *GroceryHandler) GetGroceryItemByID(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	parsedID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest,
			apperrors.CodeInvalidRequest, "invalid grocery ID")
		return
	}
	id := parsedID.String()

	item, err := h.service.GetGroceryItemByID(
		c.Request.Context(), id, userID,
	)
	if err != nil {
		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			response.Error(c, http.StatusNotFound,
				apperrors.CodeGroceryNotFound, "grocery item not found")
			return
		}

		logger.WithRequest(c).Errorf("failed to get grocery item: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK, "grocery item fetched successfully", item, nil)
}

func (h *GroceryHandler) UpdateGroceryItem(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	var req dto.UpdateGroceryRequest
	if err := bindAndValidateJSON(c, &req); err != nil {
		respondWithBindingError(c, err)
		return
	}

	if req == (dto.UpdateGroceryRequest{}) {
		response.Error(c, http.StatusBadRequest,
			apperrors.CodeInvalidRequest, "empty update payload")
		return
	}

	parsedID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest,
			apperrors.CodeInvalidRequest, "invalid grocery ID")
		return
	}
	id := parsedID.String()

	if err := h.service.UpdateGroceryItem(
		c.Request.Context(), id, userID, req,
	); err != nil {
		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			response.Error(c, http.StatusNotFound,
				apperrors.CodeGroceryNotFound, "grocery item not found")
			return
		}

		logger.WithRequest(c).Errorf("failed to update grocery: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK,
		"grocery updated successfully", nil, nil)
}

func (h *GroceryHandler) RemoveGroceryItem(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		response.Error(c, http.StatusUnauthorized,
			apperrors.CodeUnauthorized, "unauthorized")
		return
	}

	parsedID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest,
			apperrors.CodeInvalidRequest, "invalid grocery ID")
		return
	}
	id := parsedID.String()

	if err := h.service.RemoveGroceryItem(
		c.Request.Context(), id, userID,
	); err != nil {
		if errors.Is(err, apperrors.ErrGroceryItemNotFound) {
			response.Error(c, http.StatusNotFound,
				apperrors.CodeGroceryNotFound, "grocery item not found")
			return
		}

		logger.WithRequest(c).Errorf("failed to remove grocery: %v", err)
		respondWithInternalServerError(c)
		return
	}

	response.Success(c, http.StatusOK,
		"grocery removed successfully", nil, nil)
}
