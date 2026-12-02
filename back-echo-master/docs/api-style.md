# API Style

- Use Huma input/output structs for request and response contracts.
- Keep request and response DTOs local to transport unless reuse is justified.
- Use bearer auth for protected routes.
- Keep cross-cutting HTTP protections like rate limiting in transport middleware.
- Auth endpoints should keep stricter rate limits than general public endpoints.
- Use RFC-style structured errors from Huma by default.
- Health endpoints stay outside versioned APIs: `/healthz`, `/readyz`, `/metrics`.
