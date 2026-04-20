package query

import (
	"testing"
)

func TestBuildInsert(t *testing.T) {
	wb := NewWriteBuilder("customers").
		SetColumns([]string{"id", "name", "country"}, []interface{}{1, "Test Corp", "US"})

	sql, err := wb.BuildInsert()
	if err != nil {
		t.Fatalf("BuildInsert failed: %v", err)
	}

	expected := `INSERT INTO "CUSTOMERS" ("ID", "NAME", "COUNTRY") VALUES (1, 'Test Corp', 'US')`
	if sql != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, sql)
	}
}

func TestBuildInsertWithNull(t *testing.T) {
	wb := NewWriteBuilder("products").
		SetColumns([]string{"id", "name", "weight_kg"}, []interface{}{1, "PowerBank", nil})

	sql, err := wb.BuildInsert()
	if err != nil {
		t.Fatalf("BuildInsert failed: %v", err)
	}

	if sql != `INSERT INTO "PRODUCTS" ("ID", "NAME", "WEIGHT_KG") VALUES (1, 'PowerBank', NULL)` {
		t.Errorf("Unexpected SQL: %s", sql)
	}
}

func TestBuildInsertEmptyColumns(t *testing.T) {
	wb := NewWriteBuilder("test")
	_, err := wb.BuildInsert()
	if err == nil {
		t.Error("Expected error for empty columns")
	}
}

func TestBuildUpdate(t *testing.T) {
	wb := NewWriteBuilder("customers").
		SetColumns([]string{"name"}, []interface{}{"Updated Corp"})

	filters := []Filter{
		{Column: "id", Operator: OpEq, Value: "1"},
	}

	sql, err := wb.BuildUpdate(filters)
	if err != nil {
		t.Fatalf("BuildUpdate failed: %v", err)
	}

	expected := `UPDATE "CUSTOMERS" SET "NAME" = 'Updated Corp' WHERE "ID" = '1'`
	if sql != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, sql)
	}
}

func TestBuildUpdateNoFilters(t *testing.T) {
	wb := NewWriteBuilder("customers").
		SetColumns([]string{"name"}, []interface{}{"test"})

	_, err := wb.BuildUpdate(nil)
	if err == nil {
		t.Error("Expected error for no filters")
	}
}

func TestBuildDelete(t *testing.T) {
	filters := []Filter{
		{Column: "id", Operator: OpEq, Value: "100"},
	}

	sql, err := BuildDelete("customers", filters)
	if err != nil {
		t.Fatalf("BuildDelete failed: %v", err)
	}

	expected := `DELETE FROM "CUSTOMERS" WHERE "ID" = '100'`
	if sql != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, sql)
	}
}

func TestBuildDeleteNoFilters(t *testing.T) {
	_, err := BuildDelete("customers", nil)
	if err == nil {
		t.Error("Expected error for no filters")
	}
}

func TestFormatValue(t *testing.T) {
	tests := []struct {
		input    interface{}
		expected string
	}{
		{nil, "NULL"},
		{"hello", "'hello'"},
		{42, "42"},
		{int64(100), "100"},
		{3.14, "3.140000"},
		{true, "1"},
		{false, "0"},
		{"it's", "'it''s'"}, // SQL injection escape
	}

	for _, tt := range tests {
		result := FormatValue(tt.input)
		if result != tt.expected {
			t.Errorf("FormatValue(%v) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestBuildInsertSQLInjection(t *testing.T) {
	wb := NewWriteBuilder("customers").
		SetColumns([]string{"name"}, []interface{}{"Robert'); DROP TABLE customers; --"})

	sql, err := wb.BuildInsert()
	if err != nil {
		t.Fatalf("BuildInsert failed: %v", err)
	}

	// The single quotes should be escaped
	if sql != `INSERT INTO "CUSTOMERS" ("NAME") VALUES ('Robert''); DROP TABLE customers; --')` {
		t.Errorf("SQL injection not properly escaped: %s", sql)
	}
}

func TestBuildInsertInvalidTableName(t *testing.T) {
	wb := NewWriteBuilder("drop table").
		SetColumns([]string{"id"}, []interface{}{1})

	_, err := wb.BuildInsert()
	if err == nil {
		t.Error("Expected error for invalid table name")
	}
}

func TestBuildInsertInvalidColumnName(t *testing.T) {
	wb := NewWriteBuilder("customers").
		SetColumns([]string{"id; DROP TABLE"}, []interface{}{1})

	_, err := wb.BuildInsert()
	if err == nil {
		t.Error("Expected error for invalid column name")
	}
}
