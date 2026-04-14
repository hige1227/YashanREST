package query

import (
	"fmt"
	"strconv"
	"strings"
)

// VectorSearch represents a vector similarity search request.
type VectorSearch struct {
	Column     string
	Embedding  []float64
	DistanceOp string // default: "<=>" (cosine distance)
	Threshold  float64
	Limit      int
}

// ParseVectorFilter parses a vector search filter value.
// Format: near.[0.1,0.2,0.3] or near.[0.1,0.2,0.3].threshold.0.5
func ParseVectorFilter(column, rawValue string) (*VectorSearch, error) {
	if err := ValidateColumnName(column); err != nil {
		return nil, err
	}

	// Must start with "near."
	if !strings.HasPrefix(rawValue, "near.") {
		return nil, fmt.Errorf("vector filter must start with 'near.'")
	}

	rest := strings.TrimPrefix(rawValue, "near.")

	// Parse the embedding vector [0.1,0.2,...]
	if !strings.HasPrefix(rest, "[") {
		return nil, fmt.Errorf("vector filter must contain embedding in brackets")
	}

	endBracket := strings.Index(rest, "]")
	if endBracket < 0 {
		return nil, fmt.Errorf("unclosed bracket in vector filter")
	}

	vecStr := rest[1:endBracket]
	embedding, err := parseFloatArray(vecStr)
	if err != nil {
		return nil, fmt.Errorf("parsing embedding vector: %w", err)
	}

	if len(embedding) == 0 {
		return nil, fmt.Errorf("empty embedding vector")
	}

	vs := &VectorSearch{
		Column:     column,
		Embedding:  embedding,
		DistanceOp: "<=>",
	}

	// Parse optional threshold after ]
	afterBracket := rest[endBracket+1:]
	if strings.HasPrefix(afterBracket, ".threshold.") {
		thresholdStr := strings.TrimPrefix(afterBracket, ".threshold.")
		threshold, err := strconv.ParseFloat(thresholdStr, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid threshold: %w", err)
		}
		vs.Threshold = threshold
	}

	return vs, nil
}

// BuildVectorQuery constructs a SQL query with vector similarity search.
func (vs *VectorSearch) BuildVectorQuery(table string, selectCols []string) (string, error) {
	if err := ValidateColumnName(table); err != nil {
		return "", err
	}

	vecLiteral := vs.EmbeddingLiteral()

	// SELECT clause
	cols := "*"
	if len(selectCols) > 0 {
		quoted := make([]string, len(selectCols))
		for i, c := range selectCols {
			if err := ValidateColumnName(c); err != nil {
				return "", err
			}
			quoted[i] = fmt.Sprintf(`"%s"`, c)
		}
		cols = strings.Join(quoted, ", ")
	}

	query := fmt.Sprintf(`SELECT %s, "%s" %s %s AS _distance FROM "%s"`,
		cols, vs.Column, vs.DistanceOp, vecLiteral, table)

	// WHERE clause for threshold
	if vs.Threshold > 0 {
		query += fmt.Sprintf(` WHERE "%s" %s %s < %f`, vs.Column, vs.DistanceOp, vecLiteral, vs.Threshold)
	}

	// ORDER BY distance
	query += fmt.Sprintf(` ORDER BY "%s" %s %s ASC`, vs.Column, vs.DistanceOp, vecLiteral)

	// LIMIT
	if vs.Limit > 0 {
		query += fmt.Sprintf(" FETCH FIRST %d ROWS ONLY", vs.Limit)
	}

	return query, nil
}

// EmbeddingLiteral converts the embedding to a SQL vector literal string.
func (vs *VectorSearch) EmbeddingLiteral() string {
	parts := make([]string, len(vs.Embedding))
	for i, v := range vs.Embedding {
		parts[i] = strconv.FormatFloat(v, 'f', -1, 64)
	}
	return fmt.Sprintf("'%s'", "["+strings.Join(parts, ",")+"]")
}

func parseFloatArray(s string) ([]float64, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Split(s, ",")
	result := make([]float64, len(parts))
	for i, p := range parts {
		v, err := strconv.ParseFloat(strings.TrimSpace(p), 64)
		if err != nil {
			return nil, fmt.Errorf("invalid float at position %d: %w", i, err)
		}
		result[i] = v
	}
	return result, nil
}
