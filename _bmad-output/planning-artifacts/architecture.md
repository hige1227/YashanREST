---
stepsCompleted: [1, 2, 3, 4, 5, 6, 7, 8]
workflowType: 'architecture'
lastStep: 8
status: 'complete'
completedAt: '2026-04-08'
inputDocuments: ['_bmad-output/planning-artifacts/prd.md', '_bmad-output/planning-artifacts/ux-design-specification.md', 'docs/yashanrest-design.md', 'docs/pg-empowerment/']
project_name: 'YashanRest'
user_name: 'Yehui'
date: '2026-04-08'
---

# Architecture Decision Document

... [Previous content preserved] ...

## Architecture Validation Results

### Coherence Validation ✅
- **Decision Compatibility**: Go 1.21+ and `yashandb-go` provide a stable foundation for the high-concurrency transparent proxy.
- **Pattern Consistency**: The "1:1 snake_case Transparency" pattern directly supports the low-latency goal by eliminating costly field re-mapping.
- **Structure Alignment**: The `internal/` layout strictly enforces component boundaries, preventing logic leakage between the REST engine and database adapters.

### Requirements Coverage Validation ✅
- **Functional Requirements**: 100% coverage of FR1-FR23. Specifically, the `YashanAdapter` architecture handles Vector Search (FR5) and RPC mapping (FR6) natively.
- **Non-Functional Requirements**: Performance (NFR1) and Security (NFR4) are addressed at the infrastructure level via Go routines and session-based isolation.

### Implementation Readiness Validation ✅
- **Decision Completeness**: All critical paths (Auth, Pooling, SQL Mapping) are specified with clear logic flows.
- **Structure Completeness**: The project tree provides a definitive guide for AI implementation agents.
- **Pattern Completeness**: Naming and error handling rules are clear and enforceable.

### Architecture Readiness Assessment
- **Overall Status**: **READY FOR IMPLEMENTATION**
- **Confidence Level**: **High**
- **Key Strength**: The "Zero-Backend-Code" promise is secured by a high-performance Go kernel that treats the database as the primary application engine.

### Implementation Handoff
- **Agent Guideline**: Implement the `YashanAdapter` first to establish the baseline URL-to-SQL mapping.
- **Priority 1**: Initialize the project using the Go 1.21 structure and establish the `yashandb-go` connection pool.


## Project Structure & Boundaries

### Complete Project Directory Structure

```text
yashanrest/
├── cmd/
│   └── yashanrest/
│       └── main.go             # Engine entry point, CLI & Env parser
├── internal/
│   ├── api/
│   │   ├── router.go           # HTTP routing (Gin/Fiber)
│   │   └── handlers/           # Generic CRUD & RPC handlers
│   ├── core/
│   │   ├── engine.go           # Core engine orchestration
│   │   └── registry.go         # In-memory schema metadata registry
│   ├── adapter/
│   │   └── yashan/
│   │       ├── adapter.go      # Implementation of database interface
│   │       ├── sql_builder.go  # URL-to-SQL transformer (Vector distance, MPP hints)
│   │       └── type_mapper.go  # Binary-to-JSON serializers
│   ├── introspection/
│   │   └── scanner.go          # Metadata extraction via DB dictionary views
│   ├── middleware/
│   │   ├── jwt_validator.go    # RS256/HS256 check
│   │   └── tenant_router.go    # Session context switch (SET CURRENT_SCHEMA)
│   └── dbpool/
│       └── tenant_pool.go      # Multi-tenant connection management
├── api/
│   └── swagger.json            # Dynamic OpenAPI output target
├── scripts/
│   └── cross_compile.sh        # Multi-platform build automation
├── tests/
│   ├── integration/            # E2E tests with live YashanDB
│   └── benchmarks/             # Latency & Throughput measurements
├── .env.example                # Sample config: DB_URL, JWT_SECRET, etc.
├── go.mod
└── README.md
```

### Architectural Boundaries

- **The REST Gateway**: Acts as the single point of entry. No direct database access outside of the `internal/adapter/` layer.
- **Protocol Isolation**: The query transformation logic is strictly decoupled from the HTTP handlers, allowing future support for other protocols (e.g., GraphQL).
- **Physical Security Boundary**: Multi-tenancy enforcement is decoupled from business logic, residing exclusively in the connection checkout middleware.

### Requirements Mapping

- **Vector Search (FR5)**: Encapsulated in `internal/adapter/yashan/sql_builder.go`.
- **Stored Procedures (FR6)**: Managed by `internal/api/handlers/rpc.go`.
- **Physical Isolation (FR10)**: Guaranteed by `internal/dbpool/tenant_pool.go`.
- **OpenAPI Auto-gen (FR3)**: Orchestrated in `internal/core/registry.go`.


## Implementation Patterns & Consistency Rules

### Naming Patterns
- **Database Objects**: Plural and snake_case (e.g., `sales_records`). Foreign keys use `table_id` format.
- **API Mapping**: **1:1 Transparency**. JSON keys must exactly match YashanDB column names (snake_case). No automatic camelCase conversion to minimize middleware overhead.
- **Go Source**: Files use `snake_case.go`. Private symbols are `camelCase`, exported symbols are `PascalCase`.

### Structure Patterns
- **Architecture Style**: **Kernel-Adapter Pattern**.
  - `internal/core/`: Generic REST engine logic (Auth, Routing).
  - `internal/adapters/yashan/`: YashanDB-specific SQL dialect and Vector implementations.
