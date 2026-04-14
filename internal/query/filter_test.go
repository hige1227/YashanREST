package query

import (
	"testing"
)

func TestParseFilters(t *testing.T) {
	params := map[string][]string{
		"status": {"eq.PAID"},
		"amount": {"gt.500"},
		"name":   {"like.%test%"},
		"select": {"id,name"},
	}

	filters := ParseFilters(params, ReservedQueryKeys)
	if len(filters) != 3 {
		t.Fatalf("expected 3 filters, got %d", len(filters))
	}

	// Find the status filter (map iteration order is non-deterministic)
	var statusFilter *Filter
	for i := range filters {
		if filters[i].Column == "status" {
			statusFilter = &filters[i]
			break
		}
	}
	if statusFilter == nil {
		t.Fatal("status filter not found")
	}
	if statusFilter.Operator != OpEq || statusFilter.Value != "PAID" {
		t.Errorf("expected eq.PAID, got %s.%s", statusFilter.Operator, statusFilter.Value)
	}
}

func TestParseFilterInOperator(t *testing.T) {
	params := map[string][]string{
		"status": {"in.active,pending"},
	}

	filters := ParseFilters(params, ReservedQueryKeys)
	if len(filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(filters))
	}

	if filters[0].Operator != OpIn {
		t.Errorf("expected IN operator, got %s", filters[0].Operator)
	}
	if len(filters[0].Values) != 2 {
		t.Errorf("expected 2 values, got %d", len(filters[0].Values))
	}
}

func TestParseFilterIsOperator(t *testing.T) {
	params := map[string][]string{
		"deleted_at": {"is.null"},
	}

	filters := ParseFilters(params, ReservedQueryKeys)
	if len(filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(filters))
	}

	if filters[0].Operator != OpIs || !filters[0].IsLiteral {
		t.Errorf("expected IS literal, got %s IsLiteral=%v", filters[0].Operator, filters[0].IsLiteral)
	}
}

func TestParseFilterNoOperator(t *testing.T) {
	params := map[string][]string{
		"status": {"active"},
	}

	filters := ParseFilters(params, ReservedQueryKeys)
	if len(filters) != 1 {
		t.Fatalf("expected 1 filter, got %d", len(filters))
	}

	if filters[0].Operator != OpEq || filters[0].Value != "active" {
		t.Errorf("expected eq.active, got %s.%s", filters[0].Operator, filters[0].Value)
	}
}

func TestParseOrderBy(t *testing.T) {
	tests := []struct {
		input string
		want  []OrderByClause
	}{
		{
			"created_at.desc",
			[]OrderByClause{{Column: "created_at", Direction: "desc"}},
		},
		{
			"name.asc,created_at.desc",
			[]OrderByClause{
				{Column: "name", Direction: "asc"},
				{Column: "created_at", Direction: "desc"},
			},
		},
		{
			"column_only",
			[]OrderByClause{{Column: "column_only", Direction: "asc"}},
		},
		{
			"",
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ParseOrderBy(tt.input)
			if len(got) != len(tt.want) {
				t.Fatalf("expected %d clauses, got %d", len(tt.want), len(got))
			}
			for i, g := range got {
				if g.Column != tt.want[i].Column || g.Direction != tt.want[i].Direction {
					t.Errorf("clause %d: got {%s %s}, want {%s %s}", i, g.Column, g.Direction, tt.want[i].Column, tt.want[i].Direction)
				}
			}
		})
	}
}

func TestValidateColumnName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{"valid", "user_name", false},
		{"alphanumeric", "col123", false},
		{"empty", "", true},
		{"sql injection", "id; DROP TABLE", true},
		{"special chars", "col-name", true},
		{"unicode", "列", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateColumnName(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateColumnName(%q) error = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
		})
	}
}
