package middleware

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// AuditMiddleware logs all write operations to the audit_log table.
func AuditMiddleware(db *sql.DB, logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only audit write operations
		method := c.Request.Method
		if method == "GET" || method == "OPTIONS" || method == "HEAD" {
			c.Next()
			return
		}

		tableName := strings.ToLower(c.Param("table"))
		if tableName == "" {
			c.Next()
			return
		}

		// Capture request body for new_data, then restore it for downstream handlers
		var bodyData interface{}
		if c.Request.Body != nil && c.Request.ContentLength > 0 {
			bodyBytes, err := io.ReadAll(c.Request.Body)
			if err == nil {
				// Restore body so downstream handlers can read it
				c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
				var body map[string]interface{}
				if json.Unmarshal(bodyBytes, &body) == nil {
					bodyData = body
				}
			}
		}

		c.Next()

		// Async write to audit log (don't block response)
		go func() {
			status := c.Writer.Status()
			newData, _ := json.Marshal(bodyData)
			newDataStr := string(newData)
			if len(newDataStr) > 4000 {
				newDataStr = newDataStr[:4000]
			}

			// Get filter as record_key
			recordKey := c.Request.URL.RawQuery
			if len(recordKey) > 200 {
				recordKey = recordKey[:200]
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()

			auditSQL := fmt.Sprintf(
				`INSERT INTO audit_log (id, action, table_name, record_key, new_data, ip_address) VALUES ((SELECT NVL(MAX(id), 0) + 1 FROM audit_log), '%s', '%s', '%s', '%s', '%s')`,
				escapeAudit(method),
				escapeAudit(tableName),
				escapeAudit(recordKey),
				escapeAudit(newDataStr),
				escapeAudit(c.ClientIP()),
			)

			if _, err := db.ExecContext(ctx, auditSQL); err != nil {
				// Audit table might not exist yet - silently ignore
				if logger != nil {
					logger.Debug("audit log write failed", "error", err)
				}
			}
			_ = status
		}()
	}
}

// escapeAudit escapes a string for safe SQL insertion in audit logs.
func escapeAudit(s string) string {
	s = strings.ReplaceAll(s, "'", "''")
	return s
}
