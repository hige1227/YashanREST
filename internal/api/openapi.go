package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/introspection"
)

const queryTimeout = probeTimeout

// OpenAPISpec represents an OpenAPI 3.0 specification.
type OpenAPISpec struct {
	OpenAPI    string                            `json:"openapi"`
	Info       OpenAPIInfo                       `json:"info"`
	Paths      map[string]map[string]interface{} `json:"paths"`
	Components map[string]interface{}             `json:"components,omitempty"`
}

// OpenAPIInfo contains API metadata.
type OpenAPIInfo struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

// GenerateOpenAPISpec creates an OpenAPI 3.0 spec from the schema registry.
func GenerateOpenAPISpec(registry *introspection.Registry, version string) OpenAPISpec {
	spec := OpenAPISpec{
		OpenAPI: "3.0.3",
		Info: OpenAPIInfo{
			Title:   "YashanRest API",
			Version: version,
		},
		Paths:      make(map[string]map[string]interface{}),
		Components: make(map[string]interface{}),
	}

	tables := registry.AllTables()
	schemas := make(map[string]interface{})

	for name, table := range tables {
		// Build schema for this table
		props := make(map[string]interface{})
		required := make([]string, 0)

		for _, col := range table.Columns {
			prop := map[string]interface{}{
				"type":     col.JSONType,
				"x-db-type": col.DataType,
			}
			if !col.Nullable {
				required = append(required, col.Name)
			}
			props[col.Name] = prop
		}

		schemas[name] = map[string]interface{}{
			"type":       "object",
			"properties": props,
			"required":   required,
			"x-db-type":  table.Type,
		}

		// Build path with GET (and write ops for tables)
		path := "/api/" + name
		pathObj := map[string]interface{}{
			"get": map[string]interface{}{
				"summary":     "List " + name,
				"operationId": "list_" + name,
				"tags":        []string{name},
				"parameters": []interface{}{
					map[string]interface{}{
						"name":        "select",
						"in":          "query",
						"description": "Comma-separated list of columns to return",
						"schema":      map[string]interface{}{"type": "string"},
					},
					map[string]interface{}{
						"name":        "limit",
						"in":          "query",
						"description": "Maximum number of rows to return",
						"schema":      map[string]interface{}{"type": "integer", "default": 100},
					},
					map[string]interface{}{
						"name":        "offset",
						"in":          "query",
						"description": "Number of rows to skip",
						"schema":      map[string]interface{}{"type": "integer", "default": 0},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{
						"description": "Array of " + name + " records",
						"content": map[string]interface{}{
							"application/json": map[string]interface{}{
								"schema": map[string]interface{}{
									"type":  "array",
									"items": map[string]interface{}{"$ref": "#/components/schemas/" + name},
								},
							},
						},
					},
					"404": map[string]interface{}{
						"description": "Table not found",
					},
				},
			},
		}

		// Add write operations for tables only (not views)
		if table.Type == "table" {
			pathObj["post"] = map[string]interface{}{
				"summary":     "Create " + name,
				"operationId": "create_" + name,
				"tags":        []string{name},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{"$ref": "#/components/schemas/" + name},
						},
					},
				},
				"responses": map[string]interface{}{
					"201": map[string]interface{}{"description": "Created"},
					"400": map[string]interface{}{"description": "Invalid input"},
					"409": map[string]interface{}{"description": "Unique constraint violation"},
				},
			}
			pathObj["patch"] = map[string]interface{}{
				"summary":     "Update " + name,
				"operationId": "update_" + name,
				"tags":        []string{name},
				"requestBody": map[string]interface{}{
					"required": true,
					"content": map[string]interface{}{
						"application/json": map[string]interface{}{
							"schema": map[string]interface{}{"$ref": "#/components/schemas/" + name},
						},
					},
				},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Updated"},
					"400": map[string]interface{}{"description": "No filter or invalid input"},
				},
			}
			pathObj["delete"] = map[string]interface{}{
				"summary":     "Delete " + name,
				"operationId": "delete_" + name,
				"tags":        []string{name},
				"responses": map[string]interface{}{
					"200": map[string]interface{}{"description": "Deleted"},
					"400": map[string]interface{}{"description": "No filter provided"},
				},
			}
		}

		spec.Paths[path] = pathObj
	}

	spec.Components = map[string]interface{}{
		"schemas": schemas,
	}

	return spec
}

// registerOpenAPIRoute registers the /api/docs endpoint.
func registerOpenAPIRoute(r *gin.Engine, registry *introspection.Registry, version string) {
	r.GET("/api/docs", func(c *gin.Context) {
		spec := GenerateOpenAPISpec(registry, version)
		c.JSON(http.StatusOK, spec)
	})
}
