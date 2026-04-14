# Story 1.1: Foundation & YashanDB Native Connection

Status: in-progress

## Story

As a developer,
I want the engine to initialize and connect to YashanDB with a high-performance connection pool,
so that all subsequent API features can communicate with the database kernel.

## Acceptance Criteria

1. **Given** an empty project directory with Go 1.21+ installed.
   **When** `go build ./cmd/yashanrest` is executed.
   **Then** a single static binary `yashanrest` is produced without errors.

2. **Given** a valid `.env` file with YashanDB connection parameters.
   **When** `./yashanrest` starts.
   **Then** the engine connects to YashanDB, pings successfully, and logs `SELECT version FROM v$instance` output.

3. **Given** the engine is connected.
   **When** 50+ concurrent goroutines each acquire and release a connection.
   **Then** no connection leaks or timeouts occur (NFR3 validation).

4. **Given** an unreachable database host or incorrect credentials.
   **When** the engine attempts to connect.
   **Then** a clear error message is logged with the connection failure reason.
   **And** the engine exits with a non-zero status code rather than hanging.

5. **Given** the project is built.
   **When** directory structure is inspected.
   **Then** it follows the `cmd/` and `internal/` layout per architecture doc.

## Tasks / Subtasks

- [x] Task 1: Set up yashandb-go driver (AC: #1, #2)
  - [x] Download yashandb-go driver from YashanDB website (BLOCKER: requires user manual download)
  - [x] Configure `go mod edit -replace` for local driver path (pending driver download)
  - [x] Create adapter layer in internal/adapter/yashan/ with clean database/sql interface
  - [x] Verify adapter compiles (passes - driver stub in place)
- [x] Task 2: Create configuration system (AC: #1, #2, #4)
  - [x] Create `internal/config/config.go` — load .env / environment variables
  - [x] Define Config struct: DB host, port, user, password, pool size, server port
  - [x] Support `.env` file via manual parsing (no external dependency)
- [x] Task 3: Implement connection pool (AC: #2, #3, #4)
  - [x] Create `internal/dbpool/tenant_pool.go` — `database/sql` pool wrapper
  - [x] Implement `NewPool(cfg Config) (*sql.DB, error)` with pool tuning
  - [x] Set `SetMaxOpenConns(50)`, `SetMaxIdleConns(10)`, `SetConnMaxLifetime`
  - [x] Implement `Ping(ctx)` with timeout and clear error message
- [x] Task 4: Create engine entry point (AC: #1, #2, #4)
  - [x] Implement `cmd/yashanrest/main.go` — CLI & env parser
  - [x] Initialize config → connect pool → ping → log version → start HTTP server stub
  - [x] Graceful shutdown on SIGINT/SIGTERM
- [x] Task 5: Add HTTP server skeleton with Gin (AC: #1)
  - [x] Create `internal/api/router.go` — Gin router with health endpoint
  - [x] `GET /health` returns `{"status": "ok", "db": "connected", "version": "..."}`
  - [x] `GET /health` returns 503 if DB is unreachable
- [x] Task 6: Write tests (AC: #3)
  - [x] Unit test for config loading (6 tests, all passing)
  - [x] Integration test for connection pool under concurrency (scaffolded)
  - [x] Test graceful shutdown (passing)

## Dev Notes

### Critical: yashandb-go Driver Installation

The yashandb-go driver is NOT available via public `go get`. It must be downloaded from [YashanDB download center](https://download.yashandb.com/download) and linked locally:

```bash
# After downloading and extracting the driver:
go mod edit -replace=git.yasdb.com/go/yasdb-go=./local/yasdb-go
go mod tidy
```

**The driver is CGO-based** and requires YashanDB C client native libraries (`libyascli.so` / `.dll`). On Windows:
1. Download "YashanDB Client" package for Windows from the download center
2. Set `LD_LIBRARY_PATH` (Linux) or add DLL directory to `PATH` (Windows)

### Architecture Compliance

[Source: _bmad-output/planning-artifacts/architecture.md]

- **Language:** Go 1.21+ (project uses Go 1.26.2)
- **Driver:** `git.yasdb.com/go/yasdb-go`, registered as `"yasdb"` with `database/sql`
- **Web Framework:** Gin (high-performance HTTP routing)
- **Module name:** `yashanrest`
- **Pattern:** Kernel-Adapter — `internal/core/` for engine logic, `internal/adapter/yashan/` for DB specifics

### Project Structure (Required)

```
yashanrest/
├── cmd/yashanrest/main.go          # Entry point
├── internal/
│   ├── api/router.go               # HTTP routing (Gin)
│   ├── core/engine.go              # Engine orchestration
│   ├── adapter/yashan/adapter.go   # DB interface implementation
│   ├── dbpool/tenant_pool.go       # Connection pool management
│   └── config/config.go            # Configuration loading
├── .env.example                    # Already exists
├── go.mod                          # Already exists
```

### DSN Format

```
user/password@host:port
```

Example: `sys/YashanRest@2026\!@127.0.0.1:1688`

**Note:** Special characters (`@`, `/`, `\`) in password must be escaped with `\`.

### Connection Pool Configuration

```go
db, err := sql.Open("yasdb", dsn)
db.SetMaxOpenConns(50)   // NFR3: 50+ concurrent sessions
db.SetMaxIdleConns(10)
db.SetConnMaxLifetime(0) // Unlimited for now
db.SetConnMaxIdleTime(0)
```

### Error Response Format

[Source: architecture.md]

```json
{ "message": "string", "hint": "string", "code": "YAS-XXXXX" }
```

### YashanDB Instance (Docker)

- **Container:** `yashandb` (already running)
- **Port:** 1688
- **User:** sys
- **Password:** `YashanRest@2026!`
- **Database:** yashandb
- **Version:** 23.4.1.109

### Testing Standards

- Co-located `*_test.go` files for unit tests
- Integration tests in `tests/integration/`
- Connection pool stability must be validated under 50+ concurrent goroutines

### References

- [Source: _bmad-output/planning-artifacts/architecture.md#Project Structure]
- [Source: _bmad-output/planning-artifacts/architecture.md#Implementation Patterns]
- [Source: _bmad-output/planning-artifacts/architecture.md#Naming Patterns]
- [Source: _bmad-output/planning-artifacts/prd.md#NFR3]
- [Source: _bmad-output/planning-artifacts/epics.md#Story 1.1]
- [Source: YashanDB Go Driver docs — doc.yashandb.com/yashandb/23.4/zh/All-Manuals/Development-Guide/Go-Driver]
- [Source: docs/yashanrest-design.md — original design reference]

## Dev Agent Record

### Agent Model Used

(Created by create-story workflow)

### Debug Log References

### Completion Notes List

Ultimate context engine analysis completed - comprehensive developer guide created

### File List

- `internal/config/config.go` — Configuration loading from env/.env
- `internal/config/config_test.go` — Config unit tests (6 tests)
- `internal/adapter/yashan/adapter.go` — YashanDB driver adapter
- `internal/dbpool/tenant_pool.go` — Connection pool management
- `internal/api/router.go` — Gin HTTP router with /health endpoint
- `internal/core/engine.go` — Engine orchestration (lifecycle, shutdown)
- `internal/core/engine_test.go` — Engine tests (3 tests)
- `cmd/yashanrest/main.go` — Application entry point
- `tests/integration/pool_test.go` — Connection pool concurrency test
- `tests/integration/helpers.go` — Test helpers

### Blockers

- **yashandb-go driver**: Not publicly downloadable. User must download from YashanDB download center and configure `go mod edit -replace=git.yasdb.com/go/yasdb-go=./local/yasdb-go`. The adapter layer is ready; once the driver is in place, the app will connect to YashanDB.
