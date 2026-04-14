package query

import (
	"strings"
	"testing"
)

func TestQueryBuilderBasic(t *testing.T) {
	qb := NewQueryBuilder("users")
	query, args, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `SELECT * FROM "USERS" OFFSET 0 ROWS FETCH NEXT 100 ROWS ONLY`
	if query != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, query)
	}
	if len(args) != 0 {
		t.Errorf("expected no args, got %d", len(args))
	}
}

func TestQueryBuilderWithFilters(t *testing.T) {
	qb := NewQueryBuilder("orders").
		Where([]Filter{
			{Column: "status", Operator: OpEq, Value: "PAID"},
			{Column: "amount", Operator: OpGt, Value: "500"},
		}).
		Limit(10).
		Offset(5)

	query, _, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `WHERE`) {
		t.Error("expected WHERE clause")
	}
	if !strings.Contains(query, `"STATUS" = 'PAID'`) {
		t.Errorf("expected status filter, got: %s", query)
	}
	if !strings.Contains(query, `"AMOUNT" > '500'`) {
		t.Errorf("expected amount filter, got: %s", query)
	}
	if !strings.Contains(query, "OFFSET 5 ROWS FETCH NEXT 10 ROWS ONLY") {
		t.Error("expected pagination")
	}
}

func TestQueryBuilderInOperator(t *testing.T) {
	qb := NewQueryBuilder("users").
		Where([]Filter{
			{Column: "status", Operator: OpIn, Values: []string{"active", "pending"}},
		})

	query, _, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `"STATUS" IN ('active', 'pending')`) {
		t.Errorf("expected IN clause, got: %s", query)
	}
}

func TestQueryBuilderOrderBy(t *testing.T) {
	qb := NewQueryBuilder("users").
		OrderBy([]OrderByClause{
			{Column: "name", Direction: "asc"},
			{Column: "created_at", Direction: "desc"},
		})

	query, _, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `ORDER BY "NAME" ASC, "CREATED_AT" DESC`) {
		t.Errorf("expected ORDER BY clause, got: %s", query)
	}
}

func TestQueryBuilderCount(t *testing.T) {
	qb := NewQueryBuilder("orders").
		Where([]Filter{
			{Column: "status", Operator: OpEq, Value: "PAID"},
		})

	query, _, err := qb.BuildCount()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `SELECT COUNT(*) FROM "ORDERS" WHERE "STATUS" = 'PAID'`
	if query != expected {
		t.Errorf("expected:\n%s\ngot:\n%s", expected, query)
	}
}

func TestQueryBuilderIsLiteral(t *testing.T) {
	qb := NewQueryBuilder("users").
		Where([]Filter{
			{Column: "deleted_at", Operator: OpIs, Value: "null", IsLiteral: true},
		})

	query, _, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `"DELETED_AT" IS NULL`) {
		t.Errorf("expected IS NULL, got: %s", query)
	}
}

func TestQueryBuilderColumnValidation(t *testing.T) {
	qb := NewQueryBuilder("users").
		Where([]Filter{
			{Column: "id; DROP TABLE users", Operator: OpEq, Value: "1"},
		})

	_, _, err := qb.Build()
	if err == nil {
		t.Error("expected error for SQL injection in column name")
	}
}

func TestQueryBuilderTableNameValidation(t *testing.T) {
	qb := NewQueryBuilder("users; DROP TABLE orders")
	_, _, err := qb.Build()
	if err == nil {
		t.Error("expected error for SQL injection in table name")
	}
}

func TestQueryBuilderSelectColumns(t *testing.T) {
	qb := NewQueryBuilder("users").
		Select([]string{"id", "name", "email"})

	query, _, err := qb.Build()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(query, `"ID", "NAME", "EMAIL"`) {
		t.Errorf("expected column list, got: %s", query)
	}
}
