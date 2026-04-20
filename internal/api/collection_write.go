package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/introspection"
	"yashanrest/internal/query"
)

// registerWriteRoutes registers POST/PATCH/DELETE on /api/:table.
func registerWriteRoutes(r *gin.Engine, db *sql.DB, registry *introspection.Registry) {
	h := &writeHandler{db: db, registry: registry}

	api := r.Group("/api")
	api.POST("/:table", h.handleCreate)
	api.PATCH("/:table", h.handleUpdate)
	api.DELETE("/:table", h.handleDelete)
}

type writeHandler struct {
	db       *sql.DB
	registry *introspection.Registry
}

// handleCreate handles POST /api/{table}
func (h *writeHandler) handleCreate(c *gin.Context) {
	tableName := strings.ToLower(c.Param("table"))

	table, ok := h.registry.Get(tableName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Table '%s' not found", tableName),
			"code":    "YAS-API001",
		})
		return
	}

	if table.Type == "view" {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"message": "Cannot insert into a view",
			"code":    "YAS-WRITE003",
		})
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil || len(body) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Request body must be a non-empty JSON object",
			"code":    "YAS-WRITE006",
		})
		return
	}

	// Validate columns and collect values
	columns, values := validateAndExtract(body, table)
	if len(columns) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "No valid columns found in request body",
			"code":    "YAS-WRITE005",
		})
		return
	}

	// Build INSERT
	wb := query.NewWriteBuilder(tableName).SetColumns(columns, values)
	insertSQL, err := wb.BuildInsert()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
			"code":    "YAS-WRITE005",
		})
		return
	}

	// Execute
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	_, err = h.db.ExecContext(ctx, insertSQL)
	if err != nil {
		handleWriteError(c, err)
		return
	}

	// Try to read back the inserted row using the PK
	result := h.readBackRow(ctx, tableName, table, body)
	if result != nil {
		c.JSON(http.StatusCreated, result)
	} else {
		c.JSON(http.StatusCreated, body)
	}
}

// handleUpdate handles PATCH /api/{table}?id=eq.1
func (h *writeHandler) handleUpdate(c *gin.Context) {
	tableName := strings.ToLower(c.Param("table"))

	table, ok := h.registry.Get(tableName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Table '%s' not found", tableName),
			"code":    "YAS-API001",
		})
		return
	}

	if table.Type == "view" {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"message": "Cannot update a view",
			"code":    "YAS-WRITE003",
		})
		return
	}

	// Parse filters from query params
	filters := query.ParseFilters(c.Request.URL.Query(), query.ReservedQueryKeys)
	if len(filters) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "PATCH requires at least one filter condition (e.g. ?id=eq.1)",
			"code":    "YAS-WRITE004",
		})
		return
	}

	var body map[string]interface{}
	if err := c.ShouldBindJSON(&body); err != nil || len(body) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Request body must be a non-empty JSON object",
			"code":    "YAS-WRITE006",
		})
		return
	}

	columns, values := validateAndExtract(body, table)
	if len(columns) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "No valid columns found in request body",
			"code":    "YAS-WRITE005",
		})
		return
	}

	wb := query.NewWriteBuilder(tableName).SetColumns(columns, values)
	updateSQL, err := wb.BuildUpdate(filters)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
			"code":    "YAS-WRITE005",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	_, err = h.db.ExecContext(ctx, updateSQL)
	if err != nil {
		handleWriteError(c, err)
		return
	}

	// Read back using filters
	result := h.readBackByFilters(ctx, tableName, filters)
	if result != nil {
		c.JSON(http.StatusOK, result)
	} else {
		c.JSON(http.StatusOK, body)
	}
}

