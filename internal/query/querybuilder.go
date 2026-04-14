package query

import (
	"fmt"
	"strings"
)

// QueryBuilder constructs parameterized SQL queries from filters.
type QueryBuilder struct {
	table   string
	columns []string
	filters []Filter
	orderBy []OrderByClause
	limit   int
	offset  int
}

// NewQueryBuilder creates a query builder for the given table.
func NewQueryBuilder(table string) *QueryBuilder {
	return &QueryBuilder{
		table: table,
		limit: 100,
	}
}

// Select sets the columns to select.
func (qb *QueryBuilder) Select(columns []string) *QueryBuilder {
	qb.columns = columns
	return qb
}

// Where adds filter conditions.
func (qb *QueryBuilder) Where(filters []Filter) *QueryBuilder {
	qb.filters = filters
	return qb
}

// OrderBy sets the ORDER BY clause.
func (qb *QueryBuilder) OrderBy(clauses []OrderByClause) *QueryBuilder {
	qb.orderBy = clauses
	return qb
}

// Limit sets the maximum number of rows.
func (qb *QueryBuilder) Limit(limit int) *QueryBuilder {
	qb.limit = limit
	return qb
}

// Offset sets the number of rows to skip.
func (qb *QueryBuilder) Offset(offset int) *QueryBuilder {
	qb.offset = offset
	return qb
}

// Build constructs the SQL query with inline values (native driver doesn't support bind vars).
func (qb *QueryBuilder) Build() (string, []interface{}, error) {
	for _, col := range qb.columns {
		if err := ValidateColumnName(col); err != nil {
			return "", nil, fmt.Errorf("invalid column name %q: %w", col, err)
		}
	}
	if err := ValidateColumnName(qb.table); err != nil {
		return "", nil, fmt.Errorf("invalid table name %q: %w", qb.table, err)
	}

	cols := "*"
	if len(qb.columns) > 0 {
		quoted := make([]string, len(qb.columns))
		for i, c := range qb.columns {
			quoted[i] = fmt.Sprintf(`"%s"`, strings.ToUpper(c))
		}
		cols = strings.Join(quoted, ", ")
	}

	query := fmt.Sprintf(`SELECT %s FROM "%s"`, cols, strings.ToUpper(qb.table))

	whereClause, err := qb.buildWhereInline()
	if err != nil {
		return "", nil, err
	}
	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	if len(qb.orderBy) > 0 {
		orderParts := make([]string, 0, len(qb.orderBy))
		for _, ob := range qb.orderBy {
			if err := ValidateColumnName(ob.Column); err != nil {
				return "", nil, fmt.Errorf("invalid order by column %q: %w", ob.Column, err)
			}
			orderParts = append(orderParts, fmt.Sprintf(`"%s" %s`, strings.ToUpper(ob.Column), strings.ToUpper(ob.Direction)))
		}
		query += " ORDER BY " + strings.Join(orderParts, ", ")
	}

	if qb.limit > 0 {
		query += fmt.Sprintf(" OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", qb.offset, qb.limit)
	}

	return query, nil, nil
}

// BuildCount constructs a COUNT query for total row count.
func (qb *QueryBuilder) BuildCount() (string, []interface{}, error) {
	if err := ValidateColumnName(qb.table); err != nil {
		return "", nil, err
	}

	query := fmt.Sprintf(`SELECT COUNT(*) FROM "%s"`, strings.ToUpper(qb.table))

	whereClause, err := qb.buildWhereInline()
	if err != nil {
		return "", nil, err
	}
	if whereClause != "" {
		query += " WHERE " + whereClause
	}

	return query, nil, nil
}

// quoteSQLString escapes and quotes a string value for inline SQL.
func quoteSQLString(s string) string {
	escaped := strings.ReplaceAll(s, "'", "''")
	return "'" + escaped + "'"
}

func (qb *QueryBuilder) buildWhereInline() (string, error) {
	if len(qb.filters) == 0 {
		return "", nil
	}

	var conditions []string

	for _, f := range qb.filters {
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
		case OpLike:
			conditions = append(conditions, fmt.Sprintf("%s LIKE %s", quotedCol, quoteSQLString(f.Value)))
		case OpIlike:
			conditions = append(conditions, fmt.Sprintf("UPPER(%s) LIKE UPPER(%s)", quotedCol, quoteSQLString(f.Value)))
		case OpIn:
			vals := make([]string, len(f.Values))
			for i, v := range f.Values {
				vals[i] = quoteSQLString(v)
			}
			conditions = append(conditions, fmt.Sprintf("%s IN (%s)", quotedCol, strings.Join(vals, ", ")))
		case OpIs:
			switch strings.ToLower(f.Value) {
			case "null":
				conditions = append(conditions, fmt.Sprintf("%s IS NULL", quotedCol))
			case "true":
				conditions = append(conditions, fmt.Sprintf("%s IS TRUE", quotedCol))
			case "false":
				conditions = append(conditions, fmt.Sprintf("%s IS FALSE", quotedCol))
			default:
				conditions = append(conditions, fmt.Sprintf("%s IS NULL", quotedCol))
			}
		}
	}

	return strings.Join(conditions, " AND "), nil
}
