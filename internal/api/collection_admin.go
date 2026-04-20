package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/introspection"
)

// registerAdminRoutes registers admin endpoints for the console.
func registerAdminRoutes(r *gin.Engine, db *sql.DB, registry *introspection.Registry) {
	admin := r.Group("/api/admin")
	admin.GET("/tables", handleAdminTables(registry))
	admin.POST("/query", handleAdminQuery(db))
	admin.GET("/audit", handleAuditLog(db))
}

// handleAdminTables returns all tables/views with column info.
func handleAdminTables(registry *introspection.Registry) gin.HandlerFunc {
	return func(c *gin.Context) {
		tables := registry.AllTables()
		result := make([]map[string]interface{}, 0, len(tables))

		for name, table := range tables {
			columns := make([]map[string]interface{}, 0)
			for _, col := range table.Columns {
				columns = append(columns, map[string]interface{}{
					"name":     col.Name,
					"type":     col.DataType,
					"nullable": col.Nullable,
					"is_pk":    col.IsPK,
					"position": col.Position,
				})
			}
			result = append(result, map[string]interface{}{
				"name":    name,
				"type":    table.Type,
				"columns": columns,
			})
		}

		c.JSON(http.StatusOK, result)
	}
}

var selectOnlyRegex = regexp.MustCompile(`(?i)^\s*SELECT\s`)

// handleAdminQuery executes a SELECT-only SQL query.
func handleAdminQuery(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var body struct {
			SQL string `json:"sql"`
		}
		if err := c.ShouldBindJSON(&body); err != nil || body.SQL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"message": "SQL query required", "code": "YAS-ADMIN001"})
			return
		}

		// Security: only allow SELECT
		if !selectOnlyRegex.MatchString(body.SQL) {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Only SELECT queries are allowed", "code": "YAS-ADMIN002"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
		defer cancel()

		rows, err := db.QueryContext(ctx, body.SQL)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Query failed", "hint": err.Error(), "code": "YAS-ADMIN003"})
			return
		}
		defer rows.Close()

		colTypes, err := rows.ColumnTypes()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Failed to read columns", "code": "YAS-ADMIN004"})
			return
		}

		results := make([]map[string]interface{}, 0)
		rowCount := 0
		for rows.Next() {
			if rowCount >= 100 {
				break
			}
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
			rowCount++
		}

		// Build column metadata
		cols := make([]map[string]string, len(colTypes))
		for i, ct := range colTypes {
			cols[i] = map[string]string{"name": ct.Name(), "type": ct.DatabaseTypeName()}
		}

		c.JSON(http.StatusOK, gin.H{
			"columns": cols,
			"rows":    results,
			"count":   len(results),
		})
	}
}

// FormatTableName is a helper for admin table formatting.
func FormatTableName(name string, tableType string) string {
	return fmt.Sprintf("%s (%s)", name, strings.ToUpper(tableType))
}

// handleAuditLog returns audit log entries.
func handleAuditLog(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		table := c.Query("table")
		limit := 50
		if l := c.Query("limit"); l != "" {
			if n, err := fmt.Sscanf(l, "%d", &limit); err != nil || n != 1 || limit <= 0 || limit > 500 {
				limit = 50
			}
		}

		query := `SELECT id, action_time, action, table_name, record_key, new_data, ip_address FROM audit_log`
		var args []interface{}

		conditions := []string{}
		if table != "" {
			conditions = append(conditions, fmt.Sprintf(`table_name = '%s'`, strings.ReplaceAll(table, "'", "''")))
		}
		if len(conditions) > 0 {
			query += " WHERE " + strings.Join(conditions, " AND ")
		}
		query += fmt.Sprintf(" ORDER BY action_time DESC OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", limit)

		ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
		defer cancel()

		rows, err := db.QueryContext(ctx, query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"message": "Audit log table not available",
				"hint":    "Run sql/audit/01_audit_table.sql to create the audit table",
				"code":    "YAS-ADMIN005",
			})
			return
		}
		defer rows.Close()

		results := make([]map[string]interface{}, 0)
		for rows.Next() {
			var id interface{}
			var actionTime interface{}
			var action, tableName, recordKey, newData, ipAddress interface{}
			if err := rows.Scan(&id, &actionTime, &action, &tableName, &recordKey, &newData, &ipAddress); err != nil {
				break
			}
			row := map[string]interface{}{
				"id": id, "action_time": actionTime, "action": action,
				"table_name": tableName, "record_key": recordKey,
				"new_data": newData, "ip_address": ipAddress,
			}
			// Convert []byte to string
			for k, v := range row {
				if b, ok := v.([]byte); ok {
					row[k] = string(b)
				}
			}
			results = append(results, row)
		}

		c.JSON(http.StatusOK, results)
	}
}
