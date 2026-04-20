package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"sort"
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

func (h *rpcHandler) handleRPC(c *gin.Context) {
	spName := strings.ToLower(c.Param("sp_name"))

	if spName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Stored procedure name is required",
			"code":    "YAS-RPC003",
		})
		return
	}

	// Parse JSON body - supports both named params and ordered args array
	var rawBody map[string]interface{}
	if err := c.ShouldBindJSON(&rawBody); err != nil {
		rawBody = make(map[string]interface{})
	}

	// Build CALL with inline values (matches project convention of inline SQL)
	var vals []string
	if argsVal, ok := rawBody["args"]; ok {
		// Ordered args: {"args": [val1, val2, ...]}
		if args, ok := argsVal.([]interface{}); ok {
			for _, a := range args {
				vals = append(vals, quoteRPCValue(a))
			}
		}
	} else {
		// Named params: sort alphabetically for deterministic order
		keys := make([]string, 0, len(rawBody))
		for k := range rawBody {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, key := range keys {
			vals = append(vals, quoteRPCValue(rawBody[key]))
		}
	}

	callStmt := fmt.Sprintf(`CALL "%s"(%s)`, strings.ToUpper(spName), strings.Join(vals, ", "))

	// Execute
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	_, err := h.db.ExecContext(ctx, callStmt)
	if err != nil {
		h.handleRPCError(c, err.Error())
		return
	}

	// For sp_product_stats, read back from sp_stats_result
	result := gin.H{"success": true}
	if spName == "sp_product_stats" {
		rows, qerr := h.db.QueryContext(ctx, `SELECT total_sold, total_revenue, avg_quantity FROM sp_stats_result`)
		if qerr == nil {
			defer rows.Close()
			if rows.Next() {
				var sold, revenue, avg interface{}
				rows.Scan(&sold, &revenue, &avg)
				result = gin.H{
					"success":       true,
					"total_sold":    sold,
					"total_revenue": revenue,
					"avg_quantity":  avg,
				}
			}
			rows.Close()
		}
	}

	c.JSON(http.StatusOK, result)
}

// quoteRPCValue converts a Go value to a SQL literal for RPC calls.
func quoteRPCValue(v interface{}) string {
	switch val := v.(type) {
	case float64:
		if val == float64(int64(val)) {
			return fmt.Sprintf("%d", int64(val))
		}
		return fmt.Sprintf("%f", val)
	case int, int64:
		return fmt.Sprintf("%d", val)
	case string:
		escaped := strings.ReplaceAll(val, "'", "''")
		return fmt.Sprintf("'%s'", escaped)
	case bool:
		if val {
			return "1"
		}
		return "0"
	case nil:
		return "NULL"
	default:
		return fmt.Sprintf("'%v'", v)
	}
}

func (h *rpcHandler) handleRPCError(c *gin.Context, errMsg string) {
	upper := strings.ToUpper(errMsg)
	if strings.Contains(upper, "NOT FOUND") || strings.Contains(upper, "DOES NOT EXIST") {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "Stored procedure not found",
			"hint":    "Check procedure name and schema permissions",
			"code":    "YAS-RPC001",
		})
		return
	}
	if strings.Contains(upper, "WRONG NUMBER") || strings.Contains(upper, "ARGUMENT") {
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
}
