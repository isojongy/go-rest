# Database Integration Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the in-memory user store with PostgreSQL-backed persistence and add MongoDB-backed audit logging, health checks, and migrations for the existing Gin API.

**Architecture:** Keep the current `handler -> service -> repository` flow intact, introduce dedicated PostgreSQL and MongoDB client packages for lifecycle management, and attach MongoDB audit persistence through middleware so user CRUD stays focused on the primary data path. PostgreSQL remains the source of truth for users, while MongoDB stores request and error audit events with TTL-based retention.

**Tech Stack:** Go, Gin, `database/sql`, `sqlx`, PostgreSQL, MongoDB official Go driver, `golang-migrate`, zerolog, viper

---

### Task 1: Add configuration and database lifecycle wiring

**Files:**
- Create: `internal/database/postgres/client.go`
- Create: `internal/database/mongo/client.go`
- Modify: `internal/config/config.go`
- Modify: `internal/app/app.go`
- Test: `internal/config/config_test.go`

- [ ] **Step 1: Write failing config tests**

Create tests that assert database defaults load correctly and environment overrides are respected for PostgreSQL, MongoDB, pool settings, and audit retention.

- [ ] **Step 2: Run config tests to verify they fail**

Run: `go test ./internal/config`
Expected: FAIL because database config fields and loader behavior are not implemented yet.

- [ ] **Step 3: Implement database config structures and defaults**

Add nested config for PostgreSQL DSN/pool settings and MongoDB URI/database/collection/TTL settings. Keep credentials sourced from environment variables only.

- [ ] **Step 4: Implement PostgreSQL and MongoDB client packages**

Add constructors, ping helpers, graceful close methods, and pool/index initialization helpers. Ensure Mongo creates a TTL index for audit retention and PostgreSQL applies pool tuning.

- [ ] **Step 5: Wire clients into app startup**

Initialize both clients in `internal/app/app.go`, fail fast on connection/setup errors, and defer graceful shutdown.

- [ ] **Step 6: Re-run focused tests**

Run: `go test ./internal/config`
Expected: PASS

### Task 2: Add migrations and PostgreSQL repository

**Files:**
- Create: `migrations/000001_create_users.up.sql`
- Create: `migrations/000001_create_users.down.sql`
- Create: `internal/repository/postgres_user_repository.go`
- Create: `internal/repository/postgres_user_repository_test.go`
- Modify: `internal/repository/user_repository.go`
- Modify: `internal/app/app.go`

- [ ] **Step 1: Write failing repository tests**

Add tests for create, unique email conflict, get-by-id, update, delete, and filtered list behavior using a SQL mock-backed database handle.

- [ ] **Step 2: Run repository tests to verify they fail**

Run: `go test ./internal/repository -run TestPostgresUserRepository`
Expected: FAIL because the PostgreSQL repository does not exist yet.

- [ ] **Step 3: Add initial migration SQL**

Create a normalized `users` table with UUID primary key, unique email constraint, non-null columns, timestamps, and useful indexes for email, role, and list ordering.

- [ ] **Step 4: Implement PostgreSQL repository**

Use `sqlx` on top of `database/sql` with explicit SQL for CRUD, pagination, filtering, and conflict/not-found translation into domain errors.

- [ ] **Step 5: Wire PostgreSQL repository into the app**

Replace `NewInMemoryUserRepository()` with the PostgreSQL-backed repository while keeping the service contract unchanged.

- [ ] **Step 6: Re-run focused repository tests**

Run: `go test ./internal/repository -run TestPostgresUserRepository`
Expected: PASS

### Task 3: Add MongoDB audit logging and richer health checks

**Files:**
- Create: `internal/domain/audit.go`
- Create: `internal/repository/audit_repository.go`
- Create: `internal/repository/mongo_audit_repository.go`
- Create: `internal/service/audit_service.go`
- Create: `internal/middleware/audit_logger.go`
- Create: `internal/middleware/audit_logger_test.go`
- Modify: `internal/app/router.go`
- Modify: `internal/handler/health_handler.go`
- Modify: `internal/middleware/error_handler.go`
- Modify: `internal/app/app.go`

- [ ] **Step 1: Write failing audit middleware tests**

Add tests proving an audit record is emitted for successful and failed requests, includes request ID/status/path/latency, and does not break request handling when persistence fails.

- [ ] **Step 2: Run audit tests to verify they fail**

Run: `go test ./internal/middleware -run TestAuditLogger`
Expected: FAIL because audit types, service, and middleware do not exist yet.

- [ ] **Step 3: Implement audit domain, repository, and service**

Define audit document shape for request/response logging and error traces. Implement MongoDB persistence with context-safe inserts.

- [ ] **Step 4: Attach audit middleware and health checks**

Register audit middleware in the router, enrich error handling context as needed, and extend `/health` to report PostgreSQL and MongoDB dependency status.

- [ ] **Step 5: Re-run focused middleware tests**

Run: `go test ./internal/middleware -run TestAuditLogger`
Expected: PASS

### Task 4: Update docs and verify the integrated application

**Files:**
- Modify: `README.md`
- Modify: `go.mod`
- Modify: `go.sum`

- [ ] **Step 1: Add dependency declarations and docs**

Document required environment variables, migration usage with `golang-migrate`, health behavior, MongoDB TTL logs, and practical notes on `database/sql`, `sqlx`, GORM trade-offs, pooling, transactions, `EXPLAIN`, and N+1 avoidance.

- [ ] **Step 2: Run the full test suite**

Run: `go test ./...`
Expected: PASS

- [ ] **Step 3: Run a build verification**

Run: `go test ./... && go build ./cmd/api`
Expected: all tests pass and API binary builds successfully
