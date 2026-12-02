package swaggerui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/GowthamMuddusetty/kirana-connect/api"
	"github.com/GowthamMuddusetty/kirana-connect/internal/handler"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func TestDocumentationRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, enabled := range []bool{false, true} {
		router := gin.New()
		Register(router, enabled)
		for _, path := range []string{"/swagger/index.html", "/swagger/openapi.yaml"} {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if !enabled {
				require.Equal(t, http.StatusNotFound, recorder.Code)
				continue
			}
			require.Equal(t, http.StatusOK, recorder.Code)
			if strings.HasSuffix(path, ".yaml") {
				require.Equal(t, string(api.OpenAPISpec), recorder.Body.String())
			} else {
				require.Contains(t, recorder.Body.String(), "./openapi.yaml")
				require.Contains(t, recorder.Body.String(), "SwaggerUIBundle")
			}
		}
	}
}

func TestDocumentedOperationsMatchRegisteredRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handler.SetupRoutes(router, handler.NewGroceryHandler(nil), handler.NewUserHandler(nil), nil, nil)
	var spec struct {
		OpenAPI string                    `yaml:"openapi"`
		Paths   map[string]map[string]any `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(api.OpenAPISpec, &spec))
	require.Equal(t, "3.0.3", spec.OpenAPI)
	documented := make(map[string]bool)
	for path, methods := range spec.Paths {
		for method := range methods {
			switch method {
			case "get", "post", "patch", "put", "delete":
				documented[strings.ToUpper(method)+" "+path] = true
			}
		}
	}
	registered := make(map[string]bool)
	for _, route := range router.Routes() {
		path := strings.ReplaceAll(route.Path, ":id", "{id}")
		registered[route.Method+" "+path] = true
	}
	require.Equal(t, registered, documented)
}
