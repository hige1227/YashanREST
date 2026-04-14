package core

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"yashanrest/internal/api"
	"yashanrest/internal/config"
	"yashanrest/internal/dbpool"
	"yashanrest/internal/introspection"
)

// Engine orchestrates the YashanRest application lifecycle.
type Engine struct {
	cfg      config.Config
	pool     *dbpool.Pool
	registry *introspection.Registry
	logger   *slog.Logger
	server   *http.Server
}

// New creates a new Engine with the given configuration.
func New(cfg config.Config) *Engine {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	return &Engine{cfg: cfg, logger: logger}
}

// Start initializes the engine: loads config, connects to DB, starts HTTP server.
func (e *Engine) Start(ctx context.Context) error {
	e.logger.Info("yashanrest engine starting",
		slog.String("host", e.cfg.DBHost),
		slog.Int("port", e.cfg.DBPort),
	)

	// Create connection pool
	pool, err := dbpool.NewPool(e.cfg, e.logger)
	if err != nil {
		return fmt.Errorf("initializing connection pool: %w", err)
	}
	e.pool = pool

	// Ping database
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("pinging database: %w", err)
	}

	// Query and log version
	version, err := pool.Version(ctx)
	if err != nil {
		e.logger.Warn("could not query database version", slog.String("error", err.Error()))
	} else {
		e.logger.Info("connected to yashandb", slog.String("version", version))
	}

	// Initialize schema registry
	e.registry = introspection.NewRegistry(pool.DB(), e.logger)
	if err := e.registry.Load(ctx); err != nil {
		e.logger.Warn("schema introspection failed (will retry)", slog.String("error", err.Error()))
	} else {
		e.logger.Info("schema registry loaded", slog.Int("tables", e.registry.Size()))
	}

	// Setup HTTP server
	router := api.Router(pool, e.registry)
	addr := fmt.Sprintf(":%d", e.cfg.ServerPort)
	e.server = &http.Server{
		Addr:    addr,
		Handler: router,
	}

	// Start server in goroutine
	go func() {
		e.logger.Info("http server listening", slog.String("addr", addr))
		if err := e.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			e.logger.Error("http server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	return nil
}

// Wait blocks until a shutdown signal is received, then gracefully shuts down.
func (e *Engine) Wait() {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	e.logger.Info("shutdown signal received", slog.String("signal", sig.String()))
}

// Shutdown gracefully stops the HTTP server and closes the connection pool.
func (e *Engine) Shutdown(ctx context.Context) error {
	if e.server != nil {
		if err := e.server.Shutdown(ctx); err != nil {
			e.logger.Error("http server shutdown error", slog.String("error", err.Error()))
		}
	}
	if e.pool != nil {
		if err := e.pool.Close(); err != nil {
			e.logger.Error("pool close error", slog.String("error", err.Error()))
		}
	}
	e.logger.Info("yashanrest engine stopped")
	return nil
}
