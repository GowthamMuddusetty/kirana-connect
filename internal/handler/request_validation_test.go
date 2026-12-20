package handler

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/internal/dto"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestRespondWithBindingErrorForMalformedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)

	respondWithBindingError(ctx, errors.New("unexpected EOF"))

	assert.Equal(t, http.StatusBadRequest, recorder.Code)
	assert.Contains(t, recorder.Body.String(), `"invalid request body"`)
}

func TestBindAndValidateJSONTrailingData(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"Multiple JSON objects", `{} {}`},
		{"Malformed trailing JSON", `{} {`},
		{"Trailing text", `{} invalid`},
		{"Trailing null", `{} null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(
				http.MethodPost, "/", strings.NewReader(tt.body),
			)

			var req struct{}
			err := bindAndValidateJSON(ctx, &req)

			assert.Error(t, err)
		})
	}
}

func TestStrictJSONFields(t *testing.T) {
	tests := []string{
		`{"ITEM_NAME":"Milk"}`,
		`{"quantity":null,"price":6000}`,
	}

	for _, body := range tests {
		t.Run(body, func(t *testing.T) {
			c, _ := gin.CreateTestContext(httptest.NewRecorder())
			c.Request = httptest.NewRequest(
				http.MethodPatch, "/groceries/123",
				strings.NewReader(body),
			)

			var req dto.UpdateGroceryRequest
			assert.Error(t, bindAndValidateJSON(c, &req))
		})
	}
}