// handleDelete handles DELETE /api/{table}?id=eq.1
func (h *writeHandler) handleDelete(c *gin.Context) {
	tableName := strings.ToLower(c.Param("table"))

	table, ok := h.registry.Get(tableName)
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{
			"message": fmt.Sprintf("Table '%s' not found", tableName),
			"code":    "YAS-API001",
		})
		return
	}

	if table.Type == "view" {
		c.JSON(http.StatusMethodNotAllowed, gin.H{
			"message": "Cannot delete from a view",
			"code":    "YAS-WRITE003",
		})
		return
	}

	filters := query.ParseFilters(c.Request.URL.Query(), query.ReservedQueryKeys)
	if len(filters) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "DELETE requires at least one filter condition (e.g. ?id=eq.1)",
			"code":    "YAS-WRITE004",
		})
		return
	}

	deleteSQL, err := query.BuildDelete(tableName, filters)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": err.Error(),
			"code":    "YAS-WRITE005",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	_, err = h.db.ExecContext(ctx, deleteSQL)
	if err != nil {
		handleWriteError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

// validateAndExtract validates column names and extracts values from the request body.
func validateAndExtract(body map[string]interface{}, table introspection.TableInfo) ([]string, []interface{}) {
	var columns []string
	var values []interface{}

	for key, val := range body {
		colName := strings.ToLower(key)
		if _, ok := table.Columns[colName]; ok {
			columns = append(columns, colName)
			values = append(values, val)
		}
	}
	return columns, values
}

// readBackRow tries to SELECT back the inserted row by PK.
func (h *writeHandler) readBackRow(ctx context.Context, tableName string, table introspection.TableInfo, body map[string]interface{}) []map[string]interface{} {
	// Find PK column
	var pkCol string
	var pkVal interface{}
	for _, col := range table.Columns {
		if col.IsPK {
			if val, ok := body[col.Name]; ok {
				pkCol = col.Name
				pkVal = val
				break
			}
		}
	}

	if pkCol == "" {
		return nil
	}

	selectSQL := fmt.Sprintf(`SELECT * FROM "%s" WHERE "%s" = %s`,
		strings.ToUpper(tableName),
		strings.ToUpper(pkCol),
		query.FormatValue(pkVal),
	)

	rows, err := h.db.QueryContext(ctx, selectSQL)
	if err != nil {
		return nil
	}
	defer rows.Close()

	return scanRows(rows)
}

// readBackByFilters reads rows matching the given filters.
func (h *writeHandler) readBackByFilters(ctx context.Context, tableName string, filters []query.Filter) []map[string]interface{} {
	qb := query.NewQueryBuilder(tableName).Where(filters).Limit(1)
	selectSQL, _, err := qb.Build()
	if err != nil {
		return nil
	}

	rows, err := h.db.QueryContext(ctx, selectSQL)
	if err != nil {
		return nil
	}
	defer rows.Close()

	return scanRows(rows)
}

// scanRows scans sql.Rows into a slice of maps.
func scanRows(rows *sql.Rows) []map[string]interface{} {
	colTypes, err := rows.ColumnTypes()
	if err != nil {
		return nil
	}

	var results []map[string]interface{}
	for rows.Next() {
		values := make([]interface{}, len(colTypes))
		ptrs := make([]interface{}, len(colTypes))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			break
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
	return results
}

// handleWriteError maps database errors to appropriate HTTP responses.
func handleWriteError(c *gin.Context, err error) {
	msg := err.Error()
	upper := strings.ToUpper(msg)

	if strings.Contains(upper, "ORA-00001") || strings.Contains(upper, "UNIQUE") || strings.Contains(upper, "DUPLICATE") {
		c.JSON(http.StatusConflict, gin.H{
			"message": "Unique constraint violation",
			"hint":    msg,
			"code":    "YAS-WRITE001",
		})
		return
	}

	if strings.Contains(upper, "ORA-02291") || strings.Contains(upper, "FOREIGN KEY") || strings.Contains(upper, "PARENT KEY") {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "Foreign key constraint violation",
			"hint":    msg,
			"code":    "YAS-WRITE002",
		})
		return
	}

	if strings.Contains(upper, "ORA-02292") || strings.Contains(upper, "CHILD RECORD") {
		c.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "Foreign key constraint violation - child records exist",
			"hint":    msg,
			"code":    "YAS-WRITE002",
		})
		return
	}

	c.JSON(http.StatusInternalServerError, gin.H{
		"message": "Database operation failed",
		"hint":    msg,
		"code":    "YAS-WRITE000",
	})
}
