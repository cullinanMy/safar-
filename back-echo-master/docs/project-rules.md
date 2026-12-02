# Project Rules

## Config

- Base config comes from `config.yml`.
- Environment variables override config file values.
- Secrets belong in env, not in committed config.

## HTTP

- Version routes under `/v1`.
- Prefer Huma operation registration over ad hoc JSON handlers.
- Use standard auth middleware and operation wrappers.
- Keep rate limiting in transport middleware and configuration, not in usecases.

## Database

- Use `Atlas` for migrations.
- Treat `db/query/schema.sql` as the source of truth for structural schema changes.
- Generate migration drafts with `atlas migrate diff`; do not hand-write routine `ALTER` statements.
- `atlas migrate diff` and `atlas migrate lint` use the Atlas dev database from `atlas.hcl`; `atlas migrate apply/status` target the real `DATABASE_DSN`.
- Do not edit applied migrations to evolve schema; create a new generated migration instead.
- Review generated migration SQL before applying it.
- Keep data/seed migrations explicit and manual.
- Run `atlas migrate hash` after manually editing files under `db/migrations`.
- Use `sqlc` for query generation.
- Do not scatter raw SQL across handlers or usecases.

## Testing

- New functionality requires tests.
- Add unit tests for usecases.
- Add handler/contract tests when API behavior changes.
- Add access-denied tests for protected behavior.

## Optional Services

- Redis, MinIO, and Meilisearch are opt-in.
- Integration examples belong in `examples/*`.
