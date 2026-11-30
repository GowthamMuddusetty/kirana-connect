package handler

import (
	"errors"
	"net/http"
	"strings"
	"unicode"

	"github.com/GowthamMuddusetty/kirana-connect/pkg/logger"
	"github.com/GowthamMuddusetty/kirana-connect/pkg/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func respondWithTransactionError(c *gin.Context, err error) {
	logger.Logger.Errorf("failed to begin transaction: %v", err)
	respondWithInternalServerError(c)
}

func respondWithTransactionCompletionError(c *gin.Context, err error) {
	logger.Logger.Errorf("failed to complete transaction: %v", err)
	respondWithInternalServerError(c)
}

func respondWithInternalServerError(c *gin.Context) {
	c.JSON(http.StatusInternalServerError, utils.HTTPResponse{
		Msg:    "internal server error",
		Status: http.StatusInternalServerError,
	})
}

func respondWithBindingError(c *gin.Context, err error) {
	message := "invalid request body"
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		messages := make([]string, 0, len(validationErrors))
		for _, validationErr := range validationErrors {
			field := toJSONFieldName(validationErr.Field())
			switch validationErr.Tag() {
			case "required":
				messages = append(messages, field+" is required")
			case "notblank":
				messages = append(messages, field+" must not be blank")
			case "email":
				messages = append(messages, field+" must be a valid email address")
			case "min":
				messages = append(messages, field+" must be at least "+validationErr.Param()+" characters")
			case "max":
				messages = append(messages, field+" must be at most "+validationErr.Param()+" characters")
			case "gt":
				messages = append(messages, field+" must be greater than "+validationErr.Param())
			case "gte":
				messages = append(messages, field+" must be at least "+validationErr.Param())
			case "lte":
				messages = append(messages, field+" must be at most "+validationErr.Param())
			default:
				messages = append(messages, field+" is invalid")
			}
		}
		message = strings.Join(messages, ", ")
	}

	c.JSON(http.StatusBadRequest, utils.HTTPResponse{
		Msg:    message,
		Status: http.StatusBadRequest,
	})
}

func toJSONFieldName(field string) string {
	var name strings.Builder
	for i, char := range field {
		if unicode.IsUpper(char) {
			if i > 0 {
				name.WriteByte('_')
			}
			char = unicode.ToLower(char)
		}
		name.WriteRune(char)
	}
	return name.String()
}
