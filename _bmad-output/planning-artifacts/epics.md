---
stepsCompleted: [1, 2, 3]
inputDocuments: ['_bmad-output/planning-artifacts/prd.md', '_bmad-output/planning-artifacts/architecture.md', '_bmad-output/planning-artifacts/ux-design-specification.md']
workflowType: 'epics'
---

# YashanRest - Epic Breakdown

## Overview

This document provides the complete epic and story breakdown for YashanRest, decomposing the requirements from the PRD, UX Design, and Architecture requirements into implementable stories.

## Requirements Inventory

### Functional Requirements

FR1: Auto-discover Tables, Views, and Stored Procedures in authorized schemas.
FR2: 1:1 mapping of objects to RESTful collection endpoints.
FR3: Expose schema metadata via real-time OpenAPI 3.0 documentation.
FR4: Support URL parameters for Filtering (eq, gt, in), Pagination, and Selection (PostgREST style).
FR5: Native Vector Search adapter: Map URL params to YashanDB vector distance operators.
FR6: Map Stored Procedures to POST /api/rpc/{name} endpoints.
FR7: Automatically serialize SP output (including RefCursors) to JSON.
FR8: Stateless JWT Verification (RS256/HS256).
FR9: Dynamic Role Switching: Execute requests using SET ROLE derived from JWT claims.
FR10: Physical Routing: Switch schema/connection based on JWT tenant_id (SET CURRENT_SCHEMA).

### NonFunctional Requirements

NFR1: Middleware overhead < 10ms (excluding DB time).
NFR2: Support Streaming Responses for large datasets to prevent OOM.
NFR3: Stable connection pooling for 50+ concurrent sessions.
NFR4: 100% Parameterized queries; zero string concatenation for SQL.
NFR5: Full compatibility with `yashandb-go` stable drivers.

### Additional Requirements

- Single static binary (yashanrest) built with Go 1.21+.
- Kernel-Adapter Architecture: internal/core for REST logic, internal/adapter/yashan for DB specific.
- Tenant-Aware Connection Pool: Force session switching upon checkout.
- Observability: Inject X-Yashan-Plan-ID into response headers for DBA traceability.

### UX Design Requirements

UX-DR1: 60/40 Split-pane "Smart Mirror" layout (60% SQL, 40% API).
UX-DR2: Yashan Intelligence Panel for native execution plan visualization.
UX-DR3: Seamless DDL Sync: Instant UI reflection upon database changes.
UX-DR4: Visual Theme: Cyber Cyan Modern Dark Mode.
UX-DR5: Typography: Mandatory use of JetBrains Mono for monospace content.

### FR Coverage Map

FR1: Epic 1 - Auto-discovery of database objects.
FR2: Epic 1 - Automated 1:1 RESTful endpoint mapping.
FR3: Epic 1 - Real-time OpenAPI metadata generation.
FR4: Epic 2 - PostgREST-compatible URL filtering and pagination.
FR5: Epic 2 - Native YashanDB Vector Search syntax adapter.
FR6: Epic 4 - Stored Procedure (RPC) to POST mapping.
FR7: Epic 4 - RefCursor and complex output serialization to JSON.
FR8: Epic 3 - Stateless JWT verification logic.
FR9: Epic 3 - Database role switching via SET ROLE.
FR10: Epic 3 - Physical multi-tenancy via schema routing.

## Epic List

### Epic 1: Core Engine & Automated API Mapping
Initial setup of the Go-based engine kernel and automated exposure of YashanDB tables and views as REST collections.
**FRs covered:** FR1, FR2, FR3.

### Epic 2: Advanced Querying & AI Vector Search
Implementation of the comprehensive query DSL and deep integration with YashanDB's native vector similarity search.
**FRs covered:** FR4, FR5.

### Epic 3: Secure Physical Multi-tenancy & Identity
Implementation of JWT-driven physical isolation at the database session level and dynamic permission enforcement.
**FRs covered:** FR8, FR9, FR10.

### Epic 4: Database Logic Transparency & RPC
Extending the engine to support Stored Procedure calls and providing kernel-level execution feedback to the API layer.
**FRs covered:** FR6, FR7.

### Epic 5: "Smart Mirror" Developer Console
Building the interactive developer dashboard for 1:1 SQL-to-API visualization and rapid prototyping.
**UX Design Requirements covered:** UX-DR1, UX-DR2, UX-DR3, UX-DR4, UX-DR5.

## Epic 1: Core Engine & Automated API Mapping
Goal: Initial setup of the Go-based engine kernel and automated exposure of YashanDB tables and views as REST collections.

### Story 1.1: Foundation & YashanDB Native Connection
As a developer,
I want the engine to initialize and connect to YashanDB with a high-performance connection pool,
So that all subsequent API features can communicate with the database kernel.

