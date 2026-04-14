package introspection

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
)

// Registry is a thread-safe in-memory schema store.
type Registry struct {
	mu      sync.RWMutex
	tables  map[string]TableInfo
	scanner *Scanner
	logger  *slog.Logger
}

// NewRegistry creates an empty schema registry.
func NewRegistry(db *sql.DB, logger *slog.Logger) *Registry {
	return &Registry{
		tables:  make(map[string]TableInfo),
		scanner: NewScanner(db),
		logger:  logger,
	}
}

// Load performs a full schema scan and populates the registry.
func (r *Registry) Load(ctx context.Context) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	reg, err := r.scanner.ScanAll(ctx)
	if err != nil {
		return fmt.Errorf("schema scan failed: %w", err)
	}

	r.tables = reg.Tables
	r.logger.Info("schema registry loaded",
		slog.Int("tables", len(r.tables)),
	)
	return nil
}

// Get returns metadata for a specific table/view by name (case-insensitive).
func (r *Registry) Get(name string) (TableInfo, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.tables[name]
	return t, ok
}

// Tables returns all registered table/view names.
func (r *Registry) Tables() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.tables))
	for name := range r.tables {
		names = append(names, name)
	}
	return names
}

// AllTables returns the full registry contents.
func (r *Registry) AllTables() map[string]TableInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Return a shallow copy
	result := make(map[string]TableInfo, len(r.tables))
	for k, v := range r.tables {
		result[k] = v
	}
	return result
}

// Refresh reloads the schema from the database.
func (r *Registry) Refresh(ctx context.Context) error {
	return r.Load(ctx)
}

// Size returns the number of registered tables/views.
func (r *Registry) Size() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.tables)
}
