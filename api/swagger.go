// Package api contains the REST API specification.
package api

import _ "embed"

// OpenAPISpec is the canonical OpenAPI document served by Swagger UI.
//
//go:embed swagger.yaml
var OpenAPISpec []byte
