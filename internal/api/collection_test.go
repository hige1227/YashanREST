package api

import (
	"testing"

	"yashanrest/internal/introspection"
)

func TestParseSelect(t *testing.T) {
	table := introspection.TableInfo{
		Name: "users",
		Columns: map[string]introspection.ColumnInfo{
			"id":   {Name: "id", DataType: "INTEGER"},
			"name": {Name: "name", DataType: "VARCHAR2"},
		},
	}

	tests := []struct {
		name   string
		param  string
		expect int
	}{
		{"empty returns all", "", 2},
		{"star returns all", "*", 2},
		{"single column", "id", 1},
		{"multiple columns", "id,name", 2},
		{"invalid column ignored", "id,nonexistent", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols := parseSelect(tt.param, table)
			if len(cols) != tt.expect {
				t.Errorf("parseSelect(%q) returned %d columns, expected %d", tt.param, len(cols), tt.expect)
			}
		})
	}
}

func TestParseLimit(t *testing.T) {
	tests := []struct {
		param string
		want  int
	}{
		{"", defaultLimit},
		{"10", 10},
		{"0", defaultLimit},
		{"-1", defaultLimit},
		{"abc", defaultLimit},
		{"2000", maxLimit},
	}

	for _, tt := range tests {
		t.Run(tt.param, func(t *testing.T) {
			got := parseLimit(tt.param)
			if got != tt.want {
				t.Errorf("parseLimit(%q) = %d, want %d", tt.param, got, tt.want)
			}
		})
	}
}

func TestParseOffset(t *testing.T) {
	tests := []struct {
		param string
		want  int
	}{
		{"", 0},
		{"10", 10},
		{"0", 0},
		{"-1", 0},
		{"abc", 0},
	}

	for _, tt := range tests {
		t.Run(tt.param, func(t *testing.T) {
			got := parseOffset(tt.param)
			if got != tt.want {
				t.Errorf("parseOffset(%q) = %d, want %d", tt.param, got, tt.want)
			}
		})
	}
}
