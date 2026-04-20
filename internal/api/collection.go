package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/query"
	"yashanrest/internal/introspection"
)

const (
	defaultLimit = 100
	maxLimit     = 1000
)

type collectionHandler struct {
	db       *sql.DB
	registry *introspection.Registry
}

// registerCollectionRoutes registers GET /api/:table for all known tables.
func registerCollectionRoutes(r *gin.Engine, db *sql.DB, registry *introspection.Registry) {
	h := &collectionHandler{db: db, registry: registry}

	api := r.Group("/api")
	api.GET("/:table", h.handleCollection)
	api.GET("/:table/:id", h.handleSingleRow)
}

func (h *collectionHandler) handleCollection(c *gin.Context) {
	tableName := strings.ToLower(c.Param("table"))

	table, ok := h.registry.Get(tableName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Table or view '%s' not found", tableName),
			"hint":    "Check available tables via /api/docs",
			"code":    "YAS-API001",
		})
		return
	}

	// Parse parameters
	selectCols := parseSelect(c.Query("select"), table)
	limit := parseLimit(c.Query("limit"))
	offset := parseOffset(c.Query("offset"))

	// Parse filters from URL query params
	filters := query.ParseFilters(c.Request.URL.Query(), query.ReservedQueryKeys)
	orderBy := query.ParseOrderBy(c.Query("order"))

	// Build parameterized query
	qb := query.NewQueryBuilder(tableName).
		Select(selectCols).
		Where(filters).
		OrderBy(orderBy).
		Limit(limit).
		Offset(offset)

	query, args, err := qb.Build()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid query parameters",
			"hint":    err.Error(),
			"code":    "YAS-API006",
		})
		return
	}

	// Execute query
	queryCtx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	rows, err := h.db.QueryContext(queryCtx, query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Query execution failed",
			"hint":    err.Error(),
			"code":    "YAS-API002",
		})
		return
	}
	defer rows.Close()

	// Get column types for scanning
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to read column types",
			"hint":    err.Error(),
			"code":    "YAS-API003",
		})
		return
	}

	results := make([]map[string]interface{}, 0)
	for rows.Next() {
		values := make([]interface{}, len(colTypes))
		valuePtrs := make([]interface{}, len(colTypes))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Failed to scan row",
				"hint":    err.Error(),
				"code":    "YAS-API004",
			})
			return
		}

		row := make(map[string]interface{})
		for i, ct := range colTypes {
			val := values[i]
			if b, ok := val.([]byte); ok {
				row[ct.Name()] = string(b)
			} else {
				row[ct.Name()] = val
			}
		}
		results = append(results, row)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Row iteration error",
			"hint":    err.Error(),
			"code":    "YAS-API005",
		})
		return
	}

	// Get total count for pagination
	totalCount := len(results)
	if limit > 0 || offset > 0 {
		countQuery, countArgs, countErr := qb.BuildCount()
		if countErr == nil {
			var count int64
			if err := h.db.QueryRowContext(queryCtx, countQuery, countArgs...).Scan(&count); err == nil {
				totalCount = int(count)
			}
		}
	}

	// Set pagination headers
	endIdx := offset + len(results) - 1
	if len(results) == 0 {
		endIdx = 0
	}
	c.Header("Content-Range", fmt.Sprintf("%d-%d/%d", offset, endIdx, totalCount))

	c.JSON(http.StatusOK, results)
}

// parseSelect validates and returns the columns to select.
func parseSelect(selectParam string, table introspection.TableInfo) []string {
	if selectParam == "" || selectParam == "*" {
		cols := make([]string, 0, len(table.Columns))
		for _, col := range table.Columns {
			cols = append(cols, col.Name)
		}
		return cols
	}

	parts := strings.Split(selectParam, ",")
	valid := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(strings.ToLower(p))
		if _, ok := table.Columns[p]; ok {
			valid = append(valid, p)
		}
	}
	return valid
}

// parseLimit parses the limit parameter with a default.
func parseLimit(param string) int {
	if param == "" {
		return defaultLimit
	}
	n, err := strconv.Atoi(param)
	if err != nil || n <= 0 {
		return defaultLimit
	}
	if n > maxLimit {
		return maxLimit
	}
	return n
}

// parseOffset parses the offset parameter.
func parseOffset(param string) int {
	if param == "" {
		return 0
	}
	n, err := strconv.Atoi(param)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func (h *collectionHandler) handleSingleRow(c *gin.Context) {
	tableName := strings.ToLower(c.Param("table"))
	idValue := c.Param("id")

	table, ok := h.registry.Get(tableName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Table or view '%s' not found", tableName),
			"code":    "YAS-API001",
		})
		return
	}

	// Find primary key column
	var pkCol introspection.ColumnInfo
	pkCount := 0
	for _, col := range table.Columns {
		if col.IsPK {
			pkCol = col
			pkCount++
		}
	}

	if pkCount == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Table '%s' has no primary key", tableName),
			"hint":    "Use filter query instead: GET /api/" + tableName + "?col=eq.value",
			"code":    "YAS-API007",
		})
		return
	}
	if pkCount > 1 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": fmt.Sprintf("Table '%s' has a composite primary key", tableName),
			"hint":    "Use filter query instead: GET /api/" + tableName + "?col1=eq.v1&col2=eq.v2",
			"code":    "YAS-API007",
		})
		return
	}

	// Build query
	querySQL := fmt.Sprintf(`SELECT * FROM "%s" WHERE "%s" = %s`,
		strings.ToUpper(tableName),
		strings.ToUpper(pkCol.Name),
		query.FormatValue(idValue),
	)

	queryCtx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	rows, err := h.db.QueryContext(queryCtx, querySQL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Query execution failed",
			"hint":    err.Error(),
			"code":    "YAS-API002",
		})
		return
	}
	defer rows.Close()

	colTypes, err := rows.ColumnTypes()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to read column types",
			"code":    "YAS-API003",
		})
		return
	}

	if !rows.Next() {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Resource not found",
			"code":    "YAS-API008",
		})
		return
	}

	values := make([]interface{}, len(colTypes))
	ptrs := make([]interface{}, len(colTypes))
	for i := range values {
		ptrs[i] = &values[i]
	}
	if err := rows.Scan(ptrs...); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to scan row",
			"code":    "YAS-API004",
		})
		return
	}

	row := make(map[string]interface{})
	for i, ct := range colTypes {
		val := values[i]
		if b, ok := val.([]byte); ok {
			row[ct.Name()] = string(b)
		} else {
			row[ct.Name()] = val
		}
	}

	c.JSON(http.StatusOK, row)
}
