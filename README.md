# Gin User Management REST API

This project demonstrates a REST API built with Gin and organized with a clean architecture style:

- `handler -> service -> repository`
- centralized error handling middleware
- request binding and validation
- structured logging with zerolog
- configuration management with viper
- multipart file upload handling

## Features

- Router setup with route groups and path parameters
- Built-in Gin middleware plus custom request logging and error handling middleware
- JSON, query, and multipart form binding
- Validation using `validator/v10` with a custom `e164_or_local` phone validator
- User management CRUD endpoints
- Avatar upload endpoint

## Project Structure

```text
cmd/api/main.go
internal/app
internal/config
internal/domain
internal/handler
internal/logger
internal/middleware
internal/repository
internal/service
internal/validator
```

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

## Run

1. Install Go.
2. Copy `.env.example` to `.env` if needed.
3. Fetch dependencies:

```bash
go mod tidy
```

4. Start the API:

```bash
go run ./cmd/api
```