**Acceptance Criteria:**
- **Given** an empty project directory.
- **When** the Go 1.21 environment is initialized and `git.yasdb.com/go/yasdb-go` is integrated.
- **Then** the engine can successfully ping YashanDB and execute `SELECT version FROM v$instance`.
- **And** the project follows the `cmd/` and `internal/` directory structure.
- **NFR3 Validation:** The connection pool must maintain stability under 50+ concurrent sessions without connection leaks or timeouts.
- **Given** an unreachable database host or incorrect credentials.
- **When** the engine attempts to connect.
- **Then** a clear error message is logged with the connection failure reason.
- **And** the engine exits with a non-zero status code rather than hanging.

### Story 1.2: Metadata Introspection Engine
As a developer,
I want the system to automatically scan YashanDB schemas for tables, views, and constraints,
So that I don't have to manually define any mapping code.

**Acceptance Criteria:**
- **Given** an active database connection.
- **When** the engine starts up.
- **Then** it must query YashanDB dictionary views (e.g., `USER_TABLES`, `USER_TAB_COLUMNS`, `USER_VIEWS`) to build an in-memory schema registry.
- **And** it must correctly identify primary keys and data types.
- **Note:** Stored Procedure introspection is deferred to Epic 4 (Story 4.1) where SP-specific metadata is loaded for RPC endpoint generation.

### Story 1.3: Automated RESTful Collection Endpoints
As a frontend developer,
I want each YashanDB table/view to be instantly reachable via a REST endpoint with auto-generated OpenAPI docs,
So that I can immediately start consuming data.

**Acceptance Criteria:**
- **Given** the schema registry is populated.
- **When** a `GET /api/{table_name}` request is received.
- **Then** the engine performs a standard SELECT and returns a JSON array.
- **And** an OpenAPI 3.0 spec is served at `/api/docs` reflecting all authorized objects.

## Epic 2: Advanced Querying & AI Vector Search
Goal: Implementation of the comprehensive query DSL and deep integration with YashanDB's native vector similarity search.

### Story 2.1: PostgREST-style Filtering & Pagination
As a frontend developer,
I want to use complex filters and pagination directly in the URL,
So that I can retrieve specific datasets without writing backend logic.

**Acceptance Criteria:**
- **When** a request like `GET /api/orders?status=eq.PAID&amount=gt.500&limit=10` is made.
- **Then** the engine generates a parameterized SQL statement with the corresponding WHERE clause.
- **And** the response headers include total count information for pagination.
- **NFR4 Validation:** The generated SQL must be 100% parameterized — no string concatenation in WHERE clauses.
- **NFR2 Validation:** For large result sets (> 1000 rows), the engine must stream the response to prevent OOM.

### Story 2.2: Native YashanDB Vector Search Adapter
As an AI developer,
I want to perform similarity searches by passing embeddings in the URL,
So that I can leverage YashanDB's native vector engine.

**Acceptance Criteria:**
- **Given** a table with a `VECTOR` type column.
- **When** a request `GET /api/items?embedding=near.[0.1,0.2...]&limit=5` is received.
- **Then** the adapter maps this to the YashanDB distance operator `<=>`.
- **And** results are returned ordered by similarity distance.
- **NFR1 Validation:** Middleware overhead for vector search requests must remain < 10ms (excluding database execution time).

## Epic 3: Secure Physical Multi-tenancy & Identity
Goal: Implementation of JWT-driven physical isolation at the database session level and dynamic permission enforcement.

### Story 3.1: Stateless JWT Verification Middleware
As a security architect,
I want the engine to validate external JWTs and extract tenant/role claims,
So that identity is strictly verified before reaching the database.

**Acceptance Criteria:**
- **Given** a public key configured in the engine.
- **When** a valid Authorization header with RS256/HS256 JWT is provided.
- **Then** the engine verifies the signature and extracts `tenant_id` and `role`.
- **Given** a request with no Authorization header.
- **When** the JWT middleware processes the request.
- **Then** a `401 Unauthorized` response is returned with error body `{ "message": "Missing authorization token", "code": "YAS-AUTH001" }`.
- **Given** a request with an expired or invalid JWT.
- **When** the JWT middleware processes the request.
- **Then** a `401 Unauthorized` response is returned with error body `{ "message": "Invalid or expired token", "code": "YAS-AUTH002" }`.

### Story 3.2: Connection-Level Physical Schema Routing
As a tenant administrator,
I want my requests to execute within my physically isolated schema,
So that data leakage is impossible.

