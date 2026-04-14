package api

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"os"
	"testing"

	"yashanrest/internal/introspection"
)

func TestGenerateOpenAPISpec(t *testing.T) {
	db, _ := sql.Open("yasdb", "dummy")
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	registry := introspection.NewRegistry(db, logger)

	// Test with empty registry
	spec := GenerateOpenAPISpec(registry, "0.1.0")

	if spec.OpenAPI != "3.0.3" {
		t.Errorf("expected OpenAPI 3.0.3, got %s", spec.OpenAPI)
	}
	if spec.Info.Title != "YashanRest API" {
		t.Errorf("expected title YashanRest API, got %s", spec.Info.Title)
	}
	if spec.Info.Version != "0.1.0" {
		t.Errorf("expected version 0.1.0, got %s", spec.Info.Version)
	}
	if len(spec.Paths) != 0 {
		t.Errorf("expected empty paths for empty registry, got %d", len(spec.Paths))
	}

	// Verify it serializes to valid JSON
	data, err := json.Marshal(spec)
	if err != nil {
		t.Fatalf("failed to marshal spec: %v", err)
	}
	if len(data) == 0 {
		t.Error("expected non-empty JSON output")
	}
}
