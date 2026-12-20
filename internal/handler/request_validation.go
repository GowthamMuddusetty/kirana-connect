package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"unicode"

	"github.com/GowthamMuddusetty/kirana-connect/internal/apperrors"
	"github.com/GowthamMuddusetty/kirana-connect/internal/response"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func respondWithInternalServerError(c *gin.Context) {
	response.Error(
		c,
		http.StatusInternalServerError,
		apperrors.CodeInternalError,
		"internal server error",
	)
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
			case "maxbytes":
				messages = append(messages, field+" must not exceed 72 bytes")
			default:
				messages = append(messages, field+" is invalid")
			}
		}
		message = strings.Join(messages, ", ")
	}

	response.Error(
		c,
		http.StatusBadRequest,
		apperrors.CodeInvalidRequest,
		message,
	)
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

func bindAndValidateJSON(c *gin.Context, req any) error {
	decoder := json.NewDecoder(c.Request.Body)

	var raw json.RawMessage
	if err := decoder.Decode(&raw); err != nil {
		return err
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		if err != nil {
			return err
		}
		return errors.New("multiple JSON values are not allowed")
	}

	if err := validateJSONFields(raw, req); err != nil {
		return err
	}

	strictDecoder := json.NewDecoder(bytes.NewReader(raw))
	strictDecoder.DisallowUnknownFields()

	if err := strictDecoder.Decode(req); err != nil {
		return err
	}

	if normalizer, ok := req.(interface{ Normalize() }); ok {
		normalizer.Normalize()
	}

	return binding.Validator.ValidateStruct(req)
}

func validateJSONFields(raw json.RawMessage, req any) error {
	var fields map[string]json.RawMessage

	if err := json.Unmarshal(raw, &fields); err != nil {
		return err
	}

	if fields == nil {
		return errors.New("request body must be a JSON object")
	}

	reqType := reflect.TypeOf(req)
	if reqType == nil || reqType.Kind() != reflect.Ptr ||
		reqType.Elem().Kind() != reflect.Struct {
		return errors.New("invalid request type")
	}

	reqType = reqType.Elem()
	allowedFields := make(map[string]bool)

	for i := 0; i < reqType.NumField(); i++ {
		field := reqType.Field(i)
		name := strings.Split(field.Tag.Get("json"), ",")[0]

		if field.PkgPath == "" && name != "" && name != "-" {
			allowedFields[name] = true
		}
	}

	for name, value := range fields {
		if !allowedFields[name] {
			return errors.New("unknown JSON field")
		}

		if bytes.Equal(bytes.TrimSpace(value), []byte("null")) {
			return errors.New("null values are not allowed")
		}
	}

	return nil
}