**Acceptance Criteria:**
- **Given** a validated `tenant_id` from the JWT.
- **When** a connection is retrieved from the pool.
- **Then** the middleware executes `ALTER SESSION SET CURRENT_SCHEMA = {tenant_schema}` before the main query.
- **And** the database role is switched using `SET ROLE {role}`.

## Epic 4: Database Logic Transparency & RPC
Goal: Extending the engine to support Stored Procedure calls and providing kernel-level execution feedback.

### Story 4.1: Stored Procedure (RPC) to POST Mapping
As a developer,
I want to call complex database logic via a POST endpoint,
So that I can execute multi-step transactions with zero backend code.

**Acceptance Criteria:**
- **When** a `POST /api/rpc/{sp_name}` is called with a JSON body.
- **Then** the engine maps JSON keys to SP input parameters.
- **And** SP outputs (including RefCursors) are returned as structured JSON.
- **When** a `POST /api/rpc/{sp_name}` is called for a non-existent SP.
- **Then** a `404 Not Found` response is returned with error body `{ "message": "Stored procedure not found", "hint": "Check procedure name and schema permissions", "code": "YAS-RPC001" }`.
- **When** a `POST /api/rpc/{sp_name}` is called with mismatched parameters.
- **Then** a `400 Bad Request` response is returned indicating which parameters are missing or invalid.

### Story 4.2: Execution Plan Traceability
As a DBA,
I want to see the YashanDB Plan ID for every API request,
So that I can optimize performance through the REST layer.

**Acceptance Criteria:**
- **When** any successful query is executed via the API.
- **Then** the engine captures the YashanDB Plan ID and includes it in the `X-Yashan-Plan-ID` response header.
- **When** a query fails and returns an error.
- **Then** the `X-Yashan-Plan-ID` header is still included if a plan was generated, enabling post-mortem analysis.

## Epic 5: "Smart Mirror" Developer Console
Goal: Building the interactive developer dashboard for 1:1 SQL-to-API visualization.

### Story 5.1: Console Shell & Layout Foundation
As Alex,
I want the Smart Mirror console to initialize with a responsive split-pane layout,
So that I have a professional development environment ready for database exploration.

**Acceptance Criteria:**
- **Given** a running YashanRest backend and the console web app.
- **When** the console loads in a browser (> 1280px viewport).
- **Then** the layout renders a persistent 60/40 split-screen with a collapsible sidebar for schema browsing.
- **And** the "Cyber Cyan" dark theme is applied with JetBrains Mono for all code regions.
- **And** a top-border environment indicator (Dev: Cyan, Staging: Amber, Prod: Red) is visible.
- **When** the viewport is < 768px.
- **Then** the layout switches to a single-pane "Read-Only Dashboard" mode with bottom-sheet navigation.

### Story 5.2: SQL-API Mirror Pane
As Alex,
I want a side-by-side view of my SQL definition and the resulting API contract,
So that I can prototype features with instant feedback.

**Acceptance Criteria:**
- **Given** the console shell is loaded and connected to the backend.
- **When** I select a database object from the sidebar.
- **Then** the 60% pane shows the DDL/SQL definition and the 40% pane shows the REST testing interface.
- **And** hovering over a database column highlights the corresponding JSON property in the API pane.
- **And** DDL changes are reflected in the API pane without a manual refresh (within 1s).
- **And** a "Copy as Fetch" button is available to copy the API call as a JavaScript fetch snippet.

### Story 5.3: Yashan Intelligence Panel
As David (DBA),
I want to see kernel-level execution metrics alongside API responses,
So that I can optimize performance directly from the developer console.

**Acceptance Criteria:**
- **Given** an API request has been executed from the console.
- **When** the response is displayed.
- **Then** the Yashan Intelligence Panel shows the YashanDB Plan ID (from `X-Yashan-Plan-ID` header).
- **And** execution time is color-coded (Green < 100ms, Amber > 500ms).
- **And** the panel uses high-density monospace typography.
- **When** an error occurs.
- **Then** the panel displays a `<ErrorCodeCard>` with the YAS-XXXXX code and a "Search in Docs" link.

### Story 5.4: Vector Simulator & Identity Switcher
As Alex,
I want to test vector similarity queries and switch between JWT roles without leaving the console,
So that I can rapidly prototype AI features and verify security isolation.

**Acceptance Criteria:**
- **Given** a table with a VECTOR type column exists.
- **When** I use the Vector Simulator module.
- **Then** I can input embedding arrays or select sample presets.
- **And** the console constructs the correct `near.[...]` URL parameter and displays ranked similarity results.
- **Given** the Identity Switcher is available.
- **When** I toggle the Identity Mocking control.
- **Then** the console simulates requests with different JWT claims (tenant_id, role).
- **And** a visual indicator shows the active Physical Schema target for the current mock session.
