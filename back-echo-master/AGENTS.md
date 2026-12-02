# AGENTS.md

This file is the canonical instruction source for coding agents working in this template.

## Read Order

1. `README.md`
2. `docs/architecture.md`
3. `docs/project-rules.md`
4. `docs/testing.md`
5. Relevant section in `docs/task-playbook.md`
6. `docs/auth-rbac.md` for protected features

## Issue Tracking

This project uses `bd` (Beads) for issue tracking.
Run `bd prime` for workflow context before starting work.

- `bd ready` shows unblocked work.
- `bd create "Title" --type task --priority 2` creates a new issue.
- `bd update <id> --claim` marks work as in progress.
- `bd close <id>` closes completed work.
- Prefer `bd` over ad hoc markdown task lists for active work tracking.

## Non-Negotiables

- Keep `Huma` and `Echo` in the transport layer only.
- Do not import transport or framework code into `internal/usecase`.
- Do not leak HTTP DTOs into repositories or entities.
- Do not bypass repositories to query Postgres directly from handlers or usecases.
- New functionality is incomplete until tests are added.
- If a feature changes API behavior, update the relevant docs or playbook.

## Placement Rules

- HTTP operations: `internal/controller/http`
- Business logic: `internal/usecase`
- Persistence contracts: `internal/repo`
- Postgres adapters: `internal/repo/postgres`
- External clients: `internal/platform`
- Shared domain data: `internal/entity`
- Example-only code: `examples/*`

## Auth and RBAC Rules

- Core template uses JWT access/refresh with Postgres-backed sessions.
- If a feature only needs authentication, follow the core auth pattern.
- If a feature needs permissions, do not invent a new policy style.
- Use `examples/rbac` and `docs/auth-rbac.md` as the canonical RBAC pattern.
- Avoid hardcoded `role == admin` checks unless explicitly documented in the feature spec.
- Protected features should enforce access in both transport and usecase layers when business-critical.

## Definition of Done

- Code compiles.
- Tests cover the new behavior.
- Required migrations are added.
- Generated files are up to date.
- Public API changes are reflected in docs/playbooks.

## Forbidden Shortcuts

- No business logic in handlers.
- No global mutable state for app services.
- No hidden config reads outside the config package.
- No copy-pasted transport code in example packs back into core without adaptation.
