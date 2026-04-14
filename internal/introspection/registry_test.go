package introspection

import (
	"database/sql"
	"log/slog"
	"os"
	"testing"
)

func newTestRegistry() *Registry {
	db, _ := sql.Open("yasdb", "dummy") // won't actually connect; only used for scanner
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	return NewRegistry(db, logger)
}

func TestNewRegistry(t *testing.T) {
	reg := newTestRegistry()
	if reg == nil {
		t.Fatal("expected non-nil registry")
	}
	if reg.Size() != 0 {
		t.Errorf("expected empty registry, got %d tables", reg.Size())
	}
}

func TestRegistryGetMissing(t *testing.T) {
	reg := newTestRegistry()
	_, ok := reg.Get("nonexistent")
	if ok {
		t.Error("expected table not found")
	}
}

func TestRegistryTablesEmpty(t *testing.T) {
	reg := newTestRegistry()
	names := reg.Tables()
	if len(names) != 0 {
		t.Errorf("expected no tables, got %v", names)
	}
}

func TestRegistryAllTables(t *testing.T) {
	reg := newTestRegistry()
	all := reg.AllTables()
	if all == nil {
		t.Fatal("expected non-nil map")
	}
	if len(all) != 0 {
		t.Errorf("expected empty map, got %d entries", len(all))
	}
}

func TestMapGoType(t *testing.T) {
	tests := []struct {
		dataType  string
		precision sql.NullInt64
		scale     sql.NullInt64
		want      string
	}{
		{"VARCHAR2", sql.NullInt64{}, sql.NullInt64{}, "string"},
		{"NUMBER", sql.NullInt64{}, sql.NullInt64{Int64: 2, Valid: true}, "float64"},
		{"NUMBER", sql.NullInt64{}, sql.NullInt64{}, "int64"},
		{"INTEGER", sql.NullInt64{}, sql.NullInt64{}, "int64"},
		{"DATE", sql.NullInt64{}, sql.NullInt64{}, "time.Time"},
		{"TIMESTAMP(6)", sql.NullInt64{}, sql.NullInt64{}, "time.Time"},
		{"FLOAT", sql.NullInt64{}, sql.NullInt64{}, "float64"},
		{"BLOB", sql.NullInt64{}, sql.NullInt64{}, "[]byte"},
		{"BOOLEAN", sql.NullInt64{}, sql.NullInt64{}, "bool"},
		{"UNKNOWN_TYPE", sql.NullInt64{}, sql.NullInt64{}, "string"},
	}

	for _, tt := range tests {
		t.Run(tt.dataType, func(t *testing.T) {
			got := mapGoType(tt.dataType, tt.precision, tt.scale)
			if got != tt.want {
				t.Errorf("mapGoType(%q) = %q, want %q", tt.dataType, got, tt.want)
			}
		})
	}
}

func TestMapJSONType(t *testing.T) {
	tests := []struct {
		dataType string
		want     string
	}{
		{"VARCHAR2", "string"},
		{"NUMBER", "integer"},
		{"FLOAT", "number"},
		{"DATE", "string"},
		{"BOOLEAN", "boolean"},
		{"BLOB", "string"},
	}

	for _, tt := range tests {
		t.Run(tt.dataType, func(t *testing.T) {
			got := mapJSONType(tt.dataType)
			if got != tt.want {
				t.Errorf("mapJSONType(%q) = %q, want %q", tt.dataType, got, tt.want)
			}
		})
	}
}
