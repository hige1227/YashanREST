# Story 2.2: Native YashanDB Vector Search Adapter

Status: in-progress

## Story

As an AI developer,
I want to perform similarity searches by passing embeddings in the URL,
so that I can leverage YashanDB's native vector engine.

## Acceptance Criteria

1. **Given** a table with a `VECTOR` type column.
   **When** a request `GET /api/items?embedding=near.[0.1,0.2...]&limit=5` is received.
   **Then** the adapter maps this to the YashanDB distance operator `<=>`.
   **And** results are returned ordered by similarity distance.

2. **NFR1:** Middleware overhead for vector search requests must remain < 10ms.

## Tasks

- [x] Task 1: Implement vector search filter parser
  - [x] Parse `near.[0.1,0.2,...]` syntax from URL parameters
  - [x] Convert embedding string to vector literal
- [x] Task 2: Implement vector SQL adapter
  - [x] Map to YashanDB `<=>` distance operator
  - [x] Generate ORDER BY distance ASC
- [x] Task 3: Write tests
  - [x] Test vector filter parsing
  - [x] Test vector SQL generation

## Dev Notes

### YashanDB Vector Syntax

```sql
SELECT *, embedding <=> '[0.1,0.2,...]' AS distance
FROM items
WHERE embedding <=> '[0.1,0.2,...]' < 0.5
ORDER BY embedding <=> '[0.1,0.2,...]' ASC
FETCH FIRST 5 ROWS ONLY
```

## Dev Agent Record

### File List

- `internal/query/vector.go`
- `internal/query/vector_test.go`
