package query

import (
	"strings"
	"testing"
)

func TestParseVectorFilter(t *testing.T) {
	tests := []struct {
		name    string
		column  string
		raw     string
		wantDim int
		wantErr bool
	}{
		{
			"simple vector",
			"embedding",
			"near.[0.1,0.2,0.3]",
			3,
			false,
		},
		{
			"with threshold",
			"embedding",
			"near.[0.1,0.2].threshold.0.5",
			2,
			false,
		},
		{
			"missing near prefix",
			"embedding",
			"[0.1,0.2]",
			0,
			true,
		},
		{
			"missing brackets",
			"embedding",
			"near.0.1,0.2",
			0,
			true,
		},
		{
			"empty vector",
			"embedding",
			"near.[]",
			0,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			vs, err := ParseVectorFilter(tt.column, tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Error("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(vs.Embedding) != tt.wantDim {
				t.Errorf("expected %d dimensions, got %d", tt.wantDim, len(vs.Embedding))
			}
		})
	}
}

func TestBuildVectorQuery(t *testing.T) {
	vs := &VectorSearch{
		Column:     "embedding",
		Embedding:  []float64{0.1, 0.2, 0.3},
		DistanceOp: "<=>",
		Limit:      5,
	}

	query, err := vs.BuildVectorQuery("items", []string{"id", "name"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `_distance`) {
		t.Error("expected distance column alias")
	}
	if !strings.Contains(query, `<=>`) {
		t.Error("expected distance operator")
	}
	if !strings.Contains(query, `ORDER BY`) {
		t.Error("expected ORDER BY")
	}
	if !strings.Contains(query, `FETCH FIRST 5 ROWS ONLY`) {
		t.Error("expected LIMIT 5")
	}
}

func TestBuildVectorQueryWithThreshold(t *testing.T) {
	vs := &VectorSearch{
		Column:     "embedding",
		Embedding:  []float64{0.1, 0.2},
		DistanceOp: "<=>",
		Threshold:  0.5,
		Limit:      10,
	}

	query, err := vs.BuildVectorQuery("vectors", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `WHERE`) {
		t.Error("expected WHERE clause for threshold")
	}
}

func TestEmbeddingLiteral(t *testing.T) {
	vs := &VectorSearch{
		Embedding: []float64{0.1, 0.2, 0.3},
	}
	got := vs.EmbeddingLiteral()
	if got != "'[0.1,0.2,0.3]'" {
		t.Errorf("expected '[0.1,0.2,0.3]', got %s", got)
	}
}
