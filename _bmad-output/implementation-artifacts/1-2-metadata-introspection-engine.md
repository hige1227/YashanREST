# Story 1.2: Metadata Introspection Engine

Status: in-progress

## Story

As a developer,
I want the system to automatically scan YashanDB schemas for tables, views, and constraints,
so that I don't have to manually define any mapping code.

## Acceptance Criteria

1. **Given** an active database connection.
   **When** the engine starts up.
   **Then** it must query YashanDB dictionary views (e.g., `USER_TABLES`, `USER_TAB_COLUMNS`, `USER_VIEWS`) to build an in-memory schema registry.
   **And** it must correctly identify primary keys and data types.

2. **Given** the schema registry is populated.
   **When** a schema change occurs (DDL).
   **Then** the engine provides a refresh mechanism to re-scan the schema.

3. **Given** multiple schemas exist.
   **When** introspection runs.
   **Then** all accessible tables and views are discovered.

4. **Given** a table with various column types.
   **When** introspection runs.
   **Then** column names, data types, nullable, and primary key status are captured.

## Tasks / Subtasks

- [x] Task 1: Define schema model types
  - [x] Create `internal/introspection/model.go` — TableInfo, ColumnInfo, SchemaRegistry types
- [x] Task 2: Implement YashanDB introspection queries
  - [x] Create `internal/introspection/scanner.go` — query USER_TABLES, USER_TAB_COLUMNS, USER_VIEWS
  - [x] Map YashanDB data types to Go types
  - [x] Identify primary keys via USER_CONSTRAINTS + USER_CONS_COLUMNS
- [x] Task 3: Implement in-memory schema registry
  - [x] Create `internal/introspection/registry.go` — thread-safe registry with refresh support
- [x] Task 4: Write tests
  - [x] Unit tests for registry operations
  - [x] Unit tests for type mapping

## Dev Notes

### YashanDB Dictionary Views

YashanDB is Oracle-compatible, so standard Oracle data dictionary views are available:
- `USER_TABLES` — tables owned by current user
- `USER_TAB_COLUMNS` — columns of owned tables
- `USER_VIEWS` — views owned by current user
- `USER_CONSTRAINTS` — constraints (PRIMARY KEY, UNIQUE, etc.)
- `USER_CONS_COLUMNS` — columns in constraints
- `ALL_TABLES` / `ALL_TAB_COLUMNS` — accessible tables/columns

### Data Type Mapping

YashanDB types to Go/JSON types:
- VARCHAR2, CHAR, CLOB → string
- NUMBER, INTEGER → int64 or float64 based on precision/scale
- DATE, TIMESTAMP → time.Time / RFC3339 string
- BLOB → []byte / base64 string
- BOOLEAN → bool

### Schema Registry Design

Thread-safe map: `map[string]TableInfo` keyed by table name.
Supports:
- `Load(ctx, db)` — full scan
- `Get(tableName)` — lookup
- `Refresh(ctx, db)` — reload
- `Tables()` — list all

## Dev Agent Record

### Agent Model Used
Claude Opus 4.6

### File List

- `internal/introspection/model.go`
- `internal/introspection/scanner.go`
- `internal/introspection/registry.go`
- `internal/introspection/registry_test.go`
