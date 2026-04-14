package middleware

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// TenantConfig holds multi-tenancy routing configuration.
type TenantConfig struct {
	Enabled bool
	DB      *sql.DB
}

// TenantRoute returns middleware that sets the database schema based on JWT tenant_id.
func TenantRoute(cfg TenantConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Enabled {
			c.Next()
			return
		}

		claims, ok := GetClaims(c)
		if !ok || claims.TenantID == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"message": "Tenant identification required",
				"hint":    "JWT must include tenant_id claim",
				"code":    "YAS-TENANT001",
			})
			return
		}

		// Validate tenant_id to prevent SQL injection
		if err := validateTenantID(claims.TenantID); err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "Invalid tenant identifier",
				"hint":    err.Error(),
				"code":    "YAS-TENANT002",
			})
			return
		}

		// Store tenant info for downstream connection routing
		c.Set("tenant_schema", claims.TenantID)
		if claims.Role != "" {
			c.Set("tenant_role", claims.Role)
		}

		c.Next()
	}
}

// SetSessionSchema sets the current schema and role on a database connection.
func SetSessionSchema(ctx context.Context, db *sql.DB, schema, role string) error {
	if schema != "" {
		_, err := db.ExecContext(ctx, fmt.Sprintf(`ALTER SESSION SET CURRENT_SCHEMA = "%s"`, schema))
		if err != nil {
			return fmt.Errorf("setting schema to %s: %w", schema, err)
		}
	}
	if role != "" {
		_, err := db.ExecContext(ctx, fmt.Sprintf(`SET ROLE "%s"`, role))
		if err != nil {
			return fmt.Errorf("setting role to %s: %w", role, err)
		}
	}
	return nil
}

func validateTenantID(id string) error {
	if id == "" {
		return fmt.Errorf("empty tenant_id")
	}
	for _, ch := range id {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return fmt.Errorf("invalid character in tenant_id: %q", ch)
		}
	}
	return nil
}
