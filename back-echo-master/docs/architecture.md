# Architecture

## Core Shape

- `cmd/api` starts the service.
- `internal/app` wires dependencies.
- `internal/controller/http` owns routing, middleware, docs generation, and HTTP DTOs.
- `internal/usecase` owns business logic and orchestration.
- `internal/repo` defines persistence contracts.
- `internal/repo/postgres` adapts sqlc-generated queries to repository contracts.
- `internal/platform` owns external service clients.
- `db/query/schema.sql` defines the desired Postgres schema.
- `db/migrations` stores versioned Atlas migrations generated from schema changes.

## Dependency Direction

`controller/http -> usecase -> repo -> repo/postgres/sqlc`

`controller/http -> usecase -> platform`

Entities should stay framework-agnostic.

## Database Workflow

- Atlas runs schema changes from the versioned files in `db/migrations`.
- `db/query/schema.sql` is the source of truth for structural changes.
- `sqlc` generates repository-facing query code from `db/query/schema.sql` and `db/query/query.sql`.
- Data migrations and seeds are manual SQL and should stay explicit in migration files.

## OpenAPI and Docs

- Huma is the source of truth for API schemas.
- Do not hand-maintain `openapi.yaml`.
- Docs live at `/docs`, spec at `/openapi.yaml` and `/openapi.json`.

## Auth

- Core auth is JWT access/refresh.
- Refresh sessions are stored in Postgres.
- RBAC is not built into core; it lives in `examples/rbac`.
