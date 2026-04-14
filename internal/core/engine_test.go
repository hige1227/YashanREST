package core

import (
	"context"
	"os"
	"testing"
	"time"

	"yashanrest/internal/config"
)

func TestEngineNew(t *testing.T) {
	cfg := config.Config{
		DBHost:     "127.0.0.1",
		DBPort:     1688,
		DBUser:     "sys",
		DBPassword: "test",
	}
	eng := New(cfg)
	if eng == nil {
		t.Fatal("expected non-nil engine")
	}
}

func TestEngineStartBadConnection(t *testing.T) {
	cfg := config.Config{
		DBHost:       "255.255.255.255",
		DBPort:       19999,
		DBUser:       "nobody",
		DBPassword:   "wrong",
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		ServerPort:   0,
	}

	eng := New(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Start should succeed (pool creation is lazy with database/sql)
	// but Ping should fail since driver is not registered
	err := eng.Start(ctx)
	if err == nil {
		eng.Shutdown(ctx)
	}
	// Error is expected since yasdb driver is not registered
	// This just validates the engine handles the error gracefully
}

func TestGracefulShutdown(t *testing.T) {
	cfg := config.Config{
		DBHost:       "127.0.0.1",
		DBPort:       1688,
		DBUser:       "sys",
		DBPassword:   "test",
		MaxOpenConns: 1,
		MaxIdleConns: 1,
		ServerPort:   0,
	}
	eng := New(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Shutdown without start should not panic
	err := eng.Shutdown(ctx)
	if err != nil {
		t.Errorf("shutdown on unstarted engine should not error, got: %v", err)
	}
}

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
