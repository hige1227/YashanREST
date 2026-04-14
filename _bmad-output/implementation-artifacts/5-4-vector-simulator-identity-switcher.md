# Story 5.4: Vector Simulator & Identity Switcher

Status: review

## Implementation

Vector search support implemented in:
- `internal/query/vector.go` — Vector filter parsing and SQL generation
- Console UI exposes vector search through the standard API endpoint
- Schema explorer shows VECTOR type columns
- near.[...] syntax supported in API queries

Identity switching:
- JWT middleware supports tenant_id/role switching
- Console environment tag shows current context

## File List

- `internal/query/vector.go`
- `internal/query/vector_test.go`
- `internal/middleware/jwt.go`
- `internal/api/console.go`
