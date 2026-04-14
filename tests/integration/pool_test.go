package integration

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"yashanrest/internal/config"
	"yashanrest/internal/dbpool"
)

// TestConnectionPoolConcurrency validates NFR3: 50+ concurrent goroutines
// This test requires a running YashanDB instance.
// Run with: go test ./tests/integration/ -tags=integration -v
func TestConnectionPoolConcurrency(t *testing.T) {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		t.Skipf("skipping: config not valid for integration test: %v", err)
	}

	logger := newTestLogger(t)
	pool, err := dbpool.NewPool(cfg, logger)
	if err != nil {
		t.Fatalf("creating pool: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping failed: %v", err)
	}

	const numGoroutines = 50
	const numIterations = 10

	var wg sync.WaitGroup
	errCh := make(chan error, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numIterations; j++ {
				queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				var result int
				err := pool.DB().QueryRowContext(queryCtx, "SELECT 1 FROM DUAL").Scan(&result)
				cancel()
				if err != nil {
					errCh <- fmt.Errorf("goroutine %d iteration %d: %w", id, j, err)
					return
				}
			}
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		t.Errorf("concurrent access error: %v", err)
	}

	stats := pool.Stats()
	t.Logf("pool stats: max_open=%d, open=%d, in_use=%d, idle=%d",
		stats.MaxOpenConnections, stats.OpenConnections, stats.InUse, stats.Idle)
}
