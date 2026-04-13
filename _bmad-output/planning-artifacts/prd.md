---
stepsCompleted: ['step-01-init', 'step-02-discovery', 'step-02b-vision', 'step-02c-executive-summary', 'step-03-success', 'step-04-journeys', 'step-05-domain', 'step-07-project-type', 'step-08-scoping', 'step-09-functional', 'step-10-nonfunctional', 'step-11-polish']
inputDocuments: ['docs/yashanrest-design.md', 'docs/pg-empowerment/']
workflowType: 'prd'
documentCounts:
  briefCount: 1
  researchCount: 0
  brainstormingCount: 0
  projectDocsCount: 1
classification:
  projectType: 'API Backend / Developer Tool'
  domain: 'Database Middleware'
  complexity: 'High'
  projectContext: 'Brownfield'
---

# Product Requirements Document - YashanRest

**Author:** Yehui  
**Date:** 2026-04-08

## Executive Summary

YashanRest is a high-performance, AI-native application engine optimized for **YashanDB**. It implements a "Zero-Backend-Code" paradigm, allowing frontend applications to directly drive database capabilities through a secure RESTful layer. By shifting business logic into database views and stored procedures, YashanRest eliminates traditional API boilerplate and maximizes data consistency.

### Core Differentiators
- **Database-Centric Logic:** Business logic resides entirely within YashanDB (Views, SPs, Functions).
- **Deep Feature Pass-through:** Native support for YashanDB **Vector Search**, physical **Multi-tenancy**, and **MPP** optimization.
- **Instant Productivity:** 1:1 mapping of database objects to production-ready REST endpoints.

## Project Classification
- **Type:** API Backend / Developer Tool (PostgREST-inspired)
- **Domain:** Database Middleware / Infrastructure
- **Complexity:** High (Kernel-level integration & SQL optimization)
- **Context:** Brownfield (Based on `yashanrest-design.md`)

## Success Criteria

### SMART Metrics
- **Velocity:** Developers can expose a new YashanDB View as a functional API in **< 5 minutes**.
- **Fidelity:** 100% coverage of YashanDB native vector distance functions and multi-tenancy syntax.
- **Performance:** Middleware-induced latency **< 10ms** per request.
- **Security:** Zero cross-tenant data leakage, verified at the database session level.

## User Journeys

### J1: The AI Frontend Developer (Alex)
- **Goal:** Build a "Visual Similarity Search" feature without waiting for backend API development.
- **Action:** Alex defines a vector-enabled SQL View. YashanRest instantly exposes it.
- **Outcome:** Feature delivered in 15 minutes using native YashanDB vector performance.

### J2: The Security Architect (Jerry)
- **Goal:** Ensure strict physical data isolation for regional tenants.
- **Action:** Jerry configures `tenant_routing` mapping. YashanRest enforces `SET CURRENT_SCHEMA` at the session level.
- **Outcome:** Bulletproof physical isolation with zero application-level filtering code.

### J3: The Performance DBA (David)
- **Goal:** Identify and optimize slow frontend-generated queries.
- **Action:** David reviews YashanRest logs, seeing raw SQL and YashanDB Plan IDs.
- **Outcome:** SQL optimized in-database; API performance doubles instantly without redeploying code.

## Functional Requirements

### 1. Introspection & Mapping
- **FR1**: Auto-discover Tables, Views, and Stored Procedures in authorized schemas.
- **FR2**: 1:1 mapping of objects to RESTful collection endpoints.
- **FR3**: Expose schema metadata via real-time **OpenAPI 3.0** documentation.

### 2. Query DSL (PostgREST Style)
- **FR4**: Support URL parameters for Filtering (`eq`, `gt`, `in`), Pagination, and Selection.
- **FR5**: Native **Vector Search** adapter: Map URL params to YashanDB vector distance operators.

### 3. Remote Procedure Call (RPC)
- **FR6**: Map Stored Procedures to `POST /api/rpc/{name}` endpoints.
- **FR7**: Automatically serialize SP output (including RefCursors) to JSON.

### 4. Identity & Multi-tenancy
- **FR8**: Stateless **JWT Verification** (RS256/HS256).
- **FR9**: Dynamic **Role Switching**: Execute requests using `SET ROLE` derived from JWT claims.
- **FR10**: **Physical Routing**: Switch schema/connection based on JWT `tenant_id`.

## Non-Functional Requirements

### Performance & Scale
- **NFR1**: Middleware overhead < 10ms (excluding DB time).
- **NFR2**: Support **Streaming Responses** for large datasets to prevent OOM.
- **NFR3**: Stable connection pooling for **50+ concurrent sessions**.

### Quality & Standards
- **NFR4**: 100% Parameterized queries; zero string concatenation for SQL.
- **NFR5**: Full compatibility with `yashandb-go` stable drivers.

## Roadmap & Scoping

### Phase 1: MVP (Core Engine)
- YashanDB native driver & connection pooling.
- Auto-CRUD for Tables/Views & URL Filtering.
- Vector Search & Physical Multi-tenancy.
- Stored Procedure (RPC) to POST mapping.

### Phase 2: Growth (DX & Observability)
- **TypeScript Interface Export** for frontend type safety.
- **SQL Audit Console** for DBA performance monitoring.
- Batch processing API & WebSocket CDC notifications.

### Phase 3: Vision (AI Optimization)
- **Intelligent SQL Re-writer** for auto-optimization.
- Cross-database data federation.