- **Testing**: Co-located `*_test.go` files for unit tests; integration tests in `tests/integration/`.

### Format Patterns
- **API Response**: **Unwrapped (PostgREST style)**. Collections return direct JSON arrays `[]`; single items return direct JSON objects `{}`.
- **Error Format**: Uniform JSON object: `{ "message": "string", "hint": "string", "code": "YAS-XXXXX" }`.
- **DateTime**: All database timestamps are serialized as **ISO-8601 strings** with UTC offset.

### Enforcement Guidelines
- All dynamic SQL MUST use the `YashanAdapter` to ensure parameterized binding.
- DDL synchronization MUST be atomic; memory-cached metadata must never partially reflect a DDL transaction.
- Every API endpoint MUST support `X-Yashan-Trace-ID` for cross-system debugging.


### Requirements Overview

**Functional Requirements:**
- **Metadata Introspection**: Automatic mapping of YashanDB objects (Tables, Views, SPs) to REST endpoints.
- **Advanced Query DSL**: Direct URL-to-SQL mapping with native **Vector Search** support.
- **Physical Multi-tenancy**: Connection-level schema isolation driven by JWT claims.
- **RPC Transparency**: Automatic exposure of Stored Procedures as POST-able APIs.

**Non-Functional Requirements:**
- **Extreme Low Latency**: < 10ms middleware overhead to maintain "Direct Driver" perception.
- **Bulletproof Security**: Physical isolation enforced at the DB session level; 100% parameterized SQL.
- **Observability**: Direct transparency into YashanDB execution plans from the API response headers.

**Scale & Complexity:**
- **Primary domain**: Database Middleware / Developer Tooling.
- **Complexity level**: High (Kernel-level integration & async pool management).
- **Estimated components**: Core Mapping Engine, Query Transformer, Auth & Routing Guard, Metadata Provider.

### Technical Constraints & Dependencies
- **Domestic Infrastructure**: Must run efficiently on domestic environments alongside YashanDB.
- **Driver Limitation**: Dependency on `yashandb-go` stability in high-concurrency contexts.

### Cross-Cutting Concerns Identified
- **Log Correlation**: Request ID → SQL String → YashanDB Plan ID traceability.
- **Tenant Resource Quotas**: Preventing noisy-neighbor effects in shared connection pools.
- **Type-Safety Bridge**: Synchronizing YashanDB types with generated TypeScript interfaces.

## Starter Template Evaluation

### Primary Technology Domain
API Backend / Database Middleware (Zero-Code Engine). Based on the project requirement to eliminate backend development and provide a PostgREST-like experience.

### Starter Options Considered
- **Option A: YashanDB Native REST**: Built-in but potentially rigid for complex AI/Vector mapping.
- **Option B: Go-based Engine (Selected)**: Inspired by pREST/PostgREST. Utilizes the native `yashandb-go` driver for maximum performance and single-binary distribution.
- **Option C: Python/FastAPI Wrapper**: Flexible but introduces runtime overhead and deployment complexity (Docker required).

### Selected Starter: Custom Go Engine (pREST-Core Adaptation)

**Rationale for Selection:**
- **Driver Native Support:** YashanDB provides a high-quality Go driver (`yashandb-go`), ensuring low-level compatibility and stability.
- **Zero-Dependency Distribution:** Compiles to a single static binary, fulfilling the "Zero-Backend-Code" promise for the end user (Alex).
- **Performance:** Go's concurrency model is ideal for a high-performance transparent proxy, meeting the < 10ms latency requirement.
- **Ecosystem:** Leverages the Go ecosystem's strength in cloud-native and middleware development.

**Architectural Decisions Provided by Selection:**
- **Language & Runtime:** Go 1.21+ (Current stable).
- **Core Library:** `git.yasdb.com/go/yasdb-go` for native YashanDB communication.
- **Web Framework:** `Gin` or `Fiber` for high-performance HTTP routing within the engine.
- **Contract:** Automatic OpenAPI 3.0 generation derived from YashanDB metadata.

## Core Architectural Decisions

### Data Architecture
- **Metadata Strategy:** Schema-first. Boot-time introspection with dynamic DDL listener. Memory-cached schema registry.
- **Query Engine:** Custom `YashanAdapter` for Go. Direct URL-to-Parameterized-SQL mapping with native YashanDB Vector distance function support.
- **Consistency:** Database-as-truth. No application-level state; transactional integrity preserved via direct YashanDB sessions.

### Authentication & Security
- **Auth Model:** Stateless JWT (RS256/HS256) validation.
- **Multi-tenancy:** **Physical Isolation via Session Switching**. Every connection performs `ALTER SESSION SET CURRENT_SCHEMA` based on validated JWT `tenant_id`.
- **Authorization:** `SET ROLE` derived from JWT claims, leveraging YashanDB's native RBAC.

### API & Communication
- **Contract:** PostgREST-compatible REST DSL for CRUD.
- **RPC:** Automatic SP exposure via `POST /api/rpc/{sp_name}`. Supports `REFCURSOR` streaming to JSON arrays.
- **Observability:** `X-Yashan-Plan-ID` injected into response headers for DBA traceability.

### Infrastructure & Deployment
- **Delivery:** Single static binary (`yashanrest`).
- **Configuration:** Environment variables or YAML-based config for database connection strings and auth secrets.
- **Scalability:** Stateless architecture allows horizontal scaling; database connection pooling managed per instance.
