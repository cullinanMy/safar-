# Auth and RBAC

## Core Auth

- JWT access token
- Refresh token stored as hashed session token in Postgres
- Authenticated principal injected by middleware

## RBAC Extension

- RBAC lives in `examples/rbac`
- Use permission strings such as `project.read`, `project.write`, `user.manage`
- Roles are permission bundles, not the primary enforcement primitive
- Route layer may perform coarse auth checks
- Usecase layer should enforce business-critical permission checks

## Do Not

- Do not invent a second permission naming scheme
- Do not hardcode `role == admin` as the default pattern
- Do not keep RBAC-only tables in core unless the project explicitly needs RBAC
