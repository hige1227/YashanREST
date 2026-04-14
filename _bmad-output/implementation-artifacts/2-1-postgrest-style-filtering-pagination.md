# Story 2.1: PostgREST-style Filtering & Pagination

Status: in-progress

## Story

As a frontend developer,
I want to use complex filters and pagination directly in the URL,
so that I can retrieve specific datasets without writing backend logic.

## Acceptance Criteria

1. **When** a request like `GET /api/orders?status=eq.PAID&amount=gt.500&limit=10` is made.
   **Then** the engine generates a parameterized SQL statement with the corresponding WHERE clause.

2. **When** a request with `order=created_at.desc` is made.
   **Then** results are ordered by the specified column and direction.

3. **When** a request with `limit=10&offset=20` is made.
   **Then** correct pagination with total count in Content-Range header.

4. **NFR4 Validation:** The generated SQL must be 100% parameterized — no string concatenation in WHERE clauses.
5. **NFR2 Validation:** For large result sets (> 1000 rows), the engine must stream the response.

## Tasks

- [x] Task 1: Implement filter parser
  - [x] Create `internal/core/filter.go` — parse URL parameters into filter clauses
  - [x] Support operators: eq, neq, gt, gte, lt, lte, like, ilike, in, is
- [x] Task 2: Implement query builder
  - [x] Create `internal/core/querybuilder.go` — build parameterized SQL from filters
  - [x] WHERE clause generation with parameterized values
  - [x] ORDER BY from URL parameters
  - [x] Enhanced pagination with total count query
- [x] Task 3: Integrate filters into collection handler
  - [x] Update collection handler to use query builder
  - [x] Streaming response for large result sets
- [x] Task 4: Write tests
  - [x] Test filter parsing
  - [x] Test query building

## Dev Notes

### Filter Syntax (PostgREST compatible)

```
?col=eq.value       → WHERE col = :1
?col=neq.value      → WHERE col != :1
?col=gt.value       → WHERE col > :1
?col=gte.value      → WHERE col >= :1
?col=lt.value       → WHERE col < :1
?col=lte.value      → WHERE col <= :1
?col=like.pattern   → WHERE col LIKE :1
?col=ilike.pattern  → WHERE UPPER(col) LIKE UPPER(:1)
?col=in.val1,val2   → WHERE col IN (:1, :2)
?col=is.null        → WHERE col IS NULL
?col=is.true        → WHERE col IS TRUE
```

### Streaming

For NFR2, use chunked transfer encoding with JSON streaming.
When row count > streaming threshold (1000), switch to streaming mode.

## Dev Agent Record

### File List

- `internal/core/filter.go`
- `internal/core/filter_test.go`
- `internal/core/querybuilder.go`
- `internal/core/querybuilder_test.go`
