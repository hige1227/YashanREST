# Story 1.3: Automated RESTful Collection Endpoints

Status: in-progress

## Story

As a frontend developer,
I want each YashanDB table/view to be instantly reachable via a REST endpoint with auto-generated OpenAPI docs,
so that I can immediately start consuming data.

## Acceptance Criteria

1. **Given** the schema registry is populated.
   **When** a `GET /api/{table_name}` request is received.
   **Then** the engine performs a standard SELECT and returns a JSON array.

2. **Given** the schema registry is populated.
   **When** a `GET /api/{table_name}?select=col1,col2` request is received.
   **Then** only the specified columns are returned.

3. **Given** the schema registry is populated.
   **When** a `GET /api/{table_name}?limit=10&offset=5` request is received.
   **Then** paginated results are returned with total count header.

4. **Given** the schema registry has tables.
   **When** `GET /api/docs` is accessed.
   **Then** an OpenAPI 3.0 spec is served reflecting all authorized objects.

5. **Given** a non-existent table name.
   **When** `GET /api/nonexistent` is requested.
   **Then** a 404 response is returned with error format.

## Tasks

- [x] Task 1: Implement collection handler
  - [x] Create `internal/api/collection.go` — GET /api/{table} handler
  - [x] Dynamic SELECT generation from schema registry
  - [x] Column selection via `select` parameter
  - [x] Pagination via `limit`/`offset` parameters
- [x] Task 2: Implement OpenAPI generator
  - [x] Create `internal/api/openapi.go` — auto-generate OpenAPI 3.0 spec
  - [x] Map YashanDB types to OpenAPI schema types
- [x] Task 3: Wire routes and registry
  - [x] Update router.go to register collection routes from registry
  - [x] Add schema registry to engine initialization
- [x] Task 4: Write tests
  - [x] Test collection handler logic
  - [x] Test OpenAPI generation

## Dev Notes

### Architecture

- Collection handler uses schema registry to validate table names
- SQL queries are parameterized (NFR4)
- Response headers include Content-Range for pagination

### Error Format

```json
{ "message": "Table not found", "hint": "Check available tables via /api/docs", "code": "YAS-API001" }
```

## Dev Agent Record

### File List

- `internal/api/collection.go`
- `internal/api/collection_test.go`
- `internal/api/openapi.go`
- `internal/api/openapi_test.go`
