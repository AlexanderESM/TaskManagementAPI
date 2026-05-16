# Task Management API

Backend API for collaborative project and task management built with Go, Gin, PostgreSQL, Redis, and Docker.

## Features

- JWT authentication with refresh tokens
- User profile management
- Projects and project members with role-based permissions
- Tasks with filtering, sorting, and pagination
- Task comments
- In-app notifications
- Background workers for deadlines and token cleanup
- Redis rate limiting and task list caching
- Swagger docs and Docker Compose setup

## Tech Stack

- Go
- Gin
- PostgreSQL
- Redis
- JWT
- bcrypt
- Docker / Docker Compose
- Swagger / OpenAPI
- GitHub Actions

## Architecture

```text
/cmd/api
/internal
/pkg
/migrations
/docker
/tests
```

## Database Schema

Base schema lives in `migrations/000001_init.up.sql`.

## API Documentation

Swagger is exposed at `GET /swagger/index.html`.

## Security & Validation Guarantees

- Task access is always scoped by both `task_id` and `project_id`.
- Comment access is always scoped by `comment_id`, `task_id`, and `project_id`.
- The API never trusts a resource UUID alone for project-bound entities.
- Project member roles accepted through the members endpoint are limited to `admin`, `member`, and `viewer`.
- The `owner` role cannot be granted through the members endpoint.
- Unknown role values are rejected with `400 Bad Request`.
- JSON binding and malformed request body errors return `400 Bad Request`.
- Protected routes apply middleware in this order: auth, then rate limit, then handler.
- Public auth routes use IP-based rate limiting.
- Registration distinguishes between `user not found`, `email already exists`, and repository/service lookup failures.
- Deadline reminders are deduplicated to avoid repeated notifications for the same user, task, type, and reminder date.

## How to Run

```bash
docker compose up --build
```

Quick helpers are available:

```bash
make up
make test
make smoke
make down
```

On Windows PowerShell:

```powershell
.\scripts\dev.ps1 up
.\scripts\dev.ps1 test
.\scripts\dev.ps1 smoke
.\scripts\dev.ps1 down
```

Docker Compose starts services in a safer order:

- PostgreSQL and Redis must become healthy first
- migrations must complete successfully
- only then the API is considered ready

After startup, verify:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/swagger/index.html
docker compose ps
```

## Environment Variables

See `.env.example`.

## Tests

```bash
go test ./...
```

Helper commands:

```bash
make test
make integration
```

```powershell
.\scripts\dev.ps1 test
.\scripts\dev.ps1 integration
```

Integration tests with a real PostgreSQL instance are available and run only when `TEST_DATABASE_URL` is set:

```bash
TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5432/task_management?sslmode=disable" go test ./tests -run TestPostgresConstraintsAndReminderDedup -v
```

CI also runs a Docker smoke test:

- builds the API image
- starts `postgres`, `redis`, `migrate`, and `api`
- waits for `GET /health`
- checks `GET /swagger/index.html`

## Examples

See Swagger UI for request payloads and response examples.

## Roadmap

- WebSocket notifications
- Attachments
- Activity logs
- Email notifications
- Metrics and tracing
