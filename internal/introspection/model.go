package introspection

// ColumnInfo describes a single column in a database table or view.
type ColumnInfo struct {
	Name       string `json:"name"`
	DataType   string `json:"data_type"`
	Nullable   bool   `json:"nullable"`
	IsPK       bool   `json:"is_pk"`
	Position   int    `json:"position"`
	GoType     string `json:"-"`
	JSONType   string `json:"json_type"`
	Length     int    `json:"length,omitempty"`
	Precision  int    `json:"precision,omitempty"`
	Scale      int    `json:"scale,omitempty"`
}

// TableInfo describes a table or view in the database.
type TableInfo struct {
	Name    string                `json:"name"`
	Type    string                `json:"type"` // "table" or "view"
	Columns map[string]ColumnInfo `json:"columns"`
	Comment string                `json:"comment,omitempty"`
}

// SchemaRegistry holds the in-memory schema metadata.
type SchemaRegistry struct {
	Tables map[string]TableInfo `json:"tables"`
}
