# Testing

## Minimum Required Per Change

- Business logic change: usecase unit test
- HTTP behavior change: handler or contract test
- Auth/RBAC change: allow and deny test cases
- Repository behavior change: integration test if SQL behavior matters

## Commands

```bash
go test ./...
```

Examples are expected to compile as part of the full test/build pass.
