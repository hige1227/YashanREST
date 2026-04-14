package dbpool

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	"yashanrest/internal/adapter/yashan"
	"yashanrest/internal/config"
)

// Pool wraps a *sql.DB with YashanDB-specific configuration.
type Pool struct {
	db     *sql.DB
	cfg    config.Config
	logger *slog.Logger
}

// NewPool creates and configures a connection pool for YashanDB.
func NewPool(cfg config.Config, logger *slog.Logger) (*Pool, error) {
	db, err := yashan.Open(cfg.DSN())
	if err != nil {
		return nil, fmt.Errorf("creating pool: %w", err)
	}

	// Apply pool tuning per NFR3: 50+ concurrent sessions
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(0) // Unlimited for now
	db.SetConnMaxIdleTime(0)

	p := &Pool{
		db:     db,
		cfg:    cfg,
		logger: logger,
	}

	return p, nil
}

// Ping verifies the database connection is alive with a 5-second timeout.
func (p *Pool) Ping(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := p.db.PingContext(pingCtx); err != nil {
		return fmt.Errorf("ping yashandb: %w", err)
	}
	return nil
}

// Version queries and returns the YashanDB instance version.
func (p *Pool) Version(ctx context.Context) (string, error) {
	var version string
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := p.db.QueryRowContext(queryCtx, "SELECT version FROM v$instance").Scan(&version)
	if err != nil {
		return "", fmt.Errorf("querying version: %w", err)
	}
	return version, nil
}

// DB returns the underlying *sql.DB for direct use.
func (p *Pool) DB() *sql.DB {
	return p.db
}

// Close gracefully closes the connection pool.
func (p *Pool) Close() error {
	p.logger.Info("closing database connection pool")
	return p.db.Close()
}

// Stats returns current pool statistics for monitoring.
func (p *Pool) Stats() sql.DBStats {
	return p.db.Stats()
}
