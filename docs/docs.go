package docs

import (
	"embed"
	"net/http"
)

//go:embed index.html openapi.yaml
var fsys embed.FS

// Handler serves Swagger UI at /api-docs and the OpenAPI spec at /api-docs/openapi.yaml.
func Handler() http.Handler {
	return http.FileServer(http.FS(fsys))
}

