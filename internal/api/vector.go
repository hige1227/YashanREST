package api

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/query"
)

type vectorHandler struct {
	db *sql.DB
}

func registerVectorRoutes(r *gin.Engine, db *sql.DB) {
	h := &vectorHandler{db: db}
	r.POST("/api/vector/search", h.handleVectorSearch)
}

type vectorSearchRequest struct {
	Table       string    `json:"table"`
	Column      string    `json:"column"`
	QueryVector []float64 `json:"query_vector"`
	Limit       int       `json:"limit"`
	Metric      string    `json:"metric"`
}

func (h *vectorHandler) handleVectorSearch(c *gin.Context) {
	var req vectorSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid request body",
			"hint":    "Required: table, column, query_vector",
			"code":    "YAS-VEC001",
		})
		return
	}

	if req.Table == "" || req.Column == "" || len(req.QueryVector) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Missing required fields: table, column, query_vector",
			"code":    "YAS-VEC001",
		})
		return
	}

	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Set distance operator based on metric
	distanceOp := "<=>" // cosine
	switch strings.ToLower(req.Metric) {
	case "euclidean", "l2":
		distanceOp = "<->"
	case "inner", "dot":
		distanceOp = "<#>"
	}

	vs := &query.VectorSearch{
		Column:     req.Column,
		Embedding:  req.QueryVector,
		DistanceOp: distanceOp,
		Limit:      req.Limit,
	}

	searchSQL, err := vs.BuildVectorQuery(req.Table, nil)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid vector search parameters",
			"hint":    err.Error(),
			"code":    "YAS-VEC002",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()

	rows, err := h.db.QueryContext(ctx, searchSQL)
	if err != nil {
		errMsg := err.Error()
		// Check if vector type is not supported
		if strings.Contains(strings.ToUpper(errMsg), "VECTOR") ||
			strings.Contains(strings.ToUpper(errMsg), "UNSUPPORTED") ||
			strings.Contains(strings.ToUpper(errMsg), "UNRECOGNIZED") {
			c.JSON(http.StatusNotImplemented, gin.H{
				"message": "Vector search requires YashanDB with vector extension",
				"hint":    errMsg,
				"code":    "YAS-VEC003",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Vector search failed",
			"hint":    errMsg,
			"code":    "YAS-VEC004",
		})
		return
	}
	defer rows.Close()

	colTypes, _ := rows.ColumnTypes()
	results := make([]map[string]interface{}, 0)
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

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"count":   len(results),
		"query":   fmt.Sprintf("table=%s, column=%s, dim=%d, metric=%s", req.Table, req.Column, len(req.QueryVector), req.Metric),
	})
}
