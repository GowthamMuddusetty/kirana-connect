// Package swaggerui serves the optional API documentation.
package swaggerui

import (
	"net/http"

	"github.com/GowthamMuddusetty/kirana-connect/api"
	"github.com/gin-gonic/gin"
)

// Register exposes the documentation only when explicitly enabled.
func Register(router *gin.Engine, enabled bool) {
	if !enabled {
		return
	}
	router.GET("/swagger/openapi.yaml", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/yaml; charset=utf-8", api.OpenAPISpec)
	})
	router.GET("/swagger/index.html", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(indexHTML))
	})
}

const indexHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>KiranaConnect API documentation</title>
  <link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@5.17.14/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      SwaggerUIBundle({url: "./openapi.yaml", dom_id: "#swagger-ui", presets: [SwaggerUIBundle.presets.apis], validatorUrl: null});
    };
  </script>
</body>
</html>`
