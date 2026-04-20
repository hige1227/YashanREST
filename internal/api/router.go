package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"yashanrest/internal/dbpool"
	"yashanrest/internal/introspection"
	"yashanrest/internal/middleware"
)

const probeTimeout = 3 * time.Second
const apiVersion = "0.1.0"

// Router creates and configures the Gin router with all routes.
func Router(pool *dbpool.Pool, registry *introspection.Registry) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.AuditMiddleware(pool.DB(), nil))

	h := &handler{pool: pool}

	r.GET("/health", h.healthCheck)

	// Register dynamic collection routes from schema registry
	registerCollectionRoutes(r, pool.DB(), registry)
	registerWriteRoutes(r, pool.DB(), registry)
	registerOpenAPIRoute(r, registry, apiVersion)

	// Register RPC routes
	registerRPCRoutes(r, pool.DB())

	// Register vector search routes
	registerVectorRoutes(r, pool.DB())

	// Register admin routes for console
	registerAdminRoutes(r, pool.DB(), registry)

	// Register developer console
	RegisterConsoleRoutes(r)

	return r
}

type handler struct {
	pool *dbpool.Pool
}

type healthResponse struct {
	Status  string `json:"status"`
	DB      string `json:"db"`
	Version string `json:"version,omitempty"`
	Error   string `json:"error,omitempty"`
}

func (h *handler) healthCheck(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), probeTimeout)
	defer cancel()

	resp := healthResponse{
		Status: "ok",
		DB:     "connected",
	}

	version, err := h.pool.Version(ctx)
	if err != nil {
		resp.Status = "degraded"
		resp.DB = "unreachable"
		resp.Error = err.Error()
		c.JSON(http.StatusServiceUnavailable, resp)
		return
	}

	resp.Version = version
	c.JSON(http.StatusOK, resp)
}
