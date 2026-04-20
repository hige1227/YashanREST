package query

import (
	"fmt"
	"strings"
)

// WriteBuilder constructs INSERT, UPDATE, DELETE SQL statements.
type WriteBuilder struct {
	table   string
	columns []string
	values  []string // inline SQL values (already escaped)
}

// NewWriteBuilder creates a WriteBuilder for the given table.
func NewWriteBuilder(table string) *WriteBuilder {
	return &WriteBuilder{table: table}
}

// SetColumns sets the columns and their raw Go values for the write operation.
func (wb *WriteBuilder) SetColumns(columns []string, values []interface{}) *WriteBuilder {
	wb.columns = columns
	wb.values = make([]string, len(values))
	for i, v := range values {
		wb.values[i] = FormatValue(v)
	}
	return wb
}

// BuildInsert builds an INSERT INTO ... VALUES (...) statement.
func (wb *WriteBuilder) BuildInsert() (string, error) {
	if err := ValidateColumnName(wb.table); err != nil {
		return "", err
	}
	if len(wb.columns) == 0 {
		return "", fmt.Errorf("no columns specified for INSERT")
	}

	quotedCols := make([]string, len(wb.columns))
	for i, col := range wb.columns {
		if err := ValidateColumnName(col); err != nil {
			return "", fmt.Errorf("invalid column %q: %w", col, err)
		}
		quotedCols[i] = fmt.Sprintf(`"%s"`, strings.ToUpper(col))
	}

	return fmt.Sprintf(`INSERT INTO "%s" (%s) VALUES (%s)`,
		strings.ToUpper(wb.table),
		strings.Join(quotedCols, ", "),
		strings.Join(wb.values, ", "),
	), nil
}

// BuildUpdate builds an UPDATE ... SET ... WHERE ... statement.
func (wb *WriteBuilder) BuildUpdate(filters []Filter) (string, error) {
	if err := ValidateColumnName(wb.table); err != nil {
		return "", err
	}
	if len(wb.columns) == 0 {
		return "", fmt.Errorf("no columns specified for UPDATE")
	}
	if len(filters) == 0 {
		return "", fmt.Errorf("UPDATE requires at least one filter condition")
	}

	setParts := make([]string, len(wb.columns))
	for i, col := range wb.columns {
		if err := ValidateColumnName(col); err != nil {
			return "", fmt.Errorf("invalid column %q: %w", col, err)
		}
		setParts[i] = fmt.Sprintf(`"%s" = %s`, strings.ToUpper(col), wb.values[i])
	}

	whereClause, err := buildFilterWhere(filters)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`UPDATE "%s" SET %s WHERE %s`,
		strings.ToUpper(wb.table),
		strings.Join(setParts, ", "),
		whereClause,
	), nil
}

// BuildDelete builds a DELETE FROM ... WHERE ... statement.
func BuildDelete(table string, filters []Filter) (string, error) {
	if err := ValidateColumnName(table); err != nil {
		return "", err
	}
	if len(filters) == 0 {
		return "", fmt.Errorf("DELETE requires at least one filter condition")
	}

	whereClause, err := buildFilterWhere(filters)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(`DELETE FROM "%s" WHERE %s`,
		strings.ToUpper(table),
		whereClause,
	), nil
}

// FormatValue converts a Go value to its SQL inline representation.
func FormatValue(v interface{}) string {
	if v == nil {
		return "NULL"
	}
	switch val := v.(type) {
	case string:
		return quoteSQLString(val)
	case int:
		return fmt.Sprintf("%d", val)
	case int64:
		return fmt.Sprintf("%d", val)
	case float64:
		return fmt.Sprintf("%f", val)
	case float32:
		return fmt.Sprintf("%f", val)
	case bool:
		if val {
			return "1"
		}
		return "0"
	default:
		return quoteSQLString(fmt.Sprintf("%v", v))
	}
}

// buildFilterWhere constructs a WHERE clause from filters (reuses filter logic).
func buildFilterWhere(filters []Filter) (string, error) {
	var conditions []string
	for _, f := range filters {
		if err := ValidateColumnName(f.Column); err != nil {
			return "", fmt.Errorf("invalid filter column %q: %w", f.Column, err)
		}
		quotedCol := fmt.Sprintf(`"%s"`, strings.ToUpper(f.Column))

		switch f.Operator {
		case OpEq:
			conditions = append(conditions, fmt.Sprintf("%s = %s", quotedCol, quoteSQLString(f.Value)))
		case OpNeq:
			conditions = append(conditions, fmt.Sprintf("%s != %s", quotedCol, quoteSQLString(f.Value)))
		case OpGt:
			conditions = append(conditions, fmt.Sprintf("%s > %s", quotedCol, quoteSQLString(f.Value)))
		case OpGte:
			conditions = append(conditions, fmt.Sprintf("%s >= %s", quotedCol, quoteSQLString(f.Value)))
		case OpLt:
			conditions = append(conditions, fmt.Sprintf("%s < %s", quotedCol, quoteSQLString(f.Value)))
		case OpLte:
			conditions = append(conditions, fmt.Sprintf("%s <= %s", quotedCol, quoteSQLString(f.Value)))
		case OpIn:
			vals := make([]string, len(f.Values))
			for i, v := range f.Values {
				vals[i] = quoteSQLString(v)
			}
			conditions = append(conditions, fmt.Sprintf("%s IN (%s)", quotedCol, strings.Join(vals, ", ")))
		default:
			conditions = append(conditions, fmt.Sprintf("%s = %s", quotedCol, quoteSQLString(f.Value)))
		}
	}
	return strings.Join(conditions, " AND "), nil
}
