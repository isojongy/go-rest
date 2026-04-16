# Gin User Management REST API

This project demonstrates a REST API built with Gin and organized with a clean architecture style:

- `handler -> service -> repository`
- centralized error handling middleware
- request binding and validation
- structured logging with zerolog
- configuration management with viper
- multipart file upload handling
- PostgreSQL-backed user persistence with `database/sql` + `sqlx`
- MongoDB-backed audit logging with TTL-based retention
- SQL migrations managed by `golang-migrate`

## Features

- Router setup with route groups and path parameters
- Built-in Gin middleware plus custom request logging and error handling middleware
- JSON, query, and multipart form binding
- Validation using `validator/v10` with a custom `e164_or_local` phone validator
- User management CRUD endpoints backed by PostgreSQL
- Avatar upload endpoint
- MongoDB audit trail for request/response metadata and error traces
- Dependency-aware `/health` endpoint for PostgreSQL and MongoDB

## Project Structure

```text
cmd/api/main.go
internal/app
internal/config
internal/domain
internal/database
internal/handler
internal/logger
internal/middleware
internal/repository
internal/service
internal/validator
migrations
```

## Database Design

### PostgreSQL

- Main `users` table with normalized scalar columns and a UUID primary key
- Unique constraint on `email` to protect data integrity
- Indexes on `created_at`, `role + created_at`, and `LOWER(email)` for common lookup paths
- SQL is written explicitly in the repository to keep CRUD behavior, joins, and transactions visible

### MongoDB

- Audit logs are stored as documents in a dedicated collection
- Request metadata, status, latency, and error information live together because they are read as one record
- TTL rotation is implemented with an `expires_at` index so old logs age out automatically

## Environment Variables

| Variable | Purpose |
|---|---|
| `POSTGRES_DSN` | PostgreSQL connection string |
| `POSTGRES_MAX_OPEN_CONNS` | Max open connections in the pool |
| `POSTGRES_MAX_IDLE_CONNS` | Max idle connections in the pool |
| `POSTGRES_CONN_MAX_LIFETIME_MINUTES` | Connection max lifetime |
| `POSTGRES_CONN_MAX_IDLE_TIME_MINUTES` | Connection max idle time |
| `MONGO_URI` | MongoDB connection string |
| `MONGO_DATABASE` | MongoDB database for audit records |
| `MONGO_AUDIT_COLLECTION` | Collection name for audit logs |
| `MONGO_AUDIT_TTL_HOURS` | Audit retention window in hours |

## Endpoints

- `GET /health`
- `GET /api/v1/users`
- `POST /api/v1/users`
- `GET /api/v1/users/:id`
- `PUT /api/v1/users/:id`
- `DELETE /api/v1/users/:id`
- `POST /api/v1/users/:id/avatar`

## Example Requests

Create a user:

```bash
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com",
    "phone": "+84901234567",
    "role": "admin",
    "age": 29
  }'
```

Filter users:

```bash
curl "http://localhost:8080/api/v1/users?role=admin&search=jane&page=1&page_size=10"
```

Upload an avatar:

```bash
curl -X POST http://localhost:8080/api/v1/users/{id}/avatar \
  -F "avatar=@./avatar.png"
```

Health check:

```bash
curl http://localhost:8080/health
```

## Run

1. Install Go.
2. Copy `.env.example` to `.env` if needed.
3. Start PostgreSQL and MongoDB locally.
4. Fetch dependencies:

```bash
go mod tidy
```

5. Run the PostgreSQL migration:

```bash
migrate -path migrations -database "$POSTGRES_DSN" up
```

6. Start the API:

```bash
go run ./cmd/api
```

## Data Access Notes

- `database/sql` is the foundation for connection pooling, prepared statements, transactions, and low-level SQL behavior.
- `sqlx` is used here to improve ergonomics with struct scanning and query helpers while still keeping SQL explicit.
- GORM is intentionally optional in this project. It speeds up CRUD scaffolding, but explicit SQL is easier for learning query plans, indexes, joins, and avoiding ORM-driven N+1 queries.

## Operational Notes

- Tune pooling with `POSTGRES_MAX_OPEN_CONNS`, `POSTGRES_MAX_IDLE_CONNS`, and the lifetime/idle settings to match the database server and traffic profile.
- Use `EXPLAIN` or `EXPLAIN ANALYZE` on slow PostgreSQL queries and add indexes only for measured access patterns.
- Keep transactions small and explicit when an operation must satisfy ACID guarantees.
- Prevent N+1 problems by fetching related data in set-based queries rather than looping over rows with one query per record.
- Never hardcode credentials in Go source; keep them in environment variables or your secret manager.
