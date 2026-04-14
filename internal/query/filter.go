package query

import (
	"fmt"
	"strings"
)

// Operator represents a filter comparison operator.
type Operator string

const (
	OpEq    Operator = "eq"
	OpNeq   Operator = "neq"
	OpGt    Operator = "gt"
	OpGte   Operator = "gte"
	OpLt    Operator = "lt"
	OpLte   Operator = "lte"
	OpLike  Operator = "like"
	OpIlike Operator = "ilike"
	OpIn    Operator = "in"
	OpIs    Operator = "is"
)

// Filter represents a single WHERE clause condition.
type Filter struct {
	Column    string
	Operator  Operator
	Value     string
	Values    []string // for IN operator
	IsLiteral bool     // for IS NULL/TRUE/FALSE
}

// ParseFilters extracts filter conditions from URL query parameters.
// Non-reserved query params are treated as filters.
// Format: ?col=operator.value
func ParseFilters(params map[string][]string, reservedKeys map[string]bool) []Filter {
	var filters []Filter

	for key, values := range params {
		if reservedKeys[key] {
			continue
		}
		if len(values) == 0 {
			continue
		}

		f := parseFilterValue(key, values[0])
		if f != nil {
			filters = append(filters, *f)
		}
	}

	return filters
}

func parseFilterValue(column, raw string) *Filter {
	// Try to split on first dot: operator.value
	idx := strings.Index(raw, ".")
	if idx < 0 {
		// No operator prefix, treat as eq
		return &Filter{
			Column:   column,
			Operator: OpEq,
			Value:    raw,
		}
	}

	op := Operator(raw[:idx])
	val := raw[idx+1:]

	switch op {
	case OpEq, OpNeq, OpGt, OpGte, OpLt, OpLte, OpLike, OpIlike:
		return &Filter{
			Column:   column,
			Operator: op,
			Value:    val,
		}
	case OpIn:
		parts := strings.Split(val, ",")
		return &Filter{
			Column:   column,
			Operator: op,
			Values:   parts,
		}
	case OpIs:
		return &Filter{
			Column:     column,
			Operator:   op,
			Value:      val,
			IsLiteral:  true,
		}
	default:
		// Unknown operator, treat entire value as eq match
		return &Filter{
			Column:   column,
			Operator: OpEq,
			Value:    raw,
		}
	}
}

// ParseOrderBy parses the "order" query parameter.
// Format: order=col.desc or order=col.asc,col2.desc
func ParseOrderBy(orderParam string) []OrderByClause {
	if orderParam == "" {
		return nil
	}

	var clauses []OrderByClause
	parts := strings.Split(orderParam, ",")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}

		// Split column.direction
		lastDot := strings.LastIndex(p, ".")
		if lastDot < 0 {
			clauses = append(clauses, OrderByClause{Column: p, Direction: "asc"})
			continue
		}

		col := p[:lastDot]
		dir := strings.ToLower(p[lastDot+1:])
		if dir != "asc" && dir != "desc" {
			// Not a direction, treat entire string as column name
			clauses = append(clauses, OrderByClause{Column: p, Direction: "asc"})
			continue
		}

		clauses = append(clauses, OrderByClause{Column: col, Direction: dir})
	}
	return clauses
}

// OrderByClause represents an ORDER BY column and direction.
type OrderByClause struct {
	Column    string
	Direction string // "asc" or "desc"
}

// ReservedQueryKeys are query params that are NOT filters.
var ReservedQueryKeys = map[string]bool{
	"select": true,
	"limit":  true,
	"offset": true,
	"order":  true,
}

// ValidateColumnName checks a column name for SQL injection.
// Only alphanumeric + underscore allowed.
func ValidateColumnName(name string) error {
	if name == "" {
		return fmt.Errorf("empty column name")
	}
	for _, ch := range name {
		if !((ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9') || ch == '_') {
			return fmt.Errorf("invalid character in column name: %q", ch)
		}
	}
	return nil
}
