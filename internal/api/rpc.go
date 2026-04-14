package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type rpcHandler struct {
	db *sql.DB
}

// registerRPCRoutes registers POST /api/rpc/:sp_name endpoints.
func registerRPCRoutes(r *gin.Engine, db *sql.DB) {
	h := &rpcHandler{db: db}
	r.POST("/api/rpc/:sp_name", h.handleRPC)
}

// rpcRequest represents the JSON body of an RPC call.
type rpcRequest map[string]interface{}

func (h *rpcHandler) handleRPC(c *gin.Context) {
	spName := strings.ToLower(c.Param("sp_name"))

	if spName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Stored procedure name is required",
			"code":    "YAS-RPC003",
		})
		return
	}

	// Parse JSON body
	var body rpcRequest
	if err := c.ShouldBindJSON(&body); err != nil {
		// Empty body is OK for SPs with no params
		body = make(rpcRequest)
	}

	// Build parameterized CALL statement
	keys := sortedKeys(body)
	placeholders := make([]string, len(keys))
	args := make([]interface{}, len(keys))
	for i, key := range keys {
		placeholders[i] = fmt.Sprintf(":%d", i+1)
		args[i] = body[key]
	}

	callStmt := fmt.Sprintf(`CALL "%s"(%s)`, spName, strings.Join(placeholders, ", "))

	// Execute
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	var result interface{}
	rows, err := h.db.QueryContext(ctx, callStmt, args...)
	if err != nil {
		// Check for specific YashanDB errors
		errMsg := err.Error()
		if strings.Contains(strings.ToUpper(errMsg), "NOT FOUND") ||
			strings.Contains(strings.ToUpper(errMsg), "DOES NOT EXIST") {
			c.JSON(http.StatusNotFound, gin.H{
				"message": "Stored procedure not found",
				"hint":    "Check procedure name and schema permissions",
				"code":    "YAS-RPC001",
			})
			return
		}
		if strings.Contains(strings.ToUpper(errMsg), "WRONG NUMBER") ||
			strings.Contains(strings.ToUpper(errMsg), "ARGUMENT") {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "Parameter mismatch",
				"hint":    errMsg,
				"code":    "YAS-RPC002",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "RPC execution failed",
			"hint":    errMsg,
			"code":    "YAS-RPC004",
		})
		return
	}
	defer rows.Close()

	// If the SP returns a result set, collect it
	if cols, err := rows.Columns(); err == nil && len(cols) > 0 {
		colTypes, _ := rows.ColumnTypes()
		results := make([]map[string]interface{}, 0)
		for rows.Next() {
			values := make([]interface{}, len(cols))
			ptrs := make([]interface{}, len(cols))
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
		result = results
	} else {
		result = gin.H{"success": true}
	}

	c.JSON(http.StatusOK, result)
}

func sortedKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
