package introspection

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Scanner queries YashanDB data dictionary views to discover schema metadata.
type Scanner struct {
	db *sql.DB
}

// NewScanner creates a scanner for the given database connection.
func NewScanner(db *sql.DB) *Scanner {
	return &Scanner{db: db}
}

// ScanAll discovers all accessible tables, views, and their columns.
func (s *Scanner) ScanAll(ctx context.Context) (*SchemaRegistry, error) {
	registry := &SchemaRegistry{
		Tables: make(map[string]TableInfo),
	}

	// Discover tables
	tables, err := s.scanTables(ctx)
	if err != nil {
		return nil, fmt.Errorf("scanning tables: %w", err)
	}

	// Discover views
	views, err := s.scanViews(ctx)
	if err != nil {
		return nil, fmt.Errorf("scanning views: %w", err)
	}

	// Merge tables and views
	for name, t := range tables {
		registry.Tables[name] = t
	}
	for name, v := range views {
		registry.Tables[name] = v
	}

	// Discover columns for all objects
	for name := range registry.Tables {
		columns, err := s.scanColumns(ctx, name)
		if err != nil {
			return nil, fmt.Errorf("scanning columns for %s: %w", name, err)
		}
		info := registry.Tables[name]
		info.Columns = columns
		registry.Tables[name] = info
	}

	// Mark primary keys
	pkColumns, err := s.scanPrimaryKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("scanning primary keys: %w", err)
	}
	for tableName, colNames := range pkColumns {
		info, ok := registry.Tables[tableName]
		if !ok {
			continue
		}
		for _, colName := range colNames {
			if col, exists := info.Columns[colName]; exists {
				col.IsPK = true
				info.Columns[colName] = col
			}
		}
		registry.Tables[tableName] = info
	}

	return registry, nil
}

func (s *Scanner) scanTables(ctx context.Context) (map[string]TableInfo, error) {
	query := `SELECT t.TABLE_NAME, c.COMMENTS FROM USER_TABLES t LEFT JOIN USER_TAB_COMMENTS c ON t.TABLE_NAME = c.TABLE_NAME`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tables := make(map[string]TableInfo)
	for rows.Next() {
		var name string
		var comment sql.NullString
		if err := rows.Scan(&name, &comment); err != nil {
			return nil, err
		}
		tables[strings.ToLower(name)] = TableInfo{
			Name:    strings.ToLower(name),
			Type:    "table",
			Columns: make(map[string]ColumnInfo),
			Comment: comment.String,
		}
	}
	return tables, rows.Err()
}

func (s *Scanner) scanViews(ctx context.Context) (map[string]TableInfo, error) {
	query := `SELECT VIEW_NAME FROM USER_VIEWS`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	views := make(map[string]TableInfo)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		views[strings.ToLower(name)] = TableInfo{
			Name:    strings.ToLower(name),
			Type:    "view",
			Columns: make(map[string]ColumnInfo),
		}
	}
	return views, rows.Err()
}

func (s *Scanner) scanColumns(ctx context.Context, tableName string) (map[string]ColumnInfo, error) {
	upperName := strings.ToUpper(tableName)
	query := fmt.Sprintf(`SELECT COLUMN_NAME, DATA_TYPE, DATA_LENGTH, DATA_PRECISION, DATA_SCALE, NULLABLE, COLUMN_ID
		FROM USER_TAB_COLUMNS WHERE TABLE_NAME = '%s' ORDER BY COLUMN_ID`, upperName)
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	columns := make(map[string]ColumnInfo)
	for rows.Next() {
		var colName, dataType, nullable string
		var colID int
		var dataLen, dataPrec, dataScale sql.NullInt64

		if err := rows.Scan(&colName, &dataType, &dataLen, &dataPrec, &dataScale, &nullable, &colID); err != nil {
			return nil, err
		}

		col := ColumnInfo{
			Name:      strings.ToLower(colName),
			DataType:  dataType,
			Nullable:  nullable == "Y",
			Position:  colID,
			GoType:    mapGoType(dataType, dataPrec, dataScale),
			JSONType:  mapJSONType(dataType),
		}
		if dataLen.Valid {
			col.Length = int(dataLen.Int64)
		}
		if dataPrec.Valid {
			col.Precision = int(dataPrec.Int64)
		}
		if dataScale.Valid {
			col.Scale = int(dataScale.Int64)
		}

		columns[col.Name] = col
	}
	return columns, rows.Err()
}

func (s *Scanner) scanPrimaryKeys(ctx context.Context) (map[string][]string, error) {
	query := `SELECT cc.TABLE_NAME, cc.COLUMN_NAME
		FROM USER_CONSTRAINTS c
		JOIN USER_CONS_COLUMNS cc ON c.CONSTRAINT_NAME = cc.CONSTRAINT_NAME
		WHERE c.CONSTRAINT_TYPE = 'P'
		ORDER BY cc.POSITION`
	rows, err := s.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	pks := make(map[string][]string)
	for rows.Next() {
		var tableName, colName string
		if err := rows.Scan(&tableName, &colName); err != nil {
			return nil, err
		}
		tbl := strings.ToLower(tableName)
		pks[tbl] = append(pks[tbl], strings.ToLower(colName))
	}
	return pks, rows.Err()
}

// mapGoType converts YashanDB data types to Go types.
func mapGoType(dataType string, precision, scale sql.NullInt64) string {
	dt := strings.ToUpper(dataType)
	switch {
	case strings.Contains(dt, "CHAR"), strings.Contains(dt, "CLOB"), dt == "TEXT":
		return "string"
	case dt == "NUMBER", dt == "INTEGER", dt == "INT", dt == "BIGINT", dt == "SMALLINT":
		if scale.Valid && scale.Int64 > 0 {
			return "float64"
		}
		return "int64"
	case dt == "FLOAT", dt == "DOUBLE", dt == "REAL", strings.Contains(dt, "BINARY_DOUBLE"), strings.Contains(dt, "BINARY_FLOAT"):
		return "float64"
	case strings.Contains(dt, "DATE"), strings.Contains(dt, "TIMESTAMP"):
		return "time.Time"
	case strings.Contains(dt, "BLOB"), strings.Contains(dt, "RAW"):
		return "[]byte"
	case dt == "BOOLEAN":
		return "bool"
	default:
		return "string"
	}
}

// mapJSONType converts YashanDB data types to JSON schema types.
func mapJSONType(dataType string) string {
	dt := strings.ToUpper(dataType)
	switch {
	case strings.Contains(dt, "CHAR"), strings.Contains(dt, "CLOB"), dt == "TEXT":
		return "string"
	case dt == "NUMBER", dt == "INTEGER", dt == "INT", dt == "BIGINT", dt == "SMALLINT":
		return "integer"
	case dt == "FLOAT", dt == "DOUBLE", dt == "REAL", strings.Contains(dt, "BINARY_DOUBLE"), strings.Contains(dt, "BINARY_FLOAT"):
		return "number"
	case strings.Contains(dt, "DATE"), strings.Contains(dt, "TIMESTAMP"):
		return "string"
	case strings.Contains(dt, "BLOB"), strings.Contains(dt, "RAW"):
		return "string"
	case dt == "BOOLEAN":
		return "boolean"
	default:
		return "string"
	}
}
