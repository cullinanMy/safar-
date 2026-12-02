# Task Playbook

## Add a New Public Endpoint

1. Add or update a usecase in `internal/usecase`.
2. Register the route in `internal/controller/http`.
3. Keep request/response DTOs in the transport layer.
4. Add tests.

## Add a New Protected Endpoint

1. Follow the public endpoint steps.
2. Decide whether auth-only or permission-based access is needed.
3. For auth-only, reuse the core auth pattern.
4. For permission-based access, follow `docs/auth-rbac.md` and `examples/rbac`.
5. Add allow and deny tests.

## Add a New Table

1. Update `db/query/schema.sql`.
2. Run `make migrate-diff name=add_books_table`.
3. Review the generated migration in `db/migrations`.
4. If the change needs seed or backfill data, add that SQL manually in a dedicated migration and run `make migrate-hash`.
5. Add SQL queries in `db/query/query.sql`.
6. Run `make sqlc`.
7. Adapt generated code through repository adapters.
