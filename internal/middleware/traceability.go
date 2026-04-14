package middleware

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	// HeaderPlanID is the response header for YashanDB plan traceability.
	HeaderPlanID = "X-Yashan-Plan-ID"
)

// PlanIDExtractor extracts YashanDB plan IDs after query execution.
type PlanIDExtractor struct {
	db     *sql.DB
	logger *slog.Logger
}

// NewPlanIDExtractor creates a new plan ID extractor.
func NewPlanIDExtractor(db *sql.DB, logger *slog.Logger) *PlanIDExtractor {
	return &PlanIDExtractor{db: db, logger: logger}
}

// ExtractPlanID queries the most recent plan ID from YashanDB.
func (e *PlanIDExtractor) ExtractPlanID(sessionID string) string {
	if e.db == nil {
		return ""
	}

	var planID string
	query := `SELECT PLAN_ID FROM V$SQL_PLAN_STATISTICS WHERE SESSION_ID = :1 ORDER BY TIMESTAMP DESC FETCH FIRST 1 ROWS ONLY`
	err := e.db.QueryRow(query, sessionID).Scan(&planID)
	if err != nil {
		e.logger.Debug("could not extract plan ID", slog.String("error", err.Error()))
		return ""
	}
	return planID
}

// PlanIDMiddleware injects the X-Yashan-Plan-ID header into responses.
func PlanIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		// After handler executes, try to extract plan ID
		planID := c.GetHeader("X-Yashan-Plan-ID-Internal")
		if planID != "" {
			c.Header(HeaderPlanID, planID)
		}

		// Log request trace
		duration := time.Since(start)
		_ = fmt.Sprintf("method=%s path=%s status=%d duration=%s plan_id=%s",
			c.Request.Method, c.Request.URL.Path, c.Writer.Status(), duration, planID)
	}
}
