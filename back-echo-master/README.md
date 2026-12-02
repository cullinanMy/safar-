# Safar API

Shaharlararo safarlar uchun Telegram Mini App backend'i. Domen, endpointlar va ishga tushirish: **[docs/safar.md](docs/safar.md)**.

Quyida — asos bo'lgan shablon hujjati.

---

# ai-native-backend-go-echo-template

`Huma + Echo + Clean Architecture` asosidagi AI-native backend template.

## What You Get

- `HTTP-only` core app with generated OpenAPI/docs via Huma
- `Atlas + pgx + sqlc` Postgres stack
- JWT access/refresh auth with Postgres-backed sessions
- Built-in HTTP rate limiting for auth endpoints with optional global limiter
- Structured logs, OpenTelemetry tracing hooks, Prometheus metrics
- Optional integration examples for Redis, MinIO, Meilisearch, gRPC, RabbitMQ, NATS, worker, cron, and RBAC
- Canonical AI instructions and task playbooks for coding agents

## Quick Start

1. Copy `.env.example` to `.env`.
2. Copy `config.yml.example` to `config.yml`.
3. Start Postgres:

```bash
docker compose up -d postgres
```

4. Apply migrations:

```bash
export DATABASE_DSN=postgres://postgres:postgres@localhost:5432/template?sslmode=disable
make migrate-apply
```

5. Run the service:

```bash
make run
```

6. Open generated docs:

- `http://localhost:8080/docs`
- `http://localhost:8080/openapi.yaml`

## Database Workflow

- `db/query/schema.sql` is the desired schema source of truth.
- Create schema changes by editing `db/query/schema.sql`, then run `make migrate-diff name=add_books_table`.
- `make migrate-diff` and `make migrate-lint` use Atlas's Docker-based dev database from `atlas.hcl`; they do not need your app Postgres to be running.
- Review the generated SQL in `db/migrations` before applying it.
- Run `make sqlc` after changing schema or queries.
- Apply generated migrations with `make migrate-apply` against `DATABASE_DSN`.
- Keep data/seed changes in manual migrations and run `make migrate-hash` after editing migration files by hand.

## HTTP Rate Limiting

- Auth endpoints are rate limited by default in the transport layer.
- `POST /v1/auth/login` defaults to `5` requests per `60` seconds per client IP.
- `POST /v1/auth/refresh` defaults to `10` requests per `60` seconds per client IP.
- A broader versioned-API limiter is available but disabled by default.
- Configure limits in `config.yml` or with `HTTP_RATE_LIMIT_*` environment variables.

## Seeded Auth User

- Email: `admin@example.com`
- Password: `changeme123`

## Layout

- `cmd/api`: service entrypoint
- `internal/app`: application bootstrap
- `internal/controller/http`: Echo + Huma transport
- `internal/usecase`: business logic
- `internal/repo`: repository contracts and adapters
- `internal/platform`: external clients
- `db`: desired schema, migrations, sqlc queries
- `examples`: runnable extension packs
- `docs`: architecture, rules, playbooks, AI guidance

## Example Packs

- `examples/grpc`
- `examples/rabbitmq`
- `examples/nats`
- `examples/worker`
- `examples/cron`
- `examples/redis`
- `examples/minio`
- `examples/meilisearch`
- `examples/rbac`
