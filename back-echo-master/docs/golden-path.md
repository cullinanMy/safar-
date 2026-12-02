# Golden Path

Use the seeded auth flow and greeting endpoint as the canonical core slice:

- Config is loaded from `config.yml` and env.
- App wires Postgres, tracing, metrics, and HTTP transport.
- `GET /v1/greetings/{name}` shows public route structure.
- `POST /v1/auth/login`, `POST /v1/auth/refresh`, `GET /v1/auth/me`, `POST /v1/auth/logout` show protected flow structure.

## Safar slice (Telegram Mini App)

- `RequireTelegram` middleware: `Authorization: tma <initData>` -> verified profile in context.
- `GET/PUT /v1/me`, `/v1/listings*` — see `docs/safar.md`.
- Usecases `profile` and `listing` are tested with in-memory fakes from `internal/repo/memory`.
